package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errRegistryDown = errors.New("registry down")

// mockImageRegistry is an in-memory ImageRegistry keyed by repository ("library/postgres").
type mockImageRegistry struct {
	tags        map[string][]string // repository -> tags
	digests     map[string]string   // "repository:tag" -> digest hex
	listErrs    map[string]error    // repository -> ListTags error
	digestErrs  map[string]error    // "repository:tag" -> ResolveDigest error
	listCalls   []string
	digestCalls []string
}

func newMockImageRegistry() *mockImageRegistry {
	return &mockImageRegistry{
		tags:       make(map[string][]string),
		digests:    make(map[string]string),
		listErrs:   make(map[string]error),
		digestErrs: make(map[string]error),
	}
}

// ListTags returns the mocked tags for repository.
func (m *mockImageRegistry) ListTags(_ context.Context, repository string) ([]string, error) {
	m.listCalls = append(m.listCalls, repository)
	if err, ok := m.listErrs[repository]; ok {
		return nil, err
	}
	return m.tags[repository], nil
}

// ResolveDigest returns the mocked digest for repository:tag.
func (m *mockImageRegistry) ResolveDigest(_ context.Context, repository, tag string) (string, error) {
	key := repository + ":" + tag
	m.digestCalls = append(m.digestCalls, key)
	if err, ok := m.digestErrs[key]; ok {
		return "", err
	}
	if digest, ok := m.digests[key]; ok {
		return digest, nil
	}
	return "", errNotFound
}

// Digests for image fixtures (64 lowercase hex). All but the real postgres:18.7 index digest
// are fabricated.
const (
	pgDigest187     = "64c8b0d31e4ab6ea665e8426ea406a94bf52de3c05b3a4a8bf713704eefa9328" // real postgres:18.7 index
	pgDigest187New  = "1111111111111111111111111111111111111111111111111111111111111111" // 18.7 re-pushed
	pgDigest188     = "2222222222222222222222222222222222222222222222222222222222222222"
	pgDigest191     = "3333333333333333333333333333333333333333333333333333333333333333"
	redisDigest747  = "4444444444444444444444444444444444444444444444444444444444444444"
	redisDigest7412 = "5555555555555555555555555555555555555555555555555555555555555555"
	busyboxDigest37 = "6666666666666666666666666666666666666666666666666666666666666666"
	busyboxDigest38 = "7777777777777777777777777777777777777777777777777777777777777777"
)

// newImageFixtureRegistry returns a registry with postgres, redis, and busybox tag sets that
// exercise every track rule: floating tags, other variants, pre-releases, and a newer major.
func newImageFixtureRegistry() *mockImageRegistry {
	registry := newMockImageRegistry()
	registry.tags["library/postgres"] = []string{"17.6", "18", "18.6", "18.7", "18.8", "18.8-alpine", "18.8-trixie", "19", "19.1", "19beta1", "latest"}
	registry.digests["library/postgres:18.7"] = pgDigest187
	registry.digests["library/postgres:18.8"] = pgDigest188
	registry.digests["library/postgres:19.1"] = pgDigest191
	registry.tags["library/redis"] = []string{"7-alpine", "7.4-alpine", "7.4.7-alpine", "7.4.12-alpine", "7.4.12-alpine3.22", "7.4.12", "8.0-rc1-alpine", "8.4.0-alpine"}
	registry.digests["library/redis:7.4.7-alpine"] = redisDigest747
	registry.digests["library/redis:7.4.12-alpine"] = redisDigest7412
	registry.tags["library/busybox"] = []string{"1.36.1", "1.37.0", "1.38.0", "1.38", "latest", "uclibc"}
	registry.digests["library/busybox:1.37.0"] = busyboxDigest37
	registry.digests["library/busybox:1.38.0"] = busyboxDigest38
	return registry
}

