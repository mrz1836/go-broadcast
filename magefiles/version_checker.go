package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/magefile/mage/sh"
)

// Static errors for linting compliance (err113)
var (
	ErrInvalidRepoURL = errors.New("invalid repository URL")
	ErrGitHubAPI      = errors.New("GitHub API error")
	ErrNoEnvFiles     = errors.New("no env files found")
)

const (
	// benchstatModulePath is the Go module that provides the benchstat command.
	benchstatModulePath = "golang.org/x/perf"
	// benchstatLatestToolKey is the tool key that tracks the newest benchstat build.
	benchstatLatestToolKey = "benchstat"
	// benchstatMinGoEnvVar carries the Go version the newest benchstat build requires.
	// setup-benchstat reads it to decide, per runner, whether to install the latest build
	// or fall back to the Go 1.25-compatible pin (MAGE_X_BENCHSTAT_VERSION).
	benchstatMinGoEnvVar = "MAGE_X_BENCHSTAT_VERSION_LATEST_MIN_GO"

	// gofumptModulePath is the Go module that provides the gofumpt command.
	gofumptModulePath = "mvdan.cc/gofumpt"
	// gofumptLatestToolKey is the tool key that tracks the newest gofumpt build.
	gofumptLatestToolKey = "gofumpt"
)

// gofumptMinGoEnvVars carry the Go version the newest gofumpt build requires. go-pre-commit
// and mage-x read them to decide, per runner, whether to install the latest build or fall
// back to the Go 1.25-compatible pin (GO_PRE_COMMIT_FUMPT_VERSION / MAGE_X_GOFUMPT_VERSION).
//
//nolint:gochecknoglobals // Config constant list; kept beside its benchstat counterpart.
var gofumptMinGoEnvVars = []string{
	"GO_PRE_COMMIT_FUMPT_VERSION_LATEST_MIN_GO",
	"MAGE_X_GOFUMPT_VERSION_LATEST_MIN_GO",
}

// VersionChecker defines the interface for checking latest tool versions from GitHub or Go proxy.
type VersionChecker interface {
	CheckLatestVersion(ctx context.Context, repoURL, goModulePath string) (string, error)
	// CheckModuleGoRequirement returns the major and minor Go version required by the
	// 'go' directive in the given module version's go.mod (e.g. 1, 26 for "go 1.26.0").
	// Used to hold Go-version-constrained pins back when a newer build would require a
	// toolchain the project does not run.
	CheckModuleGoRequirement(ctx context.Context, goModulePath, version string) (major, minor int, err error)
	// FetchReleaseChecksums downloads a GitHub release's checksum manifest asset (e.g.
	// "osv-scanner_SHA256SUMS") for the given tag and returns a map of release-asset
	// name -> lowercase-hex SHA-256. Used to keep committed digest pins in lockstep with
	// the tool version (see VersionUpdateService.resolveChecksumUpdates).
	FetchReleaseChecksums(ctx context.Context, repoOwner, repoName, tag, manifestAsset string) (map[string]string, error)
	// FetchReleaseAssetDigests returns the SHA-256 digest GitHub computed for each asset of
	// the release tagged tag (the Releases API "digest" field), as a map of release-asset
	// name -> lowercase-hex SHA-256. Used for projects that publish no checksum manifest
	// (see ToolInfo.ChecksumFromReleaseAPI). Assets without a sha256 digest are omitted.
	FetchReleaseAssetDigests(ctx context.Context, repoOwner, repoName, tag string) (map[string]string, error)
}

// FileUpdater defines the interface for file operations.
type FileUpdater interface {
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, content []byte, perm os.FileMode) error
	BackupFile(path string) error
}

// VersionLogger defines the interface for logging version check results.
type VersionLogger interface {
	Info(msg string)
	Error(msg string)
	Warn(msg string)
}

// ChecksumPin ties an env var to the SHA-256 of a specific release asset so the digest
// can be kept in lockstep with the tool's version. When the tool version changes, the
// updater reads the release's digests and rewrites the pinned digest (see
// VersionUpdateService.resolveChecksumUpdates). Requires the owning ToolInfo to set
// RepoOwner, RepoName, and a digest source: ChecksumManifestAsset or ChecksumFromReleaseAPI.
type ChecksumPin struct {
	EnvVar    string // env var holding the digest, e.g. "OSV_SCANNER_SHA256_LINUX_AMD64"
	AssetName string // release asset whose SHA-256 is pinned, e.g. "osv-scanner_linux_amd64"
}

// ToolInfo represents a tool with its version configuration.
type ToolInfo struct {
	EnvVars      []string // Multiple env vars may use the same tool
	RepoURL      string   // GitHub repository URL
	RepoOwner    string   // GitHub owner
	RepoName     string   // GitHub repository name
	GoModulePath string   // Go module path for proxy.golang.org lookup (optional, takes precedence over GitHub)
	// MaxGoMinor pins this tool to builds that still support Go 1.<MaxGoMinor>. When the
	// resolved latest version's go.mod 'go' directive requires a newer toolchain than the
	// project runs, the update is held back so `go install` keeps working. 0 = no constraint.
	MaxGoMinor int
	// ChecksumManifestAsset is the release asset that lists SHA-256 digests for the other
	// assets (e.g. "osv-scanner_SHA256SUMS"). One digest source (this or
	// ChecksumFromReleaseAPI) is required when ChecksumPins is non-empty.
	ChecksumManifestAsset string
	// ChecksumFromReleaseAPI takes the pinned digests from the GitHub Releases API's per-asset
	// "digest" field instead of a manifest asset, for projects that publish no checksum
	// manifest (e.g. squawk). GitHub computes that digest itself for every uploaded asset.
	ChecksumFromReleaseAPI bool
	// ChecksumPins are env vars pinned to release-asset digests, refreshed in lockstep with
	// the tool version. Requires RepoOwner/RepoName and a digest source.
	ChecksumPins []ChecksumPin
}

// CheckResult represents the result of a version check.
type CheckResult struct {
	Tool           string
	EnvVars        []string
	CurrentVersion string
	LatestVersion  string
	// Status is "up-to-date", "update-available", "checksum-update", "digest-refresh",
	// "major-skipped", "go-version-held", "pin-recommended", "untracked", or "error".
	Status string
	Error  error
	// ChecksumUpdates maps env var -> new lowercase-hex SHA-256 digest that must be written
	// to keep checksum pins in lockstep with the tool version. Nil/empty when no digest
	// change is required. Populated by resolveChecksumUpdates.
	ChecksumUpdates map[string]string
	// References are pinned values to rewrite wherever they appear in the scanned files (env
	// files and the .github tree): image references, and checksum digests that are repeated
	// outside their env var. Image results carry no EnvVars; they change only through these.
	References []ReferenceUpdate
}

// GitHubRelease represents a GitHub release response.
type GitHubRelease struct {
	TagName string `json:"tag_name"`
	Name    string `json:"name"`
}

// GoRelease represents a Go release from go.dev/dl API.
type GoRelease struct {
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
}

// GoProxyInfo represents a Go proxy API response for module version lookup.
type GoProxyInfo struct {
	Version string `json:"Version"`
	Time    string `json:"Time"`
}

// realVersionChecker implements VersionChecker using GitHub API.
type realVersionChecker struct {
	httpClient *http.Client
	useGHCLI   bool
}

// NewVersionChecker creates a new version checker.
func NewVersionChecker(useGHCLI bool) VersionChecker {
	return &realVersionChecker{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		useGHCLI:   useGHCLI,
	}
}

// GoDevAPIURL is the URL for the official Go download API.
const GoDevAPIURL = "https://go.dev/dl/?mode=json"

// CheckLatestVersion checks the latest version from GitHub releases or Go proxy.
func (r *realVersionChecker) CheckLatestVersion(ctx context.Context, repoURL, goModulePath string) (string, error) {
	// Priority 1: Go proxy API for tools with GoModulePath
	if goModulePath != "" {
		return r.checkGoProxyVersion(ctx, goModulePath)
	}

	// Priority 2: go.dev API for Go itself
	if repoURL == "https://go.dev" || repoURL == "https://github.com/golang/go" {
		return r.checkGoVersion(ctx)
	}

	// Priority 3: gh CLI if available and preferred
	if r.useGHCLI {
		version, err := r.checkViaGHCLI(ctx, repoURL)
		if err == nil {
			return version, nil
		}
		// Fall through to API if gh CLI fails
	}

	// Priority 4: GitHub API
	return r.checkViaAPI(ctx, repoURL)
}

// checkViaGHCLI uses gh CLI to check latest version.
func (r *realVersionChecker) checkViaGHCLI(_ context.Context, repoURL string) (string, error) {
	parts := strings.Split(strings.TrimPrefix(repoURL, "https://github.com/"), "/")
	if len(parts) < 2 {
		return "", fmt.Errorf("%w: %s", ErrInvalidRepoURL, repoURL)
	}

	repo := fmt.Sprintf("%s/%s", parts[0], parts[1])
	output, err := sh.Output("gh", "api", fmt.Sprintf("repos/%s/releases/latest", repo))
	if err != nil {
		return "", err
	}

	var release GitHubRelease
	if err := json.Unmarshal([]byte(output), &release); err != nil {
		return "", fmt.Errorf("failed to parse release JSON: %w", err)
	}

	return release.TagName, nil
}

