package main

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Static errors for image pins (err113).
var (
	// ErrImageReference is returned when a pinned image reference cannot be tracked.
	ErrImageReference = errors.New("image reference cannot be tracked")
	// ErrUnsupportedRegistry is returned for images hosted outside Docker Hub.
	ErrUnsupportedRegistry = errors.New("unsupported image registry")
)

// imageTagPattern matches a Docker tag (the reference grammar's tag component).
const imageTagPattern = `[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}`

// imageReferenceRegexp matches a full pinned reference: "<name>:<tag>@sha256:<64 hex>", where
// name may carry a registry host and namespace ("docker.io/library/postgres").
var imageReferenceRegexp = regexp.MustCompile(
	`^([a-z0-9]+(?:[._-][a-z0-9]+)*(?:/[a-z0-9]+(?:[._-][a-z0-9]+)*)*):(` + imageTagPattern + `)@sha256:([0-9a-f]{64})$`,
)

// imageTagVersionRegexp splits a version tag into its numeric release and variant suffix:
// "18.7" -> "18.7", ""; "7.4.12-alpine" -> "7.4.12", "-alpine". Pre-releases such as "19beta1"
// or "18rc1" do not match, and "8.0-rc1-alpine" carries the suffix "-rc1-alpine", so neither can
// ever be selected for a track of plain releases.
var imageTagVersionRegexp = regexp.MustCompile(`^(\d+(?:\.\d+)*)(-[A-Za-z0-9][A-Za-z0-9._-]*)?$`)

// ImagePin describes a container image pinned by tag and digest ("<name>:<tag>@sha256:<digest>")
// that the version updater keeps current.
//
// The pin follows a track: the newest tag with the same major version, the same number of
// version components, and the same variant suffix as the pinned tag (see selectImageTag). The
// digest is the tag's multi-arch image index digest. When the pin changes, every copy of the old
// reference in the scanned files is rewritten (see ReferenceUpdate).
type ImagePin struct {
	// Key names the pin in the results table, e.g. "postgres-image".
	Key string
	// Image is the Docker Hub image name as written in references, e.g. "postgres". For
	// env-var pins the image named in the env value is tracked; Image documents the default.
	// For literal pins (no EnvVars) it is the name searched for in the scanned files.
	Image string
	// EnvVars hold the full pinned reference. Empty means the pin lives only as a literal in
	// workflows or actions, found by scanning them for "<Image>:<tag>@sha256:<digest>".
	EnvVars []string
	// ReplaceUntagged also rewrites copies of the old digest written without a tag
	// ("<Image>@sha256:<digest>") to the new tagged reference, so references that predate the
	// tagged form move together with it.
	ReplaceUntagged bool
}

// GetImagePinDefinitions returns the container image pins the version updater keeps current.
// A pin is checked only when it is present in the scanned files.
func GetImagePinDefinitions() []ImagePin {
	return []ImagePin{
		// PostgreSQL service image (20-postgres.env). go-fortress repeats it in the
		// configure-postgres action default and the ci-tester fixtures.
		{Key: "postgres-image", Image: "postgres", EnvVars: []string{"MAGE_X_POSTGRES_IMAGE"}},
		// Redis service image (20-redis.env), e.g. redis:7.4.12-alpine@sha256:<digest>.
		{Key: "redis-image", Image: "redis", EnvVars: []string{"REDIS_IMAGE"}},
		// Idle placeholder that holds a service slot when Redis or PostgreSQL is off. It has no
		// env var: workflows write it as a literal, so it is found by scanning them.
		{Key: "busybox-image", Image: "busybox", ReplaceUntagged: true},
	}
}

// imageReference is a parsed pinned image reference.
type imageReference struct {
	Name   string // as written, e.g. "postgres" or "docker.io/library/postgres"
	Tag    string // e.g. "18.7"
	Digest string // 64 lowercase hex characters, without "sha256:"
}

// String formats the reference as "<name>:<tag>@sha256:<digest>".
func (r imageReference) String() string {
	return r.Name + ":" + r.Tag + "@sha256:" + r.Digest
}

// parseImageReference parses "<name>:<tag>@sha256:<digest>", explaining what is missing when the
// value is not a reference the updater can track (no digest, or no tag).
func parseImageReference(value string) (imageReference, error) {
	if m := imageReferenceRegexp.FindStringSubmatch(value); m != nil {
		return imageReference{Name: m[1], Tag: m[2], Digest: m[3]}, nil
	}
	name, _, hasDigest := strings.Cut(value, "@sha256:")
	switch {
	case !hasDigest:
		return imageReference{}, fmt.Errorf("%w: %q is not pinned by digest (expected <image>:<tag>@sha256:<digest>)", ErrImageReference, value)
	case !strings.Contains(name[strings.LastIndex(name, "/")+1:], ":"):
		return imageReference{}, fmt.Errorf("%w: %q is pinned by digest only; add its tag (<image>:<tag>@sha256:<digest>) so newer tags can be tracked", ErrImageReference, shortenDigests(value))
	default:
		return imageReference{}, fmt.Errorf("%w: %q is not a valid <image>:<tag>@sha256:<digest> reference", ErrImageReference, shortenDigests(value))
	}
}