func TestParseImageReference(t *testing.T) {
	digest := hexDigest("a")
	tests := []struct {
		name    string
		value   string
		want    imageReference
		wantErr string
	}{
		{"official image", "postgres:18.7@sha256:" + digest, imageReference{Name: "postgres", Tag: "18.7", Digest: digest}, ""},
		{"variant tag", "redis:7.4.12-alpine@sha256:" + digest, imageReference{Name: "redis", Tag: "7.4.12-alpine", Digest: digest}, ""},
		{"registry-qualified name", "docker.io/library/postgres:18.7@sha256:" + digest, imageReference{Name: "docker.io/library/postgres", Tag: "18.7", Digest: digest}, ""},
		{"not digest-pinned", "postgres:18.7", imageReference{}, "not pinned by digest"},
		{"digest only", "busybox@sha256:" + digest, imageReference{}, "pinned by digest only"},
		{"digest only with namespace", "docker.io/library/busybox@sha256:" + digest, imageReference{}, "pinned by digest only"},
		{"short digest", "postgres:18.7@sha256:abc", imageReference{}, "not a valid"},
		{"uppercase digest", "postgres:18.7@sha256:" + strings.ToUpper(digest), imageReference{}, "not a valid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseImageReference(tt.value)
			if tt.wantErr != "" {
				require.ErrorIs(t, err, ErrImageReference)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.value, got.String(), "String must round-trip the reference as written")
		})
	}
}