// checkViaAPI uses direct GitHub API to check latest version.
func (r *realVersionChecker) checkViaAPI(ctx context.Context, repoURL string) (string, error) {
	parts := strings.Split(strings.TrimPrefix(repoURL, "https://github.com/"), "/")
	if len(parts) < 2 {
		return "", fmt.Errorf("%w: %s", ErrInvalidRepoURL, repoURL)
	}

	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", parts[0], parts[1])

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			// Log error but don't override the main return error
			_ = closeErr
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("%w: status %d: %s", ErrGitHubAPI, resp.StatusCode, string(body))
	}

	var release GitHubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", err
	}

	return release.TagName, nil
}

// ErrGoDevAPI is returned when the go.dev API fails.
var ErrGoDevAPI = errors.New("go.dev API error")

// ErrGoProxyAPI is returned when the Go proxy API fails.
var ErrGoProxyAPI = errors.New("go proxy API error")

// GoProxyAPIURL is the base URL for the Go proxy API.
const GoProxyAPIURL = "https://proxy.golang.org"

// checkGoVersion uses the official go.dev API to check the latest stable Go version.
func (r *realVersionChecker) checkGoVersion(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", GoDevAPIURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			_ = closeErr
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("%w: status %d: %s", ErrGoDevAPI, resp.StatusCode, string(body))
	}

	var releases []GoRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return "", fmt.Errorf("failed to parse go.dev releases JSON: %w", err)
	}

	// Find the first stable release
	for _, release := range releases {
		if release.Stable {
			return release.Version, nil
		}
	}

	return "", fmt.Errorf("%w: no stable releases found", ErrGoDevAPI)
}

// checkGoProxyVersion uses the Go proxy API to check the latest version of a Go module.
func (r *realVersionChecker) checkGoProxyVersion(ctx context.Context, modulePath string) (string, error) {
	// Build the proxy URL: https://proxy.golang.org/{module}/@latest
	apiURL := fmt.Sprintf("%s/%s/@latest", GoProxyAPIURL, modulePath)

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			_ = closeErr
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("%w: status %d: %s", ErrGoProxyAPI, resp.StatusCode, string(body))
	}

	var info GoProxyInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return "", fmt.Errorf("failed to parse Go proxy JSON: %w", err)
	}

	if info.Version == "" {
		return "", fmt.Errorf("%w: empty version in response", ErrGoProxyAPI)
	}

	return info.Version, nil
}

// goDirectiveRegexp matches the 'go' directive in a go.mod file, capturing major and
// minor (e.g. "go 1.26.0" -> "1", "26"; "go 1.26rc1" -> "1", "26").
var goDirectiveRegexp = regexp.MustCompile(`(?m)^go[ \t]+(\d+)\.(\d+)`)

// ErrGoModDirective is returned when a module's go.mod 'go' directive cannot be resolved.
var ErrGoModDirective = errors.New("go.mod 'go' directive error")

// CheckModuleGoRequirement fetches the go.mod for a specific module version from the Go
// proxy and returns the major and minor Go version required by its 'go' directive.
func (r *realVersionChecker) CheckModuleGoRequirement(ctx context.Context, modulePath, version string) (int, int, error) {
	// Build the proxy URL: https://proxy.golang.org/{module}/@v/{version}.mod
	apiURL := fmt.Sprintf("%s/%s/@v/%s.mod", GoProxyAPIURL, modulePath, version)

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return 0, 0, err
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			_ = closeErr
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, 0, fmt.Errorf("%w: status %d: %s", ErrGoModDirective, resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, 0, err
	}

	matches := goDirectiveRegexp.FindSubmatch(body)
	if len(matches) < 3 {
		// No 'go' directive found; treat as unconstrained (very old modules omit it).
		return 0, 0, nil
	}

	major, err := strconv.Atoi(string(matches[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("%w: invalid major %q", ErrGoModDirective, matches[1])
	}
	minor, err := strconv.Atoi(string(matches[2]))
	if err != nil {
		return 0, 0, fmt.Errorf("%w: invalid minor %q", ErrGoModDirective, matches[2])
	}

	return major, minor, nil
}

// ErrReleaseChecksums is returned when a release checksum manifest cannot be fetched or parsed.
var ErrReleaseChecksums = errors.New("release checksum manifest error")

// sha256ManifestLineRegexp matches a checksum-manifest line "<64-hex><spaces>[*]<asset>",
// the format emitted by sha256sum / GoReleaser (the optional '*' marks binary mode).
var sha256ManifestLineRegexp = regexp.MustCompile(`(?m)^([0-9a-fA-F]{64})[ \t]+\*?(\S+)[ \t]*$`)

// hex64Regexp matches a lowercase 64-char hex SHA-256 digest.
var hex64Regexp = regexp.MustCompile(`^[0-9a-f]{64}$`)

// isHex64 reports whether s is exactly 64 lowercase hex characters.
func isHex64(s string) bool { return hex64Regexp.MatchString(s) }

// FetchReleaseChecksums downloads a GitHub release's checksum manifest asset for the given
// tag and returns a map of release-asset name -> lowercase-hex SHA-256. It uses the public
// release download endpoint (no API token required, not subject to the low API rate limit).
func (r *realVersionChecker) FetchReleaseChecksums(ctx context.Context, repoOwner, repoName, tag, manifestAsset string) (map[string]string, error) {
	if repoOwner == "" || repoName == "" || tag == "" || manifestAsset == "" {
		return nil, fmt.Errorf("%w: missing owner/repo/tag/asset", ErrReleaseChecksums)
	}

	// https://github.com/<owner>/<repo>/releases/download/<tag>/<asset> (302 -> CDN; the
	// default client follows redirects). Path elements are tool metadata, not user input.
	downloadURL := fmt.Sprintf("https://github.com/%s/%s/releases/download/%s/%s",
		repoOwner, repoName, tag, manifestAsset)

	req, err := http.NewRequestWithContext(ctx, "GET", downloadURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			_ = closeErr
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("%w: %s: status %d: %s", ErrReleaseChecksums, downloadURL, resp.StatusCode, strings.TrimSpace(string(body)))
	}

	// Checksum manifests are tiny; cap the read to guard against a surprising body.
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	checksums := make(map[string]string)
	for _, m := range sha256ManifestLineRegexp.FindAllSubmatch(body, -1) {
		asset := string(m[2])
		// Manifests list bare asset names, but tolerate a leading path just in case.
		if idx := strings.LastIndexAny(asset, "/\\"); idx >= 0 {
			asset = asset[idx+1:]
		}
		checksums[asset] = strings.ToLower(string(m[1]))
	}

	if len(checksums) == 0 {
		return nil, fmt.Errorf("%w: no checksum entries parsed from %s", ErrReleaseChecksums, manifestAsset)
	}

	return checksums, nil
}

// githubAPIBaseURL is the GitHub REST API root.
const githubAPIBaseURL = "https://api.github.com"

// gitHubReleaseAssets is the part of a GitHub Releases API response that carries asset digests.
type gitHubReleaseAssets struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name string `json:"name"`
		// Digest is "sha256:<hex>"; null for assets uploaded before GitHub began computing
		// digests (mid-2025), which leaves those assets out of the result.
		Digest string `json:"digest"`
	} `json:"assets"`
}

// FetchReleaseAssetDigests reads the release tagged tag from the GitHub Releases API and returns
// each asset's GitHub-computed SHA-256 (asset name -> lowercase hex). It uses the gh CLI when
// available (authenticated, higher rate limit) and falls back to the unauthenticated REST API.
func (r *realVersionChecker) FetchReleaseAssetDigests(ctx context.Context, repoOwner, repoName, tag string) (map[string]string, error) {
	if repoOwner == "" || repoName == "" || tag == "" {
		return nil, fmt.Errorf("%w: missing owner/repo/tag", ErrReleaseChecksums)
	}

	apiPath := fmt.Sprintf("repos/%s/%s/releases/tags/%s", repoOwner, repoName, url.PathEscape(tag))
	body, err := r.githubAPIGet(ctx, apiPath)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrReleaseChecksums, apiPath, err)
	}

	var release gitHubReleaseAssets
	if err := json.Unmarshal(body, &release); err != nil {
		return nil, fmt.Errorf("%w: parse %s: %w", ErrReleaseChecksums, apiPath, err)
	}
	// The digests are only trustworthy for the release that was asked for.
	if release.TagName != tag {
		return nil, fmt.Errorf("%w: %s returned release %q, want %q", ErrReleaseChecksums, apiPath, release.TagName, tag)
	}

	digests := make(map[string]string, len(release.Assets))
	for _, asset := range release.Assets {
		hex, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(asset.Digest)), "sha256:")
		if !ok || !isHex64(hex) {
			continue
		}
		digests[asset.Name] = hex
	}
	if len(digests) == 0 {
		return nil, fmt.Errorf("%w: release %s of %s/%s has no asset sha256 digests", ErrReleaseChecksums, tag, repoOwner, repoName)
	}
	return digests, nil
}