// dockerHubRepository maps an image name to its Docker Hub repository path: "postgres" ->
// "library/postgres", "bitnami/redis" -> "bitnami/redis", "docker.io/library/postgres" ->
// "library/postgres". Images on other registries (ghcr.io/..., localhost:5000/...) are rejected.
func dockerHubRepository(name string) (string, error) {
	for _, prefix := range []string{"docker.io/", "index.docker.io/", "registry-1.docker.io/"} {
		if rest, ok := strings.CutPrefix(name, prefix); ok {
			name = rest
			break
		}
	}
	first, rest, hasNamespace := strings.Cut(name, "/")
	if !hasNamespace {
		return "library/" + name, nil
	}
	if strings.ContainsAny(first, ".:") || first == "localhost" {
		return "", fmt.Errorf("%w: %q is not on Docker Hub", ErrUnsupportedRegistry, name)
	}
	return first + "/" + rest, nil
}

// imageTagVersion is a version tag split into numeric components and variant suffix.
type imageTagVersion struct {
	parts  []int  // "7.4.12" -> [7 4 12]
	suffix string // "-alpine", or "" for a plain release
}

// parseImageTag parses a version tag; ok is false for non-version tags ("latest", "alpine") and
// pre-releases ("19beta1").
func parseImageTag(tag string) (imageTagVersion, bool) {
	m := imageTagVersionRegexp.FindStringSubmatch(tag)
	if m == nil {
		return imageTagVersion{}, false
	}
	fields := strings.Split(m[1], ".")
	parts := make([]int, len(fields))
	for i, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil {
			return imageTagVersion{}, false
		}
		parts[i] = n
	}
	return imageTagVersion{parts: parts, suffix: m[2]}, true
}

// sameShape reports whether o has as many version components and the same suffix as v, so
// "18.7" is only ever compared with other "<major>.<minor>" tags (never the floating "18" or
// "18.7-alpine"), and "7.4.7-alpine" only with "<x>.<y>.<z>-alpine" (never "-alpine3.22").
func (v imageTagVersion) sameShape(o imageTagVersion) bool {
	return len(v.parts) == len(o.parts) && v.suffix == o.suffix
}

// compare orders two same-shape versions numerically (-1, 0, +1).
func (v imageTagVersion) compare(o imageTagVersion) int {
	for i := range v.parts {
		switch {
		case v.parts[i] < o.parts[i]:
			return -1
		case v.parts[i] > o.parts[i]:
			return 1
		}
	}
	return 0
}

// selectImageTag picks the newest tag on currentTag's track from tags.
//
// The track is every tag with the same shape (see sameShape) and the same major version; with
// allowMajor, tags of higher majors join it. Floating tags ("18", "7-alpine"), other variants,
// and pre-releases never match a pinned full version.
//
// Returns:
// - newest: the newest track tag, or currentTag when nothing newer exists (or currentTag is not
// a version tag)
// - newerMajor: the newest tag of a higher major that was skipped because allowMajor is false,
// or "" when there is none
func selectImageTag(currentTag string, tags []string, allowMajor bool) (newest, newerMajor string) {
	current, ok := parseImageTag(currentTag)
	if !ok {
		return currentTag, ""
	}

	newest = currentTag
	best := current
	var bestMajor imageTagVersion
	for _, tag := range tags {
		candidate, valid := parseImageTag(tag)
		if !valid || !candidate.sameShape(current) {
			continue
		}
		if candidate.parts[0] != current.parts[0] && !allowMajor {
			if candidate.parts[0] > current.parts[0] && (newerMajor == "" || candidate.compare(bestMajor) > 0) {
				newerMajor, bestMajor = tag, candidate
			}
			continue
		}
		if candidate.compare(best) > 0 {
			newest, best = tag, candidate
		}
	}
	return newest, newerMajor
}

// scannedFile is a file loaded for the update run, in scan order (env files first).
type scannedFile struct {
	path    string
	content []byte
}

// foundImagePin is an image pin located in the scanned files.
type foundImagePin struct {
	pin     ImagePin
	source  string         // env var or file path holding the pin
	ref     imageReference // parsed pin (zero when problem is set)
	current string         // the value as found, for display
	problem error          // non-nil when the pin exists but cannot be tracked
}