func TestDockerHubRepository(t *testing.T) {
	tests := []struct {
		name    string
		image   string
		want    string
		wantErr bool
	}{
		{"official image", "postgres", "library/postgres", false},
		{"namespaced image", "bitnami/redis", "bitnami/redis", false},
		{"docker.io official", "docker.io/library/postgres", "library/postgres", false},
		{"index.docker.io namespaced", "index.docker.io/bitnami/redis", "bitnami/redis", false},
		{"docker.io shorthand", "docker.io/postgres", "library/postgres", false},
		{"other registry", "ghcr.io/org/image", "", true},
		{"registry with port", "localhost:5000/image", "", true},
		{"localhost", "localhost/image", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dockerHubRepository(tt.image)
			if tt.wantErr {
				require.ErrorIs(t, err, ErrUnsupportedRegistry)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseImageTag(t *testing.T) {
	tests := []struct {
		name       string
		tag        string
		wantOK     bool
		wantParts  []int
		wantSuffix string
	}{
		{"major.minor", "18.7", true, []int{18, 7}, ""},
		{"three parts with variant", "7.4.12-alpine", true, []int{7, 4, 12}, "-alpine"},
		{"variant with version", "7.4.12-alpine3.22", true, []int{7, 4, 12}, "-alpine3.22"},
		{"floating major", "18", true, []int{18}, ""},
		{"release candidate suffix", "8.0-rc1-alpine", true, []int{8, 0}, "-rc1-alpine"},
		{"beta without separator", "19beta1", false, nil, ""},
		{"latest", "latest", false, nil, ""},
		{"named variant", "alpine", false, nil, ""},
		{"numeric overflow", "99999999999999999999.1", false, nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseImageTag(tt.tag)
			assert.Equal(t, tt.wantOK, ok)
			if tt.wantOK {
				assert.Equal(t, tt.wantParts, got.parts)
				assert.Equal(t, tt.wantSuffix, got.suffix)
			}
		})
	}
}

func TestSelectImageTag(t *testing.T) {
	registry := newImageFixtureRegistry()
	postgresTags := registry.tags["library/postgres"]
	redisTags := registry.tags["library/redis"]
	busyboxTags := registry.tags["library/busybox"]

	tests := []struct {
		name           string
		current        string
		tags           []string
		allowMajor     bool
		wantNewest     string
		wantNewerMajor string
	}{
		{"postgres patch within major, newer major reported", "18.7", postgresTags, false, "18.8", "19.1"},
		{"postgres crosses majors when allowed", "18.7", postgresTags, true, "19.1", ""},
		{"postgres already newest in major", "18.8", []string{"18.7", "18.8", "18"}, false, "18.8", ""},
		{"redis stays on the alpine variant", "7.4.7-alpine", redisTags, false, "7.4.12-alpine", "8.4.0-alpine"},
		{"redis allows major on the same variant", "7.4.7-alpine", redisTags, true, "8.4.0-alpine", ""},
		{"busybox three-part releases only", "1.37.0", busyboxTags, false, "1.38.0", ""},
		{"numeric not lexical ordering", "7.4.9-alpine", []string{"7.4.10-alpine", "7.4.9-alpine", "7.4.11-alpine"}, false, "7.4.11-alpine", ""},
		{"non-version tag is kept", "latest", postgresTags, false, "latest", ""},
		{"no tags", "18.7", nil, false, "18.7", ""},
		{"older tags never win", "18.7", []string{"18.6", "17.9"}, false, "18.7", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newest, newerMajor := selectImageTag(tt.current, tt.tags, tt.allowMajor)
			assert.Equal(t, tt.wantNewest, newest)
			assert.Equal(t, tt.wantNewerMajor, newerMajor)
		})
	}
}

func TestGetImagePinDefinitions(t *testing.T) {
	pins := GetImagePinDefinitions()
	byKey := make(map[string]ImagePin, len(pins))
	for _, pin := range pins {
		byKey[pin.Key] = pin
	}

	require.Len(t, byKey, 3)
	assert.Equal(t, []string{"MAGE_X_POSTGRES_IMAGE"}, byKey["postgres-image"].EnvVars)
	assert.Equal(t, "postgres", byKey["postgres-image"].Image)
	assert.Equal(t, []string{"REDIS_IMAGE"}, byKey["redis-image"].EnvVars)
	assert.Equal(t, "redis", byKey["redis-image"].Image)
	assert.Empty(t, byKey["busybox-image"].EnvVars, "the placeholder is a workflow literal")
	assert.Equal(t, "busybox", byKey["busybox-image"].Image)
	assert.True(t, byKey["busybox-image"].ReplaceUntagged, "untagged placeholder copies must move with the tagged pin")
}

func TestVersionUpdateServiceFindImagePins(t *testing.T) {
	newService := func(logger *MockLogger) *VersionUpdateService {
		return NewVersionUpdateService(NewMockVersionChecker(), NewMockFileUpdater(), logger, true, false, 0)
	}
	postgresRef := "postgres:18.7@sha256:" + pgDigest187
	busyboxRef := "busybox:1.37.0@sha256:" + busyboxDigest37

	t.Run("absent pins are not reported", func(t *testing.T) {
		found := newService(NewMockLogger()).findImagePins([]byte("REDIS_VERSION=7-alpine\n"), nil)
		assert.Empty(t, found)
	})

	t.Run("env pins are read from their env var", func(t *testing.T) {
		env := []byte("MAGE_X_POSTGRES_IMAGE=" + postgresRef + "\nREDIS_IMAGE='redis:7.4.7-alpine@sha256:" + redisDigest747 + "'\n")
		found := newService(NewMockLogger()).findImagePins(env, nil)
		require.Len(t, found, 2)
		assert.Equal(t, "MAGE_X_POSTGRES_IMAGE", found[0].source)
		assert.Equal(t, imageReference{Name: "postgres", Tag: "18.7", Digest: pgDigest187}, found[0].ref)
		assert.Equal(t, "7.4.7-alpine", found[1].ref.Tag, "surrounding quotes are ignored")
		require.NoError(t, found[0].problem)
	})

	t.Run("env pin without a digest is untrackable", func(t *testing.T) {
		found := newService(NewMockLogger()).findImagePins([]byte("MAGE_X_POSTGRES_IMAGE=postgres:18.7\n"), nil)
		require.Len(t, found, 1)
		require.ErrorIs(t, found[0].problem, ErrImageReference)
	})

	t.Run("literal pin is found in workflow files", func(t *testing.T) {
		files := []scannedFile{
			{path: ".github/env/00-core.env", content: []byte("X=1\n")},
			{path: ".github/workflows/a.yml", content: []byte("image: ${{ x || '" + busyboxRef + "' }}\n")},
		}
		found := newService(NewMockLogger()).findImagePins(nil, files)
		require.Len(t, found, 1)
		assert.Equal(t, "busybox-image", found[0].pin.Key)
		assert.Equal(t, ".github/workflows/a.yml", found[0].source)
		assert.Equal(t, busyboxRef, found[0].ref.String())
	})

	t.Run("digest-only literal is untrackable", func(t *testing.T) {
		files := []scannedFile{{path: "w.yml", content: []byte("'busybox@sha256:" + busyboxDigest37 + "'")}}
		found := newService(NewMockLogger()).findImagePins(nil, files)
		require.Len(t, found, 1)
		require.ErrorIs(t, found[0].problem, ErrImageReference)
		assert.Contains(t, found[0].problem.Error(), "pinned by digest only")
	})

	t.Run("names that merely contain the image are ignored", func(t *testing.T) {
		files := []scannedFile{{path: "w.yml", content: []byte("image: mybusybox:1.37.0@sha256:" + busyboxDigest37)}}
		assert.Empty(t, newService(NewMockLogger()).findImagePins(nil, files))
	})

	t.Run("diverging copies are reported, the first is tracked", func(t *testing.T) {
		logger := NewMockLogger()
		other := "busybox:1.36.1@sha256:" + hexDigest("9")
		stale := "busybox@sha256:" + hexDigest("8")
		files := []scannedFile{
			{path: "a.yml", content: []byte(busyboxRef + "\n'busybox@sha256:" + busyboxDigest37 + "'")},
			{path: "b.yml", content: []byte(other + "\n" + stale)},
		}
		found := newService(logger).findImagePins(nil, files)
		require.Len(t, found, 1)
		assert.Equal(t, busyboxRef, found[0].ref.String())
		require.Len(t, logger.warnMessages, 2, "the divergent tagged and untagged copies are both reported")
		assert.Contains(t, logger.warnMessages[0], "busybox:1.36.1@sha256:999999999999…")
		assert.Contains(t, logger.warnMessages[1], "busybox@sha256:888888888888…")
	})
}

func TestVersionUpdateServiceCheckImagePin(t *testing.T) {
	postgres := ImagePin{Key: "postgres-image", Image: "postgres", EnvVars: []string{"MAGE_X_POSTGRES_IMAGE"}}
	busybox := ImagePin{Key: "busybox-image", Image: "busybox", ReplaceUntagged: true}
	found := func(pin ImagePin, ref string) foundImagePin {
		parsed, err := parseImageReference(ref)
		return foundImagePin{pin: pin, source: "test", ref: parsed, current: ref, problem: err}
	}

	tests := []struct {
		name          string
		found         foundImagePin
		allowMajor    bool
		noRefresh     bool
		setup         func(*mockImageRegistry)
		wantStatus    string
		wantLatest    string
		wantRefs      []ReferenceUpdate
		wantErrIs     error
		wantListCalls int
	}{
		{
			name:       "newer patch on the track",
			found:      found(postgres, "postgres:18.7@sha256:"+pgDigest187),
			wantStatus: "update-available",
			wantLatest: "18.8",
			wantRefs: []ReferenceUpdate{{
				Old: "postgres:18.7@sha256:" + pgDigest187,
				New: "postgres:18.8@sha256:" + pgDigest188,
			}},
			wantListCalls: 1,
		},
		{
			name:       "major upgrade allowed",
			found:      found(postgres, "postgres:18.7@sha256:"+pgDigest187),
			allowMajor: true,
			wantStatus: "update-available",
			wantLatest: "19.1",
			wantRefs: []ReferenceUpdate{{
				Old: "postgres:18.7@sha256:" + pgDigest187,
				New: "postgres:19.1@sha256:" + pgDigest191,
			}},
			wantListCalls: 1,
		},
		{
			name:          "newest in major, only a newer major exists",
			found:         found(postgres, "postgres:18.8@sha256:"+pgDigest188),
			wantStatus:    "major-skipped",
			wantLatest:    "19.1",
			wantListCalls: 1,
		},
		{
			name:  "re-pushed tag gets the new digest",
			found: found(postgres, "postgres:18.7@sha256:"+pgDigest187),
			setup: func(r *mockImageRegistry) {
				r.tags["library/postgres"] = []string{"18.7"}
				r.digests["library/postgres:18.7"] = pgDigest187New
			},
			wantStatus: "digest-refresh",
			wantLatest: "18.7",
			wantRefs: []ReferenceUpdate{{
				Old: "postgres:18.7@sha256:" + pgDigest187,
				New: "postgres:18.7@sha256:" + pgDigest187New,
			}},
			wantListCalls: 1,
		},
		{
			name:      "re-pushed tag is kept when refresh is off",
			found:     found(postgres, "postgres:18.7@sha256:"+pgDigest187),
			noRefresh: true,
			setup: func(r *mockImageRegistry) {
				r.tags["library/postgres"] = []string{"18.7"}
				r.digests["library/postgres:18.7"] = pgDigest187New
			},
			wantStatus:    "up-to-date",
			wantLatest:    "18.7",
			wantListCalls: 1,
		},
		{
			name:  "up to date",
			found: found(postgres, "postgres:18.7@sha256:"+pgDigest187),
			setup: func(r *mockImageRegistry) {
				r.tags["library/postgres"] = []string{"18.6", "18.7"}
			},
			wantStatus:    "up-to-date",
			wantLatest:    "18.7",
			wantListCalls: 1,
		},
		{
			name:       "untagged copies move with the busybox pin",
			found:      found(busybox, "busybox:1.37.0@sha256:"+busyboxDigest37),
			wantStatus: "update-available",
			wantLatest: "1.38.0",
			wantRefs: []ReferenceUpdate{
				{Old: "busybox:1.37.0@sha256:" + busyboxDigest37, New: "busybox:1.38.0@sha256:" + busyboxDigest38},
				{Old: "busybox@sha256:" + busyboxDigest37, New: "busybox:1.38.0@sha256:" + busyboxDigest38},
			},
			wantListCalls: 1,
		},
		{
			name:  "non-version tag checks only its digest",
			found: found(busybox, "busybox:latest@sha256:"+busyboxDigest37),
			setup: func(r *mockImageRegistry) {
				r.digests["library/busybox:latest"] = busyboxDigest38
			},
			wantStatus: "digest-refresh",
			wantLatest: "latest",
			wantRefs: []ReferenceUpdate{
				{Old: "busybox:latest@sha256:" + busyboxDigest37, New: "busybox:latest@sha256:" + busyboxDigest38},
				{Old: "busybox@sha256:" + busyboxDigest37, New: "busybox:latest@sha256:" + busyboxDigest38},
			},
		},
		{
			name:       "unpinned reference is untracked",
			found:      found(postgres, "postgres:18.7"),
			wantStatus: "untracked",
			wantErrIs:  ErrImageReference,
		},
		{
			name:       "other registry is untracked",
			found:      found(postgres, "ghcr.io/org/postgres:18.7@sha256:"+pgDigest187),
			wantStatus: "untracked",
			wantErrIs:  ErrUnsupportedRegistry,
		},
		{
			name:  "tag listing failure is an error",
			found: found(postgres, "postgres:18.7@sha256:"+pgDigest187),
			setup: func(r *mockImageRegistry) {
				r.listErrs["library/postgres"] = errRegistryDown
			},
			wantStatus:    "error",
			wantErrIs:     errRegistryDown,
			wantListCalls: 1,
		},
		{
			name:  "digest failure is an error",
			found: found(postgres, "postgres:18.7@sha256:"+pgDigest187),
			setup: func(r *mockImageRegistry) {
				r.digestErrs["library/postgres:18.8"] = errRegistryDown
			},
			wantStatus:    "error",
			wantErrIs:     errRegistryDown,
			wantListCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := newImageFixtureRegistry()
			if tt.setup != nil {
				tt.setup(registry)
			}
			service := NewVersionUpdateService(NewMockVersionChecker(), NewMockFileUpdater(), NewMockLogger(), true, tt.allowMajor, 0)
			service.SetImageRegistry(registry)
			service.SetRefreshImageDigests(!tt.noRefresh)

			result := service.checkImagePin(t.Context(), tt.found)

			assert.Equal(t, tt.wantStatus, result.Status)
			assert.Equal(t, tt.found.pin.Key, result.Tool)
			assert.Empty(t, result.EnvVars, "image results must never be rewritten as plain versions")
			if tt.wantErrIs != nil {
				require.ErrorIs(t, result.Error, tt.wantErrIs)
			} else {
				require.NoError(t, result.Error)
				assert.Equal(t, tt.wantLatest, result.LatestVersion)
			}
			assert.Equal(t, tt.wantRefs, result.References)
			assert.Len(t, registry.listCalls, tt.wantListCalls)
		})
	}
}

func TestVersionUpdateServiceCheckImagePinsWithoutRegistry(t *testing.T) {
	logger := NewMockLogger()
	service := NewVersionUpdateService(NewMockVersionChecker(), NewMockFileUpdater(), logger, true, false, 0)

	pins := []foundImagePin{{pin: GetImagePinDefinitions()[0], ref: imageReference{Name: "postgres", Tag: "18.7", Digest: pgDigest187}}}
	assert.Empty(t, service.checkImagePins(t.Context(), pins))
	require.Len(t, logger.warnMessages, 1)
	assert.Contains(t, logger.warnMessages[0], "No image registry configured")
}

// imageRunFixture is a repository with image pins in env files, actions, workflows,
// ci-tester fixtures, and docs, mirroring how go-fortress repeats them.
type imageRunFixture struct {
	envFiles  []string
	treeFiles []string
}

const (
	fixturePostgresEnv = ".github/env/20-postgres.env"
	fixtureRedisEnv    = ".github/env/20-redis.env"
	fixtureMageXEnv    = ".github/env/10-mage-x.env"
	fixtureAction      = ".github/actions/configure-postgres/action.yml"
	fixtureWorkflow    = ".github/workflows/fortress-test-matrix.yml"
	fixtureCITester    = ".github/ci-tester/fixtures/pg-service/.github/workflows/ci.yml"
	fixtureCITesterEnv = ".github/ci-tester/fixtures/pg-service/.github/env/10-mage-x.env"
	fixtureDocs        = ".github/docs/database-checks.md"
	fixtureImage       = ".github/images/logo.png"
)

func setupImageRunFixture(updater *MockFileUpdater) imageRunFixture {
	pg := "postgres:18.7@sha256:" + pgDigest187
	bb := "busybox:1.37.0@sha256:" + busyboxDigest37
	bbUntagged := "busybox@sha256:" + busyboxDigest37

	updater.SetContent(fixturePostgresEnv, []byte("# PostgreSQL\nMAGE_X_POSTGRES_IMAGE="+pg+"\n"))
	updater.SetContent(fixtureRedisEnv, []byte("REDIS_IMAGE=redis:7.4.7-alpine@sha256:"+redisDigest747+"\n"))
	updater.SetContent(fixtureMageXEnv, []byte("MAGE_X_VERSION=v1.31.0\n"))
	updater.SetContent(fixtureAction, []byte(`DEFAULT_POSTGRES_IMAGE="`+pg+`"`+"\n"))
	updater.SetContent(fixtureWorkflow, []byte(
		"redis: image: ${{ x && 'redis' || '"+bb+"' }}\n"+
			"postgres: image: ${{ y && 'pg' || '"+bbUntagged+"' }}\n",
	))
	updater.SetContent(fixtureCITester, []byte(
		"image: "+pg+"\n"+
			"MAGE_X_POSTGRES_IMAGE: docker.io/library/"+pg+"\n"+
			"other: bitnami/"+pg+"\n"+
			"image: "+bb+"\n",
	))
	// A fixture env file: its assignments belong to the fixture and must never be bumped.
	updater.SetContent(fixtureCITesterEnv, []byte("MAGE_X_VERSION=v1.0.0\n"))
	updater.SetContent(fixtureDocs, []byte("| `MAGE_X_POSTGRES_IMAGE` | `"+pg+"` |\n"))
	updater.SetContent(fixtureImage, []byte("\x89PNG\x00binary "+pg))

	return imageRunFixture{
		envFiles:  []string{fixtureMageXEnv, fixturePostgresEnv, fixtureRedisEnv},
		treeFiles: []string{fixtureAction, fixtureCITesterEnv, fixtureCITester, fixtureDocs, fixtureImage, fixtureWorkflow},
	}
}

func TestVersionUpdateServiceRunUpdatesImagePinsEverywhere(t *testing.T) {
	checker := NewMockVersionChecker()
	checker.SetVersion("https://github.com/mrz1836/mage-x", "v1.32.0")
	updater := NewMockFileUpdater()
	logger := NewMockLogger()
	service := NewVersionUpdateService(checker, updater, logger, false, false, 0)
	service.SetImageRegistry(newImageFixtureRegistry())
	fixture := setupImageRunFixture(updater)

	require.NoError(t, service.RunWithTreeFiles(t.Context(), fixture.envFiles, fixture.treeFiles))

	pgNew := "postgres:18.8@sha256:" + pgDigest188
	bbNew := "busybox:1.38.0@sha256:" + busyboxDigest38

	assert.Equal(t, "# PostgreSQL\nMAGE_X_POSTGRES_IMAGE="+pgNew+"\n", string(updater.GetWrittenData(fixturePostgresEnv)))
	assert.Equal(t, "REDIS_IMAGE=redis:7.4.12-alpine@sha256:"+redisDigest7412+"\n", string(updater.GetWrittenData(fixtureRedisEnv)))
	assert.Equal(t, "MAGE_X_VERSION=v1.32.0\n", string(updater.GetWrittenData(fixtureMageXEnv)))
	assert.Equal(t, `DEFAULT_POSTGRES_IMAGE="`+pgNew+`"`+"\n", string(updater.GetWrittenData(fixtureAction)))
	assert.Equal(t,
		"redis: image: ${{ x && 'redis' || '"+bbNew+"' }}\n"+
			"postgres: image: ${{ y && 'pg' || '"+bbNew+"' }}\n",
		string(updater.GetWrittenData(fixtureWorkflow)), "tagged and untagged placeholder copies both move")
	assert.Equal(t,
		"image: "+pgNew+"\n"+
			"MAGE_X_POSTGRES_IMAGE: docker.io/library/"+pgNew+"\n"+
			"other: bitnami/postgres:18.7@sha256:"+pgDigest187+"\n"+
			"image: "+bbNew+"\n",
		string(updater.GetWrittenData(fixtureCITester)))
	assert.Equal(t, "| `MAGE_X_POSTGRES_IMAGE` | `"+pgNew+"` |\n", string(updater.GetWrittenData(fixtureDocs)))

	assert.Empty(t, updater.GetWrittenData(fixtureCITesterEnv), "env assignments outside .github/env are never rewritten")
	assert.Empty(t, updater.GetWrittenData(fixtureImage), "binary files are never rewritten")
	assert.True(t, updater.WasBackedUp(fixtureAction))
	assert.True(t, updater.WasBackedUp(fixtureWorkflow))

	info := strings.Join(logger.GetInfoMessages(), "\n")
	assert.Contains(t, info, "✓ Updated: "+fixtureAction)
	assert.Contains(t, info, "✓ Updated: "+fixtureCITester)
	assert.Contains(t, info, "postgres-image: postgres:18.7@sha256:64c8b0d31e4a… -> postgres:18.8@sha256:222222222222… (2 occurrence(s))")
	assert.Contains(t, info, "MAGE_X_VERSION: v1.31.0 -> v1.32.0")
	assert.Contains(t, info, "✓ 7 file(s) updated successfully")
}

func TestVersionUpdateServiceRunImagePinsDryRun(t *testing.T) {
	updater := NewMockFileUpdater()
	logger := NewMockLogger()
	service := NewVersionUpdateService(NewMockVersionChecker(), updater, logger, true, false, 0)
	service.SetImageRegistry(newImageFixtureRegistry())
	fixture := setupImageRunFixture(updater)

	require.NoError(t, service.RunWithTreeFiles(t.Context(), fixture.envFiles, fixture.treeFiles))

	assert.Empty(t, updater.GetAllWrittenPaths(), "dry run must not write")
	assert.Empty(t, updater.backedUpPaths, "dry run must not back up")
	info := strings.Join(logger.GetInfoMessages(), "\n")
	assert.Contains(t, info, "[DRY RUN] An update run would change 6 file(s):")
	for _, path := range []string{fixturePostgresEnv, fixtureRedisEnv, fixtureAction, fixtureWorkflow, fixtureCITester, fixtureDocs} {
		assert.Contains(t, info, "  "+path)
	}
	assert.NotContains(t, info, "  "+fixtureCITesterEnv)
}

func TestVersionUpdateServiceRunImagePinErrorsWriteNothing(t *testing.T) {
	registry := newImageFixtureRegistry()
	registry.listErrs["library/postgres"] = errRegistryDown
	registry.digestErrs["library/redis:7.4.12-alpine"] = errRegistryDown
	registry.digestErrs["library/busybox:1.38.0"] = errRegistryDown

	updater := NewMockFileUpdater()
	logger := NewMockLogger()
	service := NewVersionUpdateService(NewMockVersionChecker(), updater, logger, false, false, 0)
	service.SetImageRegistry(registry)
	fixture := setupImageRunFixture(updater)
	// Only the image pins: no tool is pinned, so nothing else can change.
	updater.SetContent(fixtureMageXEnv, []byte("# no tools\n"))

	require.NoError(t, service.RunWithTreeFiles(t.Context(), fixture.envFiles, fixture.treeFiles))

	assert.Empty(t, updater.GetAllWrittenPaths(), "a failed lookup must leave every copy untouched")
	assert.Len(t, logger.warnMessages, 3)
}