// githubAPIGet returns the body of a GitHub REST API GET for apiPath (e.g. "repos/o/r/releases/tags/v1").
// The gh CLI is tried first when enabled; on failure the unauthenticated REST API is used.
func (r *realVersionChecker) githubAPIGet(ctx context.Context, apiPath string) ([]byte, error) {
	if r.useGHCLI {
		if output, err := sh.Output("gh", "api", apiPath); err == nil {
			return []byte(output), nil
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, githubAPIBaseURL+"/"+apiPath, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("%w: status %d: %s", ErrGitHubAPI, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

// realFileUpdater implements FileUpdater using os package.
type realFileUpdater struct{}

// NewFileUpdater creates a new file updater.
func NewFileUpdater() FileUpdater {
	return &realFileUpdater{}
}

// ReadFile reads a file from disk.
func (r *realFileUpdater) ReadFile(path string) ([]byte, error) {
	//nolint:gosec // Path is controlled by the application
	return os.ReadFile(path)
}

// WriteFile writes content to a file.
func (r *realFileUpdater) WriteFile(path string, content []byte, perm os.FileMode) error {
	return os.WriteFile(path, content, perm)
}

// BackupFile creates a backup of the file.
func (r *realFileUpdater) BackupFile(path string) error {
	//nolint:gosec // Path is controlled by the application
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	backupPath := path + ".backup"
	return os.WriteFile(backupPath, content, 0o600) //nolint:gosec // G703: backupPath is derived from path+".backup", controlled by application
}

// consoleLogger implements VersionLogger using os.Stdout.
type consoleLogger struct{}

// NewConsoleLogger creates a new console logger.
func NewConsoleLogger() VersionLogger {
	return &consoleLogger{}
}

// Info logs an info message.
func (c *consoleLogger) Info(msg string) {
	_, _ = os.Stdout.WriteString(msg + "\n")
}

// Error logs an error message.
func (c *consoleLogger) Error(msg string) {
	_, _ = os.Stdout.WriteString("ERROR: " + msg + "\n")
}

// Warn logs a warning message.
func (c *consoleLogger) Warn(msg string) {
	_, _ = os.Stdout.WriteString("WARN: " + msg + "\n")
}

// VersionUpdateService orchestrates the version update process.
type VersionUpdateService struct {
	checker            VersionChecker
	updater            FileUpdater
	logger             VersionLogger
	dryRun             bool
	allowMajorUpgrades bool
	delay              time.Duration
	// imageRegistry resolves image tags and digests; nil skips image pin checks.
	imageRegistry ImageRegistry
	// refreshImageDigests rewrites an image pin's digest when its tag was re-pushed.
	refreshImageDigests bool
}

// NewVersionUpdateService creates a new version update service. Image pins are skipped until
// an ImageRegistry is set (SetImageRegistry); image digest refresh is on by default.
func NewVersionUpdateService(checker VersionChecker, updater FileUpdater, logger VersionLogger, dryRun, allowMajorUpgrades bool, delay time.Duration) *VersionUpdateService {
	return &VersionUpdateService{
		checker:             checker,
		updater:             updater,
		logger:              logger,
		dryRun:              dryRun,
		allowMajorUpgrades:  allowMajorUpgrades,
		delay:               delay,
		refreshImageDigests: true,
	}
}

// SetImageRegistry sets the registry used to check image pins (nil disables image checks).
func (s *VersionUpdateService) SetImageRegistry(registry ImageRegistry) {
	s.imageRegistry = registry
}

// SetRefreshImageDigests controls whether an image pin whose tag was re-pushed (same tag, new
// digest) gets the new digest written. Pinned tags are full versions, so a re-push is a rebuild
// of the same release, typically for base-image security fixes; refreshing picks those up.
func (s *VersionUpdateService) SetRefreshImageDigests(enabled bool) {
	s.refreshImageDigests = enabled
}

// GetToolDefinitions returns the list of tools to check with their GitHub repos.
func GetToolDefinitions() map[string]*ToolInfo {
	tools := make(map[string]*ToolInfo)

	// Define unique tools with their version-resolution source.
	//
	// IMPORTANT: the version source MUST match how each tool is actually installed,
	// otherwise "latest" is checked against the wrong list and drifts from what the
	// pinned installer resolves:
	//
	//   - go-install tools ("go install <module>@<version>") resolve versions through
	//     the Go module proxy against git *tags* — they never consult GitHub Releases.
	//     Set goModulePath so we query proxy.golang.org/<module>/@latest, which mirrors
	//     `go install @latest` exactly (highest *stable* semver tag; pre-releases and
	//     pseudo-versions excluded). This is the only correct source. Examples that
	//     prove why GitHub Releases is wrong for these:
	//       * golang.org/x/vuln (govulncheck) is tagged through v1.7.0, but the newest
	//         GitHub Release is a stale v1.1.4 (the team stopped cutting Release pages
	//         after Jan 2025 while continuing to tag).
	//       * swaggo/swag marks a pre-release v2.0.0-rc5 as its "latest" GitHub Release,
	//         while `go install ...@latest` resolves to the stable v1.16.6.
	//     For /vN modules the goModulePath includes the major suffix (e.g. .../v2) so
	//     @latest stays within the major the pinned `go install .../v2/...` uses.
	//
	//   - binary-download tools (release tarballs, install.sh, brew) and CalVer-tagged
	//     tools must use GitHub Releases (goModulePath left empty):
	//       * staticcheck ships CalVer product tags (2026.1); its Go module semver is
	//         only v0.7.0, so the proxy would report the wrong value.
	//       * release binaries (mage-x, go-pre-commit, gitleaks, golangci-lint,
	//         goreleaser, squawk, guardian tools) only exist as assets on GitHub Releases.
	//
	// A tool is only checked when at least one of its env vars is set in the scanned env
	// files, so repositories that do not use a tool (or have not synced its env file yet)
	// are left alone.
	definitions := []struct {
		key          string
		envVars      []string
		repoOwner    string
		repoName     string
		goModulePath string // Go module path for proxy.golang.org lookup (git tags); empty = use GitHub Releases
	}{
		// --- go-install tools: version resolved via the Go module proxy (git tags) ---
		{"go-coverage", []string{"GO_COVERAGE_VERSION"}, "mrz1836", "go-coverage", "github.com/mrz1836/go-coverage"},
		// gofumpt is tracked as two proxy pins for the same reason as benchstat below: it
		// raises its go.mod 'go' directive over time (v0.12.0 requires Go 1.26), so the
		// newest build will not `go install` on an older toolchain. go-pre-commit and mage-x
		// pick per-runner via the _LATEST / _LATEST_MIN_GO env vars (see 10-pre-commit.env,
		// 10-mage-x.env):
		//   - gofumpt        -> *_FUMPT_VERSION_LATEST / MAGE_X_GOFUMPT_VERSION_LATEST: proxy @latest.
		//   - gofumpt-go125  -> GO_PRE_COMMIT_FUMPT_VERSION / MAGE_X_GOFUMPT_VERSION: held to builds
		//                       supporting Go 1.25 (MaxGoMinor set below) so 1.25.x repos keep working.
		{"gofumpt", []string{"MAGE_X_GOFUMPT_VERSION_LATEST", "GO_PRE_COMMIT_FUMPT_VERSION_LATEST"}, "mvdan", "gofumpt", "mvdan.cc/gofumpt"},
		{"gofumpt-go125", []string{"MAGE_X_GOFUMPT_VERSION", "GO_PRE_COMMIT_FUMPT_VERSION"}, "mvdan", "gofumpt", "mvdan.cc/gofumpt"},
		{"govulncheck", []string{"MAGE_X_GOVULNCHECK_VERSION", "GOVULNCHECK_VERSION"}, "golang", "vuln", "golang.org/x/vuln"},
		{"mockgen", []string{"MAGE_X_MOCKGEN_VERSION"}, "uber-go", "mock", "go.uber.org/mock"},
		{"nancy", []string{"MAGE_X_NANCY_VERSION", "NANCY_VERSION"}, "sonatype-nexus-community", "nancy", "github.com/sonatype-nexus-community/nancy/v2"},
		{"swag", []string{"MAGE_X_SWAG_VERSION"}, "swaggo", "swag", "github.com/swaggo/swag"},
		{"yamlfmt", []string{"MAGE_X_YAMLFMT_VERSION"}, "google", "yamlfmt", "github.com/google/yamlfmt"},
		{"mage", []string{"MAGE_X_MAGE_VERSION"}, "magefile", "mage", "github.com/magefile/mage"},
		// Go proxy-based tool with no semver tags (pseudo-versions like v0.0.0-YYYYMMDDHHMMSS-commitSHA).
		// benchstat is tracked as two pins because golang.org/x/perf periodically raises its go.mod
		// 'go' directive, breaking `go install` on older toolchains (see 10-mage-x.env):
		//   - benchstat        -> MAGE_X_BENCHSTAT_VERSION_LATEST: always the proxy @latest.
		//   - benchstat-go125  -> MAGE_X_BENCHSTAT_VERSION: held to builds supporting Go 1.25
		//                         (MaxGoMinor set below) so 1.25.x runners keep working.
		{"benchstat", []string{"MAGE_X_BENCHSTAT_VERSION_LATEST"}, "", "", "golang.org/x/perf"},
		{"benchstat-go125", []string{"MAGE_X_BENCHSTAT_VERSION"}, "", "", "golang.org/x/perf"},
		// OpenAPI contract-check tools (10-openapi.env): magex installs both with
		// `go install <module>@<version>`, so the proxy is the version source. Neither gets a
		// MaxGoMinor hold: the pinned versions already require Go 1.26 (oasdiff v1.42.0: go 1.26.0,
		// vacuum v0.43.0: go 1.26.10), so no older-Go build exists to hold back to. They run only
		// in the contract-checks job, on the primary Go version without GOTOOLCHAIN=local, where
		// `go install` switches to the toolchain a module requires.
		{"oasdiff", []string{"MAGE_X_OASDIFF_VERSION"}, "oasdiff", "oasdiff", "github.com/oasdiff/oasdiff"},
		{"vacuum", []string{"MAGE_X_VACUUM_VERSION"}, "daveshanley", "vacuum", "github.com/daveshanley/vacuum"},
		// --- binary-download / CalVer tools: version resolved via GitHub Releases ---
		{"mage-x", []string{"MAGE_X_VERSION"}, "mrz1836", "mage-x", ""},                                                                     // release tarball asset
		{"go-pre-commit", []string{"GO_PRE_COMMIT_VERSION"}, "mrz1836", "go-pre-commit", ""},                                                // release tarball asset
		{"gitleaks", []string{"MAGE_X_GITLEAKS_VERSION", "GITLEAKS_VERSION", "GO_PRE_COMMIT_GITLEAKS_VERSION"}, "gitleaks", "gitleaks", ""}, // release binary
		{"golangci-lint", []string{"MAGE_X_GOLANGCI_LINT_VERSION", "GO_PRE_COMMIT_GOLANGCI_LINT_VERSION"}, "golangci", "golangci-lint", ""}, // install.sh binary
		{"goreleaser", []string{"MAGE_X_GORELEASER_VERSION"}, "goreleaser", "goreleaser", ""},                                               // install script / brew binary
		{"staticcheck", []string{"MAGE_X_STATICCHECK_VERSION"}, "dominikh", "go-tools", ""},                                                 // CalVer tags (2026.1); module semver (v0.7.0) diverges
		// osv-scanner is installed from the pinned prebuilt GitHub release binary (verified
		// against committed SHA-256 pins; see ChecksumPins below and fortress-security-scans.yml),
		// so its version MUST resolve via GitHub Releases — the source of the assets we download
		// and checksum — not the Go module proxy. Resolving from the proxy could select a /v2 git
		// tag whose release/assets are absent or lag, which resolveChecksumUpdates would then hold.
		{"osv-scanner", []string{"MAGE_X_OSV_SCANNER_VERSION", "OSV_SCANNER_VERSION"}, "google", "osv-scanner", ""}, // release binary + checksum manifest
		// squawk (10-migrations.env) is a Rust binary that magex downloads from the release and
		// verifies against per-platform SHA-256 pins (see ChecksumPins below).
		{"squawk", []string{"MAGE_X_SQUAWK_VERSION"}, "sbdchd", "squawk", ""}, // release binary + per-asset API digests
		// Guardian CI tools (release binaries; releases track tags)
		{"act", []string{"GUARDIAN_ACT_VERSION"}, "nektos", "act", ""},
		{"actionlint", []string{"GUARDIAN_ACTIONLINT_VERSION"}, "rhysd", "actionlint", ""},
		{"go-sarif", []string{"GUARDIAN_GO_SARIF_VERSION"}, "owenrumney", "go-sarif", ""},
	}

	for _, def := range definitions {
		var repoURL string
		if def.repoOwner != "" && def.repoName != "" {
			repoURL = fmt.Sprintf("https://github.com/%s/%s", def.repoOwner, def.repoName)
		}
		tools[def.key] = &ToolInfo{
			EnvVars:      def.envVars,
			RepoURL:      repoURL,
			RepoOwner:    def.repoOwner,
			RepoName:     def.repoName,
			GoModulePath: def.goModulePath,
		}
	}

	// benchstat-go125 must keep installing on this project's Go 1.25.x toolchain, so hold
	// it back whenever the proxy @latest bumps golang.org/x/perf's 'go' directive past 1.25.
	tools["benchstat-go125"].MaxGoMinor = 25

	// gofumpt-go125 is the baseline pin that must keep installing on Go 1.25.x repos that
	// sync these env files, so hold it back whenever the proxy @latest bumps gofumpt's 'go'
	// directive past 1.25 (as v0.12.0 did, requiring Go 1.26).
	tools["gofumpt-go125"].MaxGoMinor = 25

	// OSV-Scanner is installed in CI from a pinned prebuilt release binary whose SHA-256 is
	// verified against committed digests (see the "Install OSV-Scanner" step in
	// fortress-security-scans.yml). Those digests MUST move in lockstep with the version, so
	// register the release checksum manifest and the per-platform digest env vars; the
	// updater refreshes them whenever OSV_SCANNER_VERSION changes. RepoOwner/RepoName are
	// already set above (google/osv-scanner) and drive the release download URL.
	tools["osv-scanner"].ChecksumManifestAsset = "osv-scanner_SHA256SUMS"
	tools["osv-scanner"].ChecksumPins = []ChecksumPin{
		{EnvVar: "OSV_SCANNER_SHA256_LINUX_AMD64", AssetName: "osv-scanner_linux_amd64"},
		{EnvVar: "OSV_SCANNER_SHA256_LINUX_ARM64", AssetName: "osv-scanner_linux_arm64"},
	}

	// squawk is installed by magex from the pinned release binary, verified against the
	// per-platform digests in 10-migrations.env. squawk publishes no checksum manifest, so the
	// digests come from the GitHub Releases API, which reports GitHub's own SHA-256 of every
	// asset. They move in lockstep with MAGE_X_SQUAWK_VERSION: a bump is held unless all five
	// digests resolve for the new release.
	tools["squawk"].ChecksumFromReleaseAPI = true
	tools["squawk"].ChecksumPins = []ChecksumPin{
		{EnvVar: "MAGE_X_SQUAWK_SHA256_LINUX_AMD64", AssetName: "squawk-linux-x64"},
		{EnvVar: "MAGE_X_SQUAWK_SHA256_LINUX_ARM64", AssetName: "squawk-linux-arm64"},
		{EnvVar: "MAGE_X_SQUAWK_SHA256_DARWIN_AMD64", AssetName: "squawk-darwin-x64"},
		{EnvVar: "MAGE_X_SQUAWK_SHA256_DARWIN_ARM64", AssetName: "squawk-darwin-arm64"},
		{EnvVar: "MAGE_X_SQUAWK_SHA256_WINDOWS_AMD64", AssetName: "squawk-windows-x64.exe"},
	}

	// Special case: Go itself uses go.dev API instead of GitHub releases
	tools["go"] = &ToolInfo{
		EnvVars:   []string{"GOVULNCHECK_GO_VERSION"},
		RepoURL:   "https://go.dev", // Triggers special handling in CheckLatestVersion
		RepoOwner: "golang",
		RepoName:  "go",
	}

	return tools
}

// Run executes the version update process across the given env files.
func (s *VersionUpdateService) Run(ctx context.Context, envFiles []string) error {
	return s.RunWithTreeFiles(ctx, envFiles, nil)
}

// RunWithTreeFiles executes the version update process for a repository.
//
// This function performs the following steps:
// - Reads the env files (tool versions, checksum pins, image pins) and the tree files
// - Checks every tool pinned in the env files, keeps min-Go boundaries and checksum pins in
// lockstep, and checks every image pin present in the files
// - Displays the results table
// - Writes the changes (update mode) or lists the files that would change (dry run)
//
// Parameters:
// - ctx: Cancels the registry and API lookups
// - envFiles: the synced .github/env/*.env files; env-var assignments are rewritten only here
// - treeFiles: other .github files (workflows, actions, fixtures, docs) that may repeat a pinned
// value. They are scanned for literal image pins and receive every ReferenceUpdate, so copies
// of an image reference or checksum digest move with the pin. Binary files are ignored.
//
// Returns:
// - An error when a file cannot be read, backed up, or written; failed lookups are reported in
// the results table instead
//
// Side Effects:
// - Network calls to GitHub, the Go proxy, and the image registry; in update mode, writes the
// changed files and a .backup copy of each
func (s *VersionUpdateService) RunWithTreeFiles(ctx context.Context, envFiles, treeFiles []string) error {
	// Log the execution mode immediately
	if s.dryRun {
		s.logger.Info("🔍 Running in DRY RUN mode - no changes will be applied")
	} else {
		s.logger.Info("✏️  Running in UPDATE mode - changes will be applied")
	}
	s.logger.Info("")

	// Read all env files and combine content for version extraction
	envContents := make(map[string][]byte, len(envFiles))
	scanned := make([]scannedFile, 0, len(envFiles)+len(treeFiles))
	var combinedContent []byte
	for _, filePath := range envFiles {
		content, err := s.updater.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", filePath, err)
		}
		envContents[filePath] = content
		scanned = append(scanned, scannedFile{path: filePath, content: content})
		combinedContent = append(combinedContent, content...)
		combinedContent = append(combinedContent, '\n')
	}

	// Read the rest of the .github tree; only text files can hold a pinned copy.
	treeContents := make(map[string][]byte, len(treeFiles))
	for _, filePath := range treeFiles {
		content, err := s.updater.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", filePath, err)
		}
		if len(content) == 0 || bytes.IndexByte(content, 0) >= 0 {
			continue
		}
		treeContents[filePath] = content
		scanned = append(scanned, scannedFile{path: filePath, content: content})
	}

	if len(treeFiles) > 0 {
		s.logger.Info(fmt.Sprintf("📂 Loaded %d env files and %d other .github files for version checking", len(envFiles), len(treeContents)))
	} else {
		s.logger.Info(fmt.Sprintf("📂 Loaded %d env files for version checking", len(envFiles)))
	}

	// Get tool definitions and extract current versions from the combined env content. Tools
	// that none of the env files pin are skipped: there is nothing to update.
	tools := GetToolDefinitions()
	currentVersions := s.extractVersions(combinedContent, tools)
	tools = s.pinnedTools(tools, currentVersions)
	imagePins := s.findImagePins(combinedContent, scanned)

	// Calculate estimated time
	checkCount := len(tools) + len(imagePins)
	// Estimate: (n-1) delays between n requests + avg API response time per check (~2 seconds)
	estimatedSeconds := int((time.Duration(max(checkCount-1, 0)) * s.delay).Seconds()) + (checkCount * 2)

	s.logger.Info(fmt.Sprintf("🔍 Checking %d tools and %d image pins for updates (estimated time: ~%d seconds)...", len(tools), len(imagePins), estimatedSeconds))
	s.logger.Info("")

	// Check latest versions
	results := s.checkVersions(ctx, tools, currentVersions)

	// Keep the benchstat and gofumpt Go-version boundaries in sync with the resolved latest
	// builds so the per-runner selection (setup-benchstat; go-pre-commit/mage-x for gofumpt)
	// stays correct across Go releases.
	results = s.maintainBenchstatMinGo(ctx, results, combinedContent)
	results = s.maintainGofumptMinGo(ctx, results, combinedContent)

	// Keep checksum-pinned digests (e.g. OSV-Scanner's release-binary SHA-256s) in lockstep
	// with the resolved versions. Runs for every mode so dry runs surface pending digest
	// refreshes too.
	results = s.resolveChecksumUpdates(ctx, tools, results, combinedContent)

	// Keep container image pins on the newest tag of their track, with that tag's digest.
	results = append(results, s.checkImagePins(ctx, imagePins)...)

	// Add blank line before results table
	s.logger.Info("")

	// Display results
	s.displayResults(results)

	if !s.hasUpdates(results) {
		return nil
	}
	changes := s.planFileChanges(envContents, treeContents, results)
	if s.dryRun {
		s.previewFileChanges(changes)
		return nil
	}
	return s.applyFileChanges(changes)
}

// pinnedTools returns the tools that have a current version in the env files, logging the
// ones skipped because none of their env vars is set.
func (s *VersionUpdateService) pinnedTools(tools map[string]*ToolInfo, currentVersions map[string]string) map[string]*ToolInfo {
	pinned := make(map[string]*ToolInfo, len(tools))
	var skipped []string
	for key, tool := range tools {
		if currentVersions[key] == "" {
			skipped = append(skipped, key)
			continue
		}
		pinned[key] = tool
	}
	if len(skipped) > 0 {
		slices.Sort(skipped)
		s.logger.Info(fmt.Sprintf("⏭  Skipping %d tool(s) not pinned in the env files: %s", len(skipped), strings.Join(skipped, ", ")))
	}
	return pinned
}

// extractVersions extracts current versions from the file content.
func (s *VersionUpdateService) extractVersions(content []byte, tools map[string]*ToolInfo) map[string]string {
	versions := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(content))

	// Create a map of env var to tool key
	envVarToTool := make(map[string]string)
	for toolKey, tool := range tools {
		for _, envVar := range tool.EnvVars {
			envVarToTool[envVar] = toolKey
		}
	}

	// Scan file line by line
	for scanner.Scan() {
		line := scanner.Text()
		for envVar, toolKey := range envVarToTool {
			pattern := regexp.MustCompile(fmt.Sprintf(`^%s=([^#\s]+)`, regexp.QuoteMeta(envVar)))
			if matches := pattern.FindStringSubmatch(line); len(matches) > 1 {
				// Keep the first version found for each tool to detect if any env var needs updating
				if _, exists := versions[toolKey]; !exists {
					versions[toolKey] = strings.TrimSpace(matches[1])
				}
				break
			}
		}
	}

	return versions
}

// checkVersions checks the latest versions for all tools.
func (s *VersionUpdateService) checkVersions(ctx context.Context, tools map[string]*ToolInfo, currentVersions map[string]string) []CheckResult {
	results := make([]CheckResult, 0, len(tools))

	// Sort tools by key for consistent output
	toolKeys := make([]string, 0, len(tools))
	for key := range tools {
		toolKeys = append(toolKeys, key)
	}
	slices.Sort(toolKeys)

	for i, toolKey := range toolKeys {
		tool := tools[toolKey]

		// Add delay between requests to avoid rate limiting
		if i > 0 {
			time.Sleep(s.delay)
		}

		// Show progress
		s.logger.Info(fmt.Sprintf("[%d/%d] Checking %s...", i+1, len(toolKeys), toolKey))

		currentVersion := currentVersions[toolKey]
		latestVersion, err := s.checker.CheckLatestVersion(ctx, tool.RepoURL, tool.GoModulePath)

		// Hold Go-version-constrained pins back when the resolved latest would require a
		// newer toolchain than the project runs (e.g. benchstat raising its go.mod 'go'
		// directive to 1.26 while this project builds on Go 1.25.x). Only worth checking
		// when there is actually a newer version to move to.
		heldForGoVersion := false
		if err == nil && tool.MaxGoMinor > 0 && tool.GoModulePath != "" && latestVersion != "" &&
			s.normalizeVersion(currentVersion) != s.normalizeVersion(latestVersion) {
			heldForGoVersion = s.exceedsGoConstraint(ctx, toolKey, tool, currentVersion, latestVersion)
		}

		result := CheckResult{
			Tool:           toolKey,
			EnvVars:        tool.EnvVars,
			CurrentVersion: currentVersion,
			LatestVersion:  latestVersion,
		}

		if err != nil {
			result.Status = "error"
			result.Error = err
		} else if heldForGoVersion {
			// Newer build exists but requires a newer Go than the project runs: keep the pin.
			result.Status = "go-version-held"
		} else if currentVersion == "latest" {
			// Special case: "latest" resolves to actual version - recommend pinning for reproducibility
			result.Status = "pin-recommended"
		} else if s.normalizeVersion(currentVersion) == s.normalizeVersion(latestVersion) {
			result.Status = "up-to-date"
		} else if s.isMajorUpgrade(currentVersion, latestVersion) && !s.allowMajorUpgrades {
			// Major upgrade detected but not allowed - skip with notification
			result.Status = "major-skipped"
		} else {
			result.Status = "update-available"
		}

		// Log version result inline so users watching live output can see what was found
		switch result.Status {
		case "error":
			s.logger.Warn(fmt.Sprintf("       %s: error fetching version: %v", toolKey, err))
		case "up-to-date":
			s.logger.Info(fmt.Sprintf("       %s: %s (up-to-date)", toolKey, latestVersion))
		case "go-version-held":
			s.logger.Info(fmt.Sprintf("       %s: holding at %s (latest %s needs a newer Go than 1.%d)", toolKey, currentVersion, latestVersion, tool.MaxGoMinor))
		case "update-available":
			s.logger.Info(fmt.Sprintf("       %s: %s -> %s (update available)", toolKey, currentVersion, latestVersion))
		case "major-skipped":
			s.logger.Info(fmt.Sprintf("       %s: %s -> %s (major upgrade skipped)", toolKey, currentVersion, latestVersion))
		case "pin-recommended":
			s.logger.Info(fmt.Sprintf("       %s: resolved to %s (pin recommended)", toolKey, latestVersion))
		}

		results = append(results, result)
	}

	return results
}

// exceedsGoConstraint reports whether the module version's go.mod 'go' directive requires
// a newer Go than tool.MaxGoMinor allows, meaning the update must be held so the pinned
// build keeps installing on the project's toolchain. It is conservative: if the Go
// requirement cannot be verified, the update is held and a warning is logged.
func (s *VersionUpdateService) exceedsGoConstraint(ctx context.Context, toolKey string, tool *ToolInfo, currentVersion, latestVersion string) bool {
	major, minor, err := s.checker.CheckModuleGoRequirement(ctx, tool.GoModulePath, latestVersion)
	if err != nil {
		s.logger.Warn(fmt.Sprintf("       %s: could not verify Go requirement for %s (%v); holding at %s",
			toolKey, latestVersion, err, currentVersion))
		return true
	}
	// Require major==1; any go.mod requiring Go 2.x (or higher minor than allowed) is too new.
	return major > 1 || minor > tool.MaxGoMinor
}

// maintainBenchstatMinGo keeps benchstatMinGoEnvVar in sync with the Go version required by
// the resolved latest benchstat build. The setup-benchstat action uses that boundary to pick,
// per runner, between the latest and Go 1.25-held pins.
func (s *VersionUpdateService) maintainBenchstatMinGo(ctx context.Context, results []CheckResult, combinedContent []byte) []CheckResult {
	return s.maintainMinGoBoundary(ctx, results, combinedContent, minGoBoundarySpec{
		latestToolKey: benchstatLatestToolKey,
		modulePath:    benchstatModulePath,
		syntheticName: "benchstat-min-go",
		minGoEnvVars:  []string{benchstatMinGoEnvVar},
	})
}

// maintainGofumptMinGo keeps the gofumpt *_LATEST_MIN_GO boundaries in sync with the Go version
// required by the resolved latest gofumpt build. go-pre-commit and mage-x use those boundaries
// to pick, per runner, between the latest and Go 1.25-held gofumpt pins.
func (s *VersionUpdateService) maintainGofumptMinGo(ctx context.Context, results []CheckResult, combinedContent []byte) []CheckResult {
	return s.maintainMinGoBoundary(ctx, results, combinedContent, minGoBoundarySpec{
		latestToolKey: gofumptLatestToolKey,
		modulePath:    gofumptModulePath,
		syntheticName: "gofumpt-min-go",
		minGoEnvVars:  gofumptMinGoEnvVars,
	})
}

// minGoBoundarySpec describes a "min-Go boundary" to maintain: the tool whose resolved latest
// version dictates the boundary, its Go module, the synthetic result name for display, and the
// env var(s) that carry the boundary across the synced files.
type minGoBoundarySpec struct {
	latestToolKey string
	modulePath    string
	syntheticName string
	minGoEnvVars  []string
}

// maintainMinGoBoundary appends a synthetic result that keeps the spec's min-Go env var(s) in
// sync with the Go version required by the resolved latest build of spec.latestToolKey. This
// keeps per-runner "latest vs Go 1.25-held" selection correct as a tool raises its go.mod 'go'
// directive over time. Results are returned unchanged when that check failed or none of the env
// vars are present in the files (projects that have not adopted them are left untouched).
func (s *VersionUpdateService) maintainMinGoBoundary(ctx context.Context, results []CheckResult, combinedContent []byte, spec minGoBoundarySpec) []CheckResult {
	// Find the resolved latest version for the driving tool (skip on error/empty).
	latest := ""
	for _, r := range results {
		if r.Tool == spec.latestToolKey && r.Status != "error" {
			latest = r.LatestVersion
			break
		}
	}
	if latest == "" {
		return results
	}

	// Only maintain boundaries that are actually present in the files.
	present := make([]string, 0, len(spec.minGoEnvVars))
	current := ""
	for _, envVar := range spec.minGoEnvVars {
		val := extractEnvValue(combinedContent, envVar)
		if val == "" {
			continue
		}
		present = append(present, envVar)
		if current == "" {
			current = val
		}
	}
	if len(present) == 0 {
		return results
	}

	major, minor, err := s.checker.CheckModuleGoRequirement(ctx, spec.modulePath, latest)
	if err != nil {
		s.logger.Warn(fmt.Sprintf("       %s: could not resolve Go requirement for latest %s %s (%v); leaving at %s",
			strings.Join(present, ","), spec.latestToolKey, latest, err, current))
		return results
	}
	if major == 0 && minor == 0 {
		// No 'go' directive found; leave the existing boundary as-is.
		return results
	}

	newBoundary := fmt.Sprintf("%d.%d", major, minor)
	status := "up-to-date"
	for _, envVar := range present {
		if extractEnvValue(combinedContent, envVar) != newBoundary {
			status = "update-available"
			break
		}
	}

	return append(results, CheckResult{
		Tool:           spec.syntheticName,
		EnvVars:        present,
		CurrentVersion: current,
		LatestVersion:  newBoundary,
		Status:         status,
	})
}

// resolveChecksumUpdates keeps checksum-pinned digests in lockstep with tool versions.
// For each tool that declares ChecksumPins, it reads the release digests for the tool's
// target version (from the checksum manifest asset, or the Releases API asset digests when
// ChecksumFromReleaseAPI is set) and records the per-asset digests that differ from what the
// env files currently hold (CheckResult.ChecksumUpdates). Each replaced digest is also queued
// as a ReferenceUpdate, so copies of it elsewhere in the .github tree move with the env var.
//
// Lockstep integrity is the priority: a version bump is NEVER written without its matching
// digests. If the digests cannot be fetched (or lack a pinned asset) for a tool that is
// being upgraded, the version bump is held by downgrading the result to "error" so the old,
// verified version+digests are left intact. When the version is already current, it also
// self-heals drifted digests by emitting a "checksum-update" result.
func (s *VersionUpdateService) resolveChecksumUpdates(ctx context.Context, tools map[string]*ToolInfo, results []CheckResult, combinedContent []byte) []CheckResult {
	for i := range results {
		r := &results[i]

		tool := tools[r.Tool]
		if tool == nil || len(tool.ChecksumPins) == 0 {
			continue
		}

		// Only act when the target version is settled: an upgrade we are about to write
		// (update-available) or the currently pinned version (up-to-date, for self-heal).
		var targetVersion string
		switch r.Status {
		case "update-available":
			targetVersion = r.LatestVersion
		case "up-to-date":
			targetVersion = r.CurrentVersion
		default:
			continue
		}
		if targetVersion == "" {
			continue
		}

		checksums, err := s.fetchPinnedChecksums(ctx, tool, targetVersion)
		if err != nil {
			if r.Status == "update-available" {
				// Never bump the version without matching digests: hold the whole update.
				s.logger.Warn(fmt.Sprintf("       %s: holding %s update — could not resolve release checksums (%v)", r.Tool, targetVersion, err))
				r.Status = "error"
				r.Error = err
			} else {
				s.logger.Warn(fmt.Sprintf("       %s: could not verify pinned checksums for %s (%v); leaving digests unchanged", r.Tool, targetVersion, err))
			}
			continue
		}

		updates, references, diffErr := s.diffChecksumPins(tool.ChecksumPins, checksums, combinedContent)
		if diffErr != nil {
			if r.Status == "update-available" {
				// Never bump the version without its matching, writable digests.
				s.logger.Warn(fmt.Sprintf("       %s: holding %s update — %v", r.Tool, targetVersion, diffErr))
				r.Status = "error"
				r.Error = diffErr
			} else {
				s.logger.Warn(fmt.Sprintf("       %s: %v; leaving digests unchanged", r.Tool, diffErr))
			}
			continue
		}

		if len(updates) == 0 {
			continue
		}
		r.ChecksumUpdates = updates
		r.References = append(r.References, references...)
		// Surface a digest-only refresh (version already current) so the file gets written.
		if r.Status == "up-to-date" {
			r.Status = "checksum-update"
		}
	}

	return results
}

// fetchPinnedChecksums returns the release digests (asset name -> lowercase hex) for tool at
// tag from the tool's configured digest source.
func (s *VersionUpdateService) fetchPinnedChecksums(ctx context.Context, tool *ToolInfo, tag string) (map[string]string, error) {
	if tool.ChecksumFromReleaseAPI {
		return s.checker.FetchReleaseAssetDigests(ctx, tool.RepoOwner, tool.RepoName, tag)
	}
	return s.checker.FetchReleaseChecksums(ctx, tool.RepoOwner, tool.RepoName, tag, tool.ChecksumManifestAsset)
}

// diffChecksumPins compares the desired digest for each pin (from the release digests)
// against the value currently in the env files. It returns the env-var -> new-digest map of
// entries that need writing plus a ReferenceUpdate (old digest -> new digest) for each, or an
// error identifying the first pin that cannot be resolved safely — either its digest is
// missing/invalid in the release, or a refresh is required but the env var has no existing
// assignment for updateFiles to rewrite. Both are held (rather than silently skipped) so a
// version bump never lands without its matching digests.
func (s *VersionUpdateService) diffChecksumPins(pins []ChecksumPin, releaseDigests map[string]string, combinedContent []byte) (map[string]string, []ReferenceUpdate, error) {
	updates := make(map[string]string)
	var references []ReferenceUpdate
	for _, pin := range pins {
		digest, ok := releaseDigests[pin.AssetName]
		if !ok || !isHex64(digest) {
			return nil, nil, fmt.Errorf("%w: release has no valid SHA-256 digest for asset %q", ErrReleaseChecksums, pin.AssetName)
		}
		current := extractEnvValue(combinedContent, pin.EnvVar)
		if strings.EqualFold(current, digest) {
			continue // already in lockstep
		}
		// A refresh is needed, but updateFiles can only rewrite an EXISTING non-empty
		// assignment (its regex requires a value). An absent or empty pin would be queued
		// yet silently dropped by the writer — bumping the version without its digest. Hold
		// instead, and point at the fix: the env var must exist before it can be refreshed.
		if current == "" {
			return nil, nil, fmt.Errorf("%w: env var %q has no value to update — add it to the env file", ErrReleaseChecksums, pin.EnvVar)
		}
		updates[pin.EnvVar] = digest
		// A digest repeated outside its env var (a workflow fallback, a docs table) is the
		// same pin and must move with it. Only well-formed digests are matched, so a
		// placeholder value can never rewrite unrelated text.
		if isHex64(strings.ToLower(current)) {
			references = append(references, ReferenceUpdate{Old: current, New: digest})
		}
	}
	return updates, references, nil
}

// extractEnvValue returns the value of the first `NAME=value` line for envVar in content,
// or "" when the variable is not present. Comments and surrounding whitespace are ignored.
func extractEnvValue(content []byte, envVar string) string {
	pattern := regexp.MustCompile(fmt.Sprintf(`(?m)^%s=([^#\s]+)`, regexp.QuoteMeta(envVar)))
	if matches := pattern.FindSubmatch(content); len(matches) > 1 {
		return strings.TrimSpace(string(matches[1]))
	}
	return ""
}

// normalizeVersion normalizes version strings for comparison.
func (s *VersionUpdateService) normalizeVersion(version string) string {
	// Remove 'v' prefix if present
	version = strings.TrimPrefix(version, "v")
	// Remove 'go' prefix if present (for Go version comparison)
	version = strings.TrimPrefix(version, "go")
	return version
}

// extractMajorVersion extracts the major version number from a version string.
// Returns the major version as a string and a boolean indicating success.
// Examples: "v1.2.3" -> "1", "2.0.0-rc5" -> "2", "go1.25.5" -> "1"
func (s *VersionUpdateService) extractMajorVersion(version string) (string, bool) {
	normalized := s.normalizeVersion(version)
	if normalized == "" {
		return "", false
	}

	// Find the first dot or end of string
	dotIdx := strings.Index(normalized, ".")
	if dotIdx == -1 {
		// No dot found, check if the entire string is a number
		if _, err := fmt.Sscanf(normalized, "%d", new(int)); err == nil {
			return normalized, true
		}
		return "", false
	}

	majorPart := normalized[:dotIdx]
	// Verify it's a valid number
	if _, err := fmt.Sscanf(majorPart, "%d", new(int)); err == nil {
		return majorPart, true
	}
	return "", false
}

// isMajorUpgrade checks if the latest version is a major upgrade from the current version.
// A major upgrade is when the major version number increases (e.g., v1.x.x -> v2.x.x).
func (s *VersionUpdateService) isMajorUpgrade(current, latest string) bool {
	currentMajor, currentOk := s.extractMajorVersion(current)
	latestMajor, latestOk := s.extractMajorVersion(latest)

	if !currentOk || !latestOk {
		return false
	}

	var currentNum, latestNum int
	if _, err := fmt.Sscanf(currentMajor, "%d", &currentNum); err != nil {
		return false
	}
	if _, err := fmt.Sscanf(latestMajor, "%d", &latestNum); err != nil {
		return false
	}

	return latestNum > currentNum
}

// truncateVersion truncates long version strings with middle ellipsis.
// Versions longer than maxLen become "start...end" format.
func truncateVersion(version string, maxLen int) string {
	if len(version) <= maxLen {
		return version
	}
	// Account for 3 chars for "..."
	available := maxLen - 3
	startLen := (available * 2) / 3 // Keep more from start (prefix matters)
	endLen := available - startLen
	return version[:startLen] + "..." + version[len(version)-endLen:]
}

// displayResults displays the check results in a formatted table.
func (s *VersionUpdateService) displayResults(results []CheckResult) {
	// Print header
	header := fmt.Sprintf("%-20s %-22s %-22s %s\n", "Tool", "Current", "Latest", "Status")
	_, _ = os.Stdout.WriteString(header)
	_, _ = os.Stdout.WriteString(strings.Repeat("─", 85) + "\n")

	// Track statistics
	upToDate := 0
	updates := 0
	majorSkipped := 0
	goVersionHeld := 0
	pinRecommended := 0
	checksumRefreshed := 0
	digestRefreshed := 0
	untracked := 0
	errors := 0

	// Print results
	for _, result := range results {
		var statusIcon string
		switch result.Status {
		case "up-to-date":
			statusIcon = "✓ Up to date"
			upToDate++
		case "go-version-held":
			statusIcon = "⏸ Held (needs newer Go)"
			goVersionHeld++
		case "update-available":
			statusIcon = "⬆ Update available"
			updates++
		case "checksum-update":
			statusIcon = fmt.Sprintf("🔑 Digest refresh (%d pin(s))", len(result.ChecksumUpdates))
			checksumRefreshed++
		case "digest-refresh":
			statusIcon = "🔄 Digest refresh (tag re-pushed)"
			digestRefreshed++
		case "untracked":
			statusIcon = fmt.Sprintf("⚠ Not tracked: %v", result.Error)
			untracked++
		case "major-skipped":
			// Extract major versions for display
			currentMajor, _ := s.extractMajorVersion(result.CurrentVersion)
			latestMajor, _ := s.extractMajorVersion(result.LatestVersion)
			statusIcon = fmt.Sprintf("⏭ Major upgrade skipped (v%s→v%s)", currentMajor, latestMajor)
			majorSkipped++
		case "pin-recommended":
			statusIcon = "📌 Pin recommended"
			pinRecommended++
		case "error":
			statusIcon = fmt.Sprintf("✗ Error: %v", result.Error)
			errors++
		}

		// A version bump that also refreshes checksum pins carries both changes.
		if result.Status == "update-available" && len(result.ChecksumUpdates) > 0 {
			statusIcon += fmt.Sprintf(" 🔑+%d digest(s)", len(result.ChecksumUpdates))
		}

		line := fmt.Sprintf(
			"%-20s %-22s %-22s %s\n",
			result.Tool,
			truncateVersion(result.CurrentVersion, 20),
			truncateVersion(result.LatestVersion, 20),
			statusIcon,
		)
		_, _ = os.Stdout.WriteString(line)
	}

	// Print summary
	_, _ = os.Stdout.WriteString("\n")
	_, _ = os.Stdout.WriteString("Summary:\n")
	_, _ = fmt.Fprintf(os.Stdout, "✓ %d tools up to date\n", upToDate)
	_, _ = fmt.Fprintf(os.Stdout, "⬆ %d tools with updates available\n", updates)
	if majorSkipped > 0 {
		_, _ = fmt.Fprintf(os.Stdout, "⏭ %d major upgrades skipped (use ALLOW_MAJOR_UPGRADES=true to apply)\n", majorSkipped)
	}
	if goVersionHeld > 0 {
		_, _ = fmt.Fprintf(os.Stdout, "⏸ %d tools held back (newer build requires a newer Go toolchain)\n", goVersionHeld)
	}
	if pinRecommended > 0 {
		_, _ = fmt.Fprintf(os.Stdout, "📌 %d tools recommend version pinning\n", pinRecommended)
	}
	if checksumRefreshed > 0 {
		_, _ = fmt.Fprintf(os.Stdout, "🔑 %d tools need a checksum-pin refresh\n", checksumRefreshed)
	}
	if digestRefreshed > 0 {
		_, _ = fmt.Fprintf(os.Stdout, "🔄 %d image pins need a digest refresh (tag re-pushed)\n", digestRefreshed)
	}
	if untracked > 0 {
		_, _ = fmt.Fprintf(os.Stdout, "⚠ %d image pins cannot be tracked (see the warnings above)\n", untracked)
	}
	_, _ = fmt.Fprintf(os.Stdout, "✗ %d tools failed to check\n", errors)
	_, _ = os.Stdout.WriteString("\n")

	if s.dryRun && (updates > 0 || pinRecommended > 0 || checksumRefreshed > 0 || digestRefreshed > 0) {
		s.logger.Info("[DRY RUN] No changes made. Set UPDATE_VERSIONS=true to apply updates.")
	}
}

// isApplyingStatus reports whether a result with status writes changes to the files.
func isApplyingStatus(status string) bool {
	switch status {
	case "update-available", "checksum-update", "digest-refresh":
		return true
	}
	return false
}

// hasUpdates checks if any updates are available, pinning is recommended, or a checksum
// or image digest pin needs to be refreshed.
func (s *VersionUpdateService) hasUpdates(results []CheckResult) bool {
	for _, result := range results {
		if isApplyingStatus(result.Status) || result.Status == "pin-recommended" {
			return true
		}
		if len(result.ChecksumUpdates) > 0 {
			return true
		}
	}
	return false
}

// fileChange is a pending rewrite of one scanned file.
type fileChange struct {
	path    string
	content []byte
	notes   []string // what changed, for the log
}

// updateFiles updates env files that have matching env vars with new versions, and applies
// the results' ReferenceUpdates to them. Only files with actual changes are backed up and
// written.
func (s *VersionUpdateService) updateFiles(fileContents map[string][]byte, results []CheckResult) error {
	return s.applyFileChanges(s.planFileChanges(fileContents, nil, results))
}

// planFileChanges computes the new content of every file the results change, sorted by path.
// Env-var assignments (tool versions and checksum pins) are rewritten only in envContents, the
// synced env files, as before; ReferenceUpdates (image references, repeated digests) apply to
// envContents and treeContents alike. A tree file that happens to contain "NAME=value" lines
// (a fixture's env file, say) is therefore never version-bumped by accident.
func (s *VersionUpdateService) planFileChanges(envContents, treeContents map[string][]byte, results []CheckResult) []fileChange {
	paths := make([]string, 0, len(envContents)+len(treeContents))
	for path := range envContents {
		paths = append(paths, path)
	}
	for path := range treeContents {
		if _, isEnv := envContents[path]; !isEnv {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)

	var changes []fileChange
	for _, path := range paths {
		original, isEnv := envContents[path]
		if !isEnv {
			original = treeContents[path]
		}
		content := bytes.Clone(original)
		var notes []string
		if isEnv {
			content, notes = rewriteEnvAssignments(content, results)
		}
		var referenceNotes []string
		content, referenceNotes = rewriteReferences(content, results)
		notes = append(notes, referenceNotes...)

		if !bytes.Equal(original, content) {
			changes = append(changes, fileChange{path: path, content: content, notes: notes})
		}
	}
	return changes
}

// rewriteEnvAssignments rewrites "NAME=value" lines: tool versions for "update-available"
// results (preserving each value's v/go prefix style) and checksum pins for any result that
// resolved digest changes. It returns the new content and a note per changed assignment.
func rewriteEnvAssignments(content []byte, results []CheckResult) ([]byte, []string) {
	var notes []string
	for _, result := range results {
		if result.Status != "update-available" {
			continue
		}
		for _, envVar := range result.EnvVars {
			content = rewriteEnvAssignment(content, envVar, &notes, func(currentVal string) string {
				return matchVersionPrefixStyle(currentVal, result.LatestVersion)
			})
		}
	}

	// Apply checksum-pin refreshes (e.g. OSV-Scanner release-binary digests). These are
	// plain value replacements — the digest carries no v/go prefix — and are applied for
	// any result that resolved digest changes, independent of the version status.
	for _, result := range results {
		envVars := make([]string, 0, len(result.ChecksumUpdates))
		for envVar := range result.ChecksumUpdates {
			envVars = append(envVars, envVar)
		}
		slices.Sort(envVars)
		for _, envVar := range envVars {
			digest := result.ChecksumUpdates[envVar]
			content = rewriteEnvAssignment(content, envVar, &notes, func(string) string { return digest })
		}
	}
	return content, notes
}

// rewriteEnvAssignment replaces the value of every "envVar=value" line with newValue(value) and
// appends a note for each assignment whose value changed.
func rewriteEnvAssignment(content []byte, envVar string, notes *[]string, newValue func(currentVal string) string) []byte {
	// Match the env var and capture its current value to detect format
	pattern := regexp.MustCompile(fmt.Sprintf(`(?m)^(%s=)([^#\s]+)(\s|$)`, regexp.QuoteMeta(envVar)))
	return pattern.ReplaceAllFunc(content, func(match []byte) []byte {
		submatches := pattern.FindSubmatch(match)
		if len(submatches) < 4 {
			return match
		}
		prefix := submatches[1]             // "ENV_VAR="
		currentVal := string(submatches[2]) // current value
		suffix := submatches[3]             // trailing whitespace or EOL

		replacement := newValue(currentVal)
		if replacement != currentVal {
			*notes = append(*notes, fmt.Sprintf("%s: %s -> %s", envVar, shortenDigests(currentVal), shortenDigests(replacement)))
		}
		return append(append(append([]byte{}, prefix...), replacement...), suffix...)
	})
}

// matchVersionPrefixStyle returns latest written in currentVal's style: with or without the
// "v" prefix (v1.2.3 / 1.2.3) and the "go" prefix (go1.25.5 / 1.25.5).
func matchVersionPrefixStyle(currentVal, latest string) string {
	hasVPrefix := strings.HasPrefix(currentVal, "v")
	hasGoPrefix := strings.HasPrefix(currentVal, "go")
	newVersion := latest

	// Handle 'v' prefix
	if hasVPrefix && !strings.HasPrefix(newVersion, "v") {
		newVersion = "v" + newVersion
	} else if !hasVPrefix && strings.HasPrefix(newVersion, "v") {
		newVersion = strings.TrimPrefix(newVersion, "v")
	}

	// Handle 'go' prefix (for Go version)
	if hasGoPrefix && !strings.HasPrefix(newVersion, "go") {
		newVersion = "go" + newVersion
	} else if !hasGoPrefix && strings.HasPrefix(newVersion, "go") {
		newVersion = strings.TrimPrefix(newVersion, "go")
	}
	return newVersion
}

// rewriteReferences applies the ReferenceUpdates of every result that writes changes and
// returns the new content and a note per reference that matched.
func rewriteReferences(content []byte, results []CheckResult) ([]byte, []string) {
	var notes []string
	for _, result := range results {
		if !isApplyingStatus(result.Status) {
			continue
		}
		for _, ref := range result.References {
			var count int
			content, count = replacePinnedReference(content, ref.Old, ref.New)
			if count > 0 {
				notes = append(notes, fmt.Sprintf("%s: %s -> %s (%d occurrence(s))",
					result.Tool, shortenDigests(ref.Old), shortenDigests(ref.New), count))
			}
		}
	}
	return content, notes
}

// applyFileChanges backs up and writes each changed file, logging what changed in it.
func (s *VersionUpdateService) applyFileChanges(changes []fileChange) error {
	s.logger.Info("📝 Updating pinned files...")

	for _, change := range changes {
		if err := s.updater.BackupFile(change.path); err != nil {
			return fmt.Errorf("failed to create backup for %s: %w", change.path, err)
		}
		s.logger.Info("✓ Backup created: " + change.path + ".backup")

		if err := s.updater.WriteFile(change.path, change.content, 0o600); err != nil {
			return fmt.Errorf("failed to write file %s: %w", change.path, err)
		}
		s.logger.Info("✓ Updated: " + change.path)
		for _, note := range change.notes {
			s.logger.Info("    " + note)
		}
	}

	s.logger.Info(fmt.Sprintf("✓ %d file(s) updated successfully", len(changes)))
	return nil
}

// previewFileChanges lists, in dry-run mode, every file an update run would change and how.
func (s *VersionUpdateService) previewFileChanges(changes []fileChange) {
	s.logger.Info(fmt.Sprintf("[DRY RUN] An update run would change %d file(s):", len(changes)))
	for _, change := range changes {
		s.logger.Info("  " + change.path)
		for _, note := range change.notes {
			s.logger.Info("    " + note)
		}
	}
}

// Global singleton for dependency injection
//
//nolint:gochecknoglobals // Required for singleton pattern
var (
	versionUpdateService *VersionUpdateService
	versionServiceOnce   sync.Once
	versionServiceMutex  sync.RWMutex
)

// getVersionUpdateService returns the global version update service instance.
func getVersionUpdateService(dryRun, allowMajorUpgrades bool) *VersionUpdateService {
	versionServiceMutex.RLock()
	if versionUpdateService != nil {
		versionServiceMutex.RUnlock()
		return versionUpdateService
	}
	versionServiceMutex.RUnlock()

	versionServiceOnce.Do(func() {
		// Check if gh CLI is available
		useGHCLI := false
		if _, err := sh.Output("gh", "version"); err == nil {
			useGHCLI = true
		}

		checker := NewVersionChecker(useGHCLI)
		updater := NewFileUpdater()
		logger := NewConsoleLogger()
		delay := 2 * time.Second

		service := NewVersionUpdateService(checker, updater, logger, dryRun, allowMajorUpgrades, delay)
		service.SetImageRegistry(NewDockerHubRegistry())

		versionServiceMutex.Lock()
		versionUpdateService = service
		versionServiceMutex.Unlock()
	})

	return versionUpdateService
}

// setVersionUpdateService sets the version update service (for testing).
func setVersionUpdateService(service *VersionUpdateService) {
	versionServiceMutex.Lock()
	defer versionServiceMutex.Unlock()
	versionUpdateService = service
}

// resetVersionUpdateService resets the singleton (for testing).
func resetVersionUpdateService() {
	versionServiceMutex.Lock()
	defer versionServiceMutex.Unlock()
	versionUpdateService = nil
	versionServiceOnce = sync.Once{}
}

// discoverEnvFiles scans a directory for eligible .env files.
// It returns sorted file paths, excluding files prefixed with 90- or 99-
// (project overrides and local development) and non-.env files.
func discoverEnvFiles(dirPath string) ([]string, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read env directory %s: %w", dirPath, err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()

		// Only process .env files
		if !strings.HasSuffix(name, ".env") {
			continue
		}

		// Exclude project overrides (90-*) and local development (99-*)
		if isOverrideEnvFile(name) {
			continue
		}

		files = append(files, filepath.Join(dirPath, name))
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("%w in %s", ErrNoEnvFiles, dirPath)
	}

	slices.Sort(files)
	return files, nil
}

// VersionUpdateOptions configures a version update run (see RunVersionUpdateWithOptions).
type VersionUpdateOptions struct {
	// DryRun reports what would change without writing anything.
	DryRun bool
	// AllowMajorUpgrades applies major version upgrades (tools and image tags).
	AllowMajorUpgrades bool
	// RefreshImageDigests writes a new digest for an image pin whose tag was re-pushed.
	RefreshImageDigests bool
	// RepoRoot is the repository whose .github/env files and .github tree are updated;
	// "" means the current directory.
	RepoRoot string
}

// Environment variables read by VersionUpdateOptionsFromEnv.
const (
	envUpdateVersions      = "UPDATE_VERSIONS"       // "true" applies updates (default: dry run)
	envAllowMajorUpgrades  = "ALLOW_MAJOR_UPGRADES"  // "true" applies major upgrades (default: skip)
	envRefreshImageDigests = "REFRESH_IMAGE_DIGESTS" // "false" keeps digests of re-pushed tags (default: refresh)
	envUpdateVersionsRepo  = "UPDATE_VERSIONS_REPO"  // repository root to update (default: current directory)
)

// VersionUpdateOptionsFromEnv builds the options for `magex updateToolVersions` from the
// environment (UPDATE_VERSIONS, ALLOW_MAJOR_UPGRADES, REFRESH_IMAGE_DIGESTS,
// UPDATE_VERSIONS_REPO). Boolean values follow strconv.ParseBool; an unset or unparsable value
// keeps the default, so the run stays a dry run unless updates are explicitly requested.
func VersionUpdateOptionsFromEnv(getenv func(string) string) VersionUpdateOptions {
	return VersionUpdateOptions{
		DryRun:              !envBool(getenv, envUpdateVersions, false),
		AllowMajorUpgrades:  envBool(getenv, envAllowMajorUpgrades, false),
		RefreshImageDigests: envBool(getenv, envRefreshImageDigests, true),
		RepoRoot:            strings.TrimSpace(getenv(envUpdateVersionsRepo)),
	}
}

// envBool parses the boolean env var name, returning def when it is unset or unparsable.
func envBool(getenv func(string) string, name string, def bool) bool {
	value, err := strconv.ParseBool(strings.TrimSpace(getenv(name)))
	if err != nil {
		return def
	}
	return value
}

// RunVersionUpdate runs the version update process for the current directory's repository.
func RunVersionUpdate(dryRun, allowMajorUpgrades bool) error {
	return RunVersionUpdateWithOptions(VersionUpdateOptions{
		DryRun:              dryRun,
		AllowMajorUpgrades:  allowMajorUpgrades,
		RefreshImageDigests: true,
	})
}

// RunVersionUpdateWithOptions runs the version update process for opts.RepoRoot: it discovers
// the synced env files in <root>/.github/env and the rest of the <root>/.github tree, then
// checks and (unless opts.DryRun) updates every pin found in them.
func RunVersionUpdateWithOptions(opts VersionUpdateOptions) error {
	ctx := context.Background()

	root := opts.RepoRoot
	if root == "" {
		root = "."
	}
	githubDir := filepath.Join(root, ".github")

	// Discover env files in .github/env/
	envFiles, err := discoverEnvFiles(filepath.Join(githubDir, "env"))
	if err != nil {
		return fmt.Errorf("failed to discover env files: %w", err)
	}

	// Discover the rest of the .github tree, where pinned values may be repeated.
	treeFiles, err := discoverTreeFiles(githubDir, envFiles)
	if err != nil {
		return fmt.Errorf("failed to discover .github files: %w", err)
	}

	service := getVersionUpdateService(opts.DryRun, opts.AllowMajorUpgrades)
	service.SetRefreshImageDigests(opts.RefreshImageDigests)
	return service.RunWithTreeFiles(ctx, envFiles, treeFiles)
}