// findImagePins locates every defined image pin in the scanned content. Pins absent from the
// files are omitted, so a repository that does not use an image is left alone.
func (s *VersionUpdateService) findImagePins(envContent []byte, files []scannedFile) []foundImagePin {
	var found []foundImagePin
	for _, pin := range GetImagePinDefinitions() {
		var (
			f  foundImagePin
			ok bool
		)
		if len(pin.EnvVars) > 0 {
			f, ok = findEnvImagePin(pin, envContent)
		} else {
			f, ok = s.findLiteralImagePin(pin, files)
		}
		if ok {
			found = append(found, f)
		}
	}
	return found
}

// findEnvImagePin reads the pin from the first of its env vars that has a value.
func findEnvImagePin(pin ImagePin, envContent []byte) (foundImagePin, bool) {
	for _, envVar := range pin.EnvVars {
		value := strings.Trim(extractEnvValue(envContent, envVar), `"'`)
		if value == "" {
			continue
		}
		ref, err := parseImageReference(value)
		return foundImagePin{pin: pin, source: envVar, ref: ref, current: value, problem: err}, true
	}
	return foundImagePin{}, false
}

// findLiteralImagePin finds "<Image>:<tag>@sha256:<digest>" literals in the scanned files and
// tracks the first one (env files first, then the .github tree in lexical order). Diverging
// copies are reported, not tracked: they indicate a hand edit that a reviewer should settle.
// When the image is written only by digest ("<Image>@sha256:<digest>"), the pin is reported as
// untracked because there is no tag to follow.
func (s *VersionUpdateService) findLiteralImagePin(pin ImagePin, files []scannedFile) (foundImagePin, bool) {
	pattern := regexp.MustCompile(regexp.QuoteMeta(pin.Image) + `(?::(` + imageTagPattern + `))?@sha256:([0-9a-f]{64})`)

	var (
		tracked   *foundImagePin
		divergent []string // tagged references that differ from the tracked one
		untagged  []string // untagged references ("<Image>@sha256:<digest>"), in scan order
	)
	for _, file := range files {
		for _, m := range pattern.FindAllSubmatchIndex(file.content, -1) {
			text := string(file.content[m[0]:m[1]])
			if !referenceBoundary(file.content, m[0], m[1], text) {
				continue
			}
			if m[2] < 0 {
				if !slices.Contains(untagged, text) {
					untagged = append(untagged, text)
				}
				continue
			}
			ref := imageReference{Name: pin.Image, Tag: string(file.content[m[2]:m[3]]), Digest: string(file.content[m[4]:m[5]])}
			switch {
			case tracked == nil:
				tracked = &foundImagePin{pin: pin, source: file.path, ref: ref, current: ref.String()}
			case ref != tracked.ref && !slices.Contains(divergent, ref.String()):
				divergent = append(divergent, ref.String())
			}
		}
	}

	if tracked == nil {
		if len(untagged) == 0 {
			return foundImagePin{}, false
		}
		_, err := parseImageReference(untagged[0])
		return foundImagePin{pin: pin, source: "workflow/action literals", current: untagged[0], problem: err}, true
	}

	for _, ref := range divergent {
		s.logger.Warn(fmt.Sprintf("       %s: %s differs from the tracked %s (%s); it is left unchanged, align the copies",
			pin.Key, shortenDigests(ref), shortenDigests(tracked.current), tracked.source))
	}
	trackedUntagged := pin.Image + "@sha256:" + tracked.ref.Digest
	for _, ref := range untagged {
		if pin.ReplaceUntagged && ref == trackedUntagged {
			continue
		}
		s.logger.Warn(fmt.Sprintf("       %s: untagged %s does not match the tracked pin; it is left unchanged",
			pin.Key, shortenDigests(ref)))
	}
	return *tracked, true
}

// checkImagePins checks every found image pin against the registry and returns one result per
// pin. Pins are checked one at a time with the service delay between them.
func (s *VersionUpdateService) checkImagePins(ctx context.Context, found []foundImagePin) []CheckResult {
	if len(found) == 0 {
		return nil
	}
	if s.imageRegistry == nil {
		s.logger.Warn("⚠️  No image registry configured; skipping image pin checks")
		return nil
	}

	results := make([]CheckResult, 0, len(found))
	for i, f := range found {
		if i > 0 {
			time.Sleep(s.delay)
		}
		s.logger.Info(fmt.Sprintf("[%d/%d] Checking image %s (%s)...", i+1, len(found), f.pin.Key, f.source))
		results = append(results, s.checkImagePin(ctx, f))
	}
	return results
}

// checkImagePin resolves the newest tag on the pin's track and that tag's digest, and decides
// what (if anything) to write.
//
// This function performs the following steps:
// - Reports pins that cannot be tracked (no digest, no tag, other registry) as "untracked"
// - Lists the repository's tags and selects the newest on the track (selectImageTag)
// - Resolves the selected tag's index digest
// - Classifies the result:
//   - a newer tag: "update-available", rewriting the reference to the new tag and digest
//   - the same tag with a new digest (the tag was re-pushed, e.g. an OS security rebuild):
//     "digest-refresh" when refreshImageDigests is on, otherwise "up-to-date" with a note
//   - only a newer major exists and major upgrades are off: "major-skipped"
//   - otherwise "up-to-date"
//
// Returns:
// - A CheckResult with References set for the statuses that write files; registry failures
// yield an "error" result and nothing is written for the pin
func (s *VersionUpdateService) checkImagePin(ctx context.Context, f foundImagePin) CheckResult {
	result := CheckResult{Tool: f.pin.Key, CurrentVersion: f.ref.Tag}
	if f.problem != nil {
		return s.untrackedImageResult(result, f, f.problem)
	}
	repository, err := dockerHubRepository(f.ref.Name)
	if err != nil {
		return s.untrackedImageResult(result, f, err)
	}

	target, newerMajor := f.ref.Tag, ""
	if _, isVersion := parseImageTag(f.ref.Tag); isVersion {
		tags, listErr := s.imageRegistry.ListTags(ctx, repository)
		if listErr != nil {
			return s.imageErrorResult(result, fmt.Errorf("list %s tags: %w", repository, listErr))
		}
		target, newerMajor = selectImageTag(f.ref.Tag, tags, s.allowMajorUpgrades)
	} else {
		s.logger.Info(fmt.Sprintf("       %s: tag %q is not a version; checking its digest only", f.pin.Key, f.ref.Tag))
	}

	digest, err := s.imageRegistry.ResolveDigest(ctx, repository, target)
	if err != nil {
		return s.imageErrorResult(result, fmt.Errorf("resolve %s:%s digest: %w", repository, target, err))
	}
	next := imageReference{Name: f.ref.Name, Tag: target, Digest: digest}
	result.LatestVersion = target

	switch {
	case target != f.ref.Tag:
		result.Status = "update-available"
		s.logger.Info(fmt.Sprintf("       %s: %s -> %s (update available)", f.pin.Key, shortenDigests(f.ref.String()), shortenDigests(next.String())))
	case digest != f.ref.Digest && s.refreshImageDigests:
		result.Status = "digest-refresh"
		s.logger.Info(fmt.Sprintf("       %s: %s was re-pushed; digest %s… -> %s… (digest refresh)", f.pin.Key, f.ref.Tag, f.ref.Digest[:12], digest[:12]))
	case digest != f.ref.Digest:
		result.Status = "up-to-date"
		s.logger.Info(fmt.Sprintf("       %s: %s was re-pushed (now %s…); keeping %s… because image digest refresh is off",
			f.pin.Key, f.ref.Tag, digest[:12], f.ref.Digest[:12]))
	case newerMajor != "":
		result.Status = "major-skipped"
		result.LatestVersion = newerMajor
		s.logger.Info(fmt.Sprintf("       %s: %s -> %s (major upgrade skipped)", f.pin.Key, f.ref.Tag, newerMajor))
	default:
		result.Status = "up-to-date"
		s.logger.Info(fmt.Sprintf("       %s: %s (up-to-date)", f.pin.Key, shortenDigests(f.ref.String())))
	}
	if newerMajor != "" && result.Status != "major-skipped" {
		s.logger.Info(fmt.Sprintf("       %s: newer major %s available (set ALLOW_MAJOR_UPGRADES=true to move to it)", f.pin.Key, newerMajor))
	}

	if isApplyingStatus(result.Status) {
		result.References = []ReferenceUpdate{{Old: f.ref.String(), New: next.String()}}
		if f.pin.ReplaceUntagged {
			result.References = append(result.References, ReferenceUpdate{
				Old: f.ref.Name + "@sha256:" + f.ref.Digest,
				New: next.String(),
			})
		}
	}
	return result
}

// untrackedImageResult reports a pin that exists but cannot be tracked; nothing is written.
func (s *VersionUpdateService) untrackedImageResult(result CheckResult, f foundImagePin, reason error) CheckResult {
	result.Status = "untracked"
	result.Error = reason
	if result.CurrentVersion == "" {
		result.CurrentVersion = shortenDigests(f.current)
	}
	s.logger.Warn(fmt.Sprintf("       %s: not tracked: %v", f.pin.Key, reason))
	return result
}

// imageErrorResult reports a failed registry lookup; nothing is written for the pin.
func (s *VersionUpdateService) imageErrorResult(result CheckResult, err error) CheckResult {
	result.Status = "error"
	result.Error = err
	s.logger.Warn(fmt.Sprintf("       %s: error checking image: %v", result.Tool, err))
	return result
}
