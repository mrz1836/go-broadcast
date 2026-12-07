package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Real squawk v2.74.0 release asset digests (GitHub Releases API), as pinned in go-fortress's
// 10-migrations.env.
const (
	squawkSHA274LinuxAMD64   = "62e2df12169cfdc77bb5f151261cdce419db9b72c49816d6fbcc421314bf1083"
	squawkSHA274LinuxARM64   = "89aacf30e03ab578b4c750a111fbfc9eb9077ea5a485b22cc5d8f8be03aa815d"
	squawkSHA274DarwinAMD64  = "3f296928f6e33b1c0384fa5e34600b6e35f3f571d336b15e040dd50305d15fd7"
	squawkSHA274DarwinARM64  = "026890261715b55cd5bbc591ce763b485d72fff5252a5bf2bd035b9f8ea54f09"
	squawkSHA274WindowsAMD64 = "70af7e77b585c5bceff9aa3d96725779f78f3c85345087134bba5d7201e3bb1b"
)

// squawkEnv returns a 10-migrations.env body pinning squawk v2.74.0 and its five digests.
func squawkEnv() string {
	return "MAGE_X_SQUAWK_VERSION=v2.74.0\n" +
		"MAGE_X_SQUAWK_SHA256_LINUX_AMD64=" + squawkSHA274LinuxAMD64 + "\n" +
		"MAGE_X_SQUAWK_SHA256_LINUX_ARM64=" + squawkSHA274LinuxARM64 + "\n" +
		"MAGE_X_SQUAWK_SHA256_DARWIN_AMD64=" + squawkSHA274DarwinAMD64 + "\n" +
		"MAGE_X_SQUAWK_SHA256_DARWIN_ARM64=" + squawkSHA274DarwinARM64 + "\n" +
		"MAGE_X_SQUAWK_SHA256_WINDOWS_AMD64=" + squawkSHA274WindowsAMD64 + "\n"
}

// squawkNextDigests returns fabricated v2.75.0 asset digests, including a non-pinned asset.
func squawkNextDigests() map[string]string {
	return map[string]string{
		"squawk-linux-x64":       hexDigest("a"),
		"squawk-linux-arm64":     hexDigest("b"),
		"squawk-darwin-x64":      hexDigest("c"),
		"squawk-darwin-arm64":    hexDigest("d"),
		"squawk-windows-x64.exe": hexDigest("e"),
		"squawk-linux-musl-x64":  hexDigest("f"),
	}
}

func TestVersionUpdateServiceResolveChecksumUpdatesFromReleaseAPI(t *testing.T) {
	tools := map[string]*ToolInfo{"squawk": GetToolDefinitions()["squawk"]}
	envContent := []byte(squawkEnv())
	bump := func() []CheckResult {
		return []CheckResult{{
			Tool: "squawk", EnvVars: []string{"MAGE_X_SQUAWK_VERSION"},
			CurrentVersion: "v2.74.0", LatestVersion: "v2.75.0", Status: "update-available",
		}}
	}
	newService := func(checker *MockVersionChecker) *VersionUpdateService {
		return NewVersionUpdateService(checker, NewMockFileUpdater(), NewMockLogger(), false, false, 0)
	}

	t.Run("version bump takes all five digests from the Releases API", func(t *testing.T) {
		checker := NewMockVersionChecker()
		checker.SetAssetDigests("sbdchd", "squawk", "v2.75.0", squawkNextDigests())

		out := newService(checker).resolveChecksumUpdates(t.Context(), tools, bump(), envContent)

		require.Len(t, out, 1)
		assert.Equal(t, "update-available", out[0].Status)
		assert.Equal(t, map[string]string{
			"MAGE_X_SQUAWK_SHA256_LINUX_AMD64":   hexDigest("a"),
			"MAGE_X_SQUAWK_SHA256_LINUX_ARM64":   hexDigest("b"),
			"MAGE_X_SQUAWK_SHA256_DARWIN_AMD64":  hexDigest("c"),
			"MAGE_X_SQUAWK_SHA256_DARWIN_ARM64":  hexDigest("d"),
			"MAGE_X_SQUAWK_SHA256_WINDOWS_AMD64": hexDigest("e"),
		}, out[0].ChecksumUpdates)
		assert.ElementsMatch(t, []ReferenceUpdate{
			{Old: squawkSHA274LinuxAMD64, New: hexDigest("a")},
			{Old: squawkSHA274LinuxARM64, New: hexDigest("b")},
			{Old: squawkSHA274DarwinAMD64, New: hexDigest("c")},
			{Old: squawkSHA274DarwinARM64, New: hexDigest("d")},
			{Old: squawkSHA274WindowsAMD64, New: hexDigest("e")},
		}, out[0].References, "each replaced digest also moves wherever it is repeated")
		assert.Equal(t, []string{"sbdchd/squawk@v2.75.0"}, checker.assetDigestCalls)
		assert.Empty(t, checker.GetChecksumCalls(), "squawk has no manifest to download")
	})

	t.Run("version bump is held when an asset digest is missing", func(t *testing.T) {
		digests := squawkNextDigests()
		delete(digests, "squawk-windows-x64.exe")
		checker := NewMockVersionChecker()
		checker.SetAssetDigests("sbdchd", "squawk", "v2.75.0", digests)
		logger := NewMockLogger()
		service := NewVersionUpdateService(checker, NewMockFileUpdater(), logger, false, false, 0)

		out := service.resolveChecksumUpdates(t.Context(), tools, bump(), envContent)

		require.Len(t, out, 1)
		assert.Equal(t, "error", out[0].Status, "must not write a version bump without every digest")
		require.ErrorIs(t, out[0].Error, ErrReleaseChecksums)
		assert.Contains(t, out[0].Error.Error(), "squawk-windows-x64.exe")
		assert.Nil(t, out[0].ChecksumUpdates)
		assert.Nil(t, out[0].References)
		require.Len(t, logger.warnMessages, 1)
		assert.Contains(t, logger.warnMessages[0], "holding v2.75.0 update")
	})

	t.Run("version bump is held when the Releases API fails", func(t *testing.T) {
		checker := NewMockVersionChecker()
		checker.SetAssetDigestError("sbdchd", "squawk", "v2.75.0", errRateLimited)

		out := newService(checker).resolveChecksumUpdates(t.Context(), tools, bump(), envContent)

		require.Len(t, out, 1)
		assert.Equal(t, "error", out[0].Status)
		require.ErrorIs(t, out[0].Error, errRateLimited)
	})

	t.Run("current version with matching digests is left alone", func(t *testing.T) {
		checker := NewMockVersionChecker()
		checker.SetAssetDigests("sbdchd", "squawk", "v2.74.0", map[string]string{
			"squawk-linux-x64":       squawkSHA274LinuxAMD64,
			"squawk-linux-arm64":     squawkSHA274LinuxARM64,
			"squawk-darwin-x64":      squawkSHA274DarwinAMD64,
			"squawk-darwin-arm64":    squawkSHA274DarwinARM64,
			"squawk-windows-x64.exe": squawkSHA274WindowsAMD64,
		})
		results := []CheckResult{{Tool: "squawk", CurrentVersion: "v2.74.0", LatestVersion: "v2.74.0", Status: "up-to-date"}}

		out := newService(checker).resolveChecksumUpdates(t.Context(), tools, results, envContent)

		require.Len(t, out, 1)
		assert.Equal(t, "up-to-date", out[0].Status)
		assert.Empty(t, out[0].ChecksumUpdates)
	})
}

func TestVersionUpdateServiceRunSquawkBumpMovesRepeatedDigests(t *testing.T) {
	const (
		envFile  = ".github/env/10-migrations.env"
		docsFile = ".github/docs/database-checks.md"
	)
	checker := NewMockVersionChecker()
	checker.SetVersion("https://github.com/sbdchd/squawk", "v2.75.0")
	checker.SetAssetDigests("sbdchd", "squawk", "v2.75.0", squawkNextDigests())
	updater := NewMockFileUpdater()
	updater.SetContent(envFile, []byte(squawkEnv()))
	updater.SetContent(docsFile, []byte("linux/amd64: `"+squawkSHA274LinuxAMD64+"`\n"))
	service := NewVersionUpdateService(checker, updater, NewMockLogger(), false, false, 0)

	require.NoError(t, service.RunWithTreeFiles(t.Context(), []string{envFile}, []string{docsFile}))

	written := string(updater.GetWrittenData(envFile))
	assert.Contains(t, written, "MAGE_X_SQUAWK_VERSION=v2.75.0\n")
	assert.Contains(t, written, "MAGE_X_SQUAWK_SHA256_LINUX_AMD64="+hexDigest("a")+"\n")
	assert.Contains(t, written, "MAGE_X_SQUAWK_SHA256_WINDOWS_AMD64="+hexDigest("e")+"\n")
	assert.NotContains(t, written, squawkSHA274DarwinARM64)
	assert.Equal(t, "linux/amd64: `"+hexDigest("a")+"`\n", string(updater.GetWrittenData(docsFile)))
}

func TestVersionUpdateServiceRunSkipsToolsNotPinned(t *testing.T) {
	checker := NewMockVersionChecker()
	checker.SetVersion("github.com/mrz1836/go-coverage", "v1.1.15")
	logger := NewMockLogger()
	updater := NewMockFileUpdater()
	const file = ".github/env/10-coverage.env"
	updater.SetContent(file, []byte("GO_COVERAGE_VERSION=v1.1.15\n# MAGE_X_SQUAWK_VERSION is not set here\nMAGE_X_VACUUM_VERSION=\n"))
	service := NewVersionUpdateService(checker, updater, logger, true, false, 0)

	require.NoError(t, service.Run(t.Context(), []string{file}))

	assert.Equal(t, []string{"github.com/mrz1836/go-coverage"}, checker.GetCalls(), "only pinned tools are looked up")
	assert.Empty(t, checker.assetDigestCalls)
	info := strings.Join(logger.GetInfoMessages(), "\n")
	assert.Contains(t, info, "Checking 1 tools and 0 image pins")
	assert.Contains(t, info, "squawk")
	assert.Contains(t, info, "vacuum")
}

func TestVersionUpdateOptionsFromEnv(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want VersionUpdateOptions
	}{
		{
			name: "defaults are a dry run with digest refresh",
			env:  map[string]string{},
			want: VersionUpdateOptions{DryRun: true, RefreshImageDigests: true},
		},
		{
			name: "apply updates including majors",
			env:  map[string]string{"UPDATE_VERSIONS": "true", "ALLOW_MAJOR_UPGRADES": "true"},
			want: VersionUpdateOptions{AllowMajorUpgrades: true, RefreshImageDigests: true},
		},
		{
			name: "digest refresh off and another repository",
			env:  map[string]string{"REFRESH_IMAGE_DIGESTS": "false", "UPDATE_VERSIONS_REPO": " ../go-fortress "},
			want: VersionUpdateOptions{DryRun: true, RepoRoot: "../go-fortress"},
		},
		{
			name: "unparsable values keep the safe defaults",
			env:  map[string]string{"UPDATE_VERSIONS": "yes please", "REFRESH_IMAGE_DIGESTS": "nope"},
			want: VersionUpdateOptions{DryRun: true, RefreshImageDigests: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := VersionUpdateOptionsFromEnv(func(name string) string { return tt.env[name] })
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestRunVersionUpdateWithOptionsRepoRoot(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) string {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		return path
	}
	pg := "postgres:18.7@sha256:" + pgDigest187
	pgNew := "postgres:18.8@sha256:" + pgDigest188
	envFile := write(".github/env/20-postgres.env", "MAGE_X_POSTGRES_IMAGE="+pg+"\n")
	overrideFile := write(".github/env/90-project.env", "MAGE_X_POSTGRES_IMAGE="+pg+"\n")
	actionFile := write(".github/actions/configure-postgres/action.yml", `DEFAULT_POSTGRES_IMAGE="`+pg+`"`+"\n")
	outsideFile := write("README.md", pg+"\n")

	originalService := versionUpdateService
	defer func() {
		setVersionUpdateService(originalService)
		resetVersionUpdateService()
	}()
	service := NewVersionUpdateService(NewMockVersionChecker(), NewFileUpdater(), NewMockLogger(), false, false, 0)
	service.SetImageRegistry(newImageFixtureRegistry())
	setVersionUpdateService(service)

	require.NoError(t, RunVersionUpdateWithOptions(VersionUpdateOptions{RepoRoot: root, RefreshImageDigests: true}))

	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path) //nolint:gosec // G304: test fixture paths under t.TempDir()
		require.NoError(t, err)
		return string(data)
	}
	assert.Equal(t, "MAGE_X_POSTGRES_IMAGE="+pgNew+"\n", read(envFile))
	assert.Equal(t, `DEFAULT_POSTGRES_IMAGE="`+pgNew+`"`+"\n", read(actionFile))
	assert.Equal(t, "MAGE_X_POSTGRES_IMAGE="+pg+"\n", read(overrideFile), "project overrides are never touched")
	assert.Equal(t, pg+"\n", read(outsideFile), "only the .github tree is scanned")
	assert.Equal(t, `DEFAULT_POSTGRES_IMAGE="`+pg+`"`+"\n", read(actionFile+".backup"))
}

func TestRealVersionCheckerFetchReleaseAssetDigests(t *testing.T) {
	t.Run("rejects missing arguments", func(t *testing.T) {
		_, err := NewVersionChecker(false).FetchReleaseAssetDigests(t.Context(), "sbdchd", "", "v2.74.0")
		require.ErrorIs(t, err, ErrReleaseChecksums)
	})

	t.Run("parses asset digests from the Releases API", func(t *testing.T) {
		body := `{"tag_name":"v2.74.0","assets":[
			{"name":"squawk-linux-x64","digest":"sha256:` + squawkSHA274LinuxAMD64 + `"},
			{"name":"squawk-darwin-arm64","digest":"SHA256:` + strings.ToUpper(squawkSHA274DarwinARM64) + `"},
			{"name":"old-asset","digest":null},
			{"name":"sha512-asset","digest":"sha512:abcd"},
			{"name":"short-asset","digest":"sha256:abcd"}
		]}`
		var gotURL, gotAccept string
		checker := newStubChecker(func(req *http.Request) (*http.Response, error) {
			gotURL = req.URL.String()
			gotAccept = req.Header.Get("Accept")
			return textResponse(http.StatusOK, body), nil
		})

		digests, err := checker.FetchReleaseAssetDigests(t.Context(), "sbdchd", "squawk", "v2.74.0")
		require.NoError(t, err)
		assert.Equal(t, "https://api.github.com/repos/sbdchd/squawk/releases/tags/v2.74.0", gotURL)
		assert.Equal(t, "application/vnd.github+json", gotAccept)
		assert.Equal(t, map[string]string{
			"squawk-linux-x64":    squawkSHA274LinuxAMD64,
			"squawk-darwin-arm64": squawkSHA274DarwinARM64,
		}, digests, "only valid sha256 digests are kept, lowercased")
	})

	t.Run("release without digests is an error", func(t *testing.T) {
		checker := newStubChecker(func(_ *http.Request) (*http.Response, error) {
			return textResponse(http.StatusOK, `{"tag_name":"v1.0.0","assets":[{"name":"a","digest":null}]}`), nil
		})
		_, err := checker.FetchReleaseAssetDigests(t.Context(), "sbdchd", "squawk", "v1.0.0")
		require.ErrorIs(t, err, ErrReleaseChecksums)
	})

	t.Run("a different release than requested is an error", func(t *testing.T) {
		checker := newStubChecker(func(_ *http.Request) (*http.Response, error) {
			return textResponse(http.StatusOK, `{"tag_name":"v2.75.0","assets":[{"name":"squawk-linux-x64","digest":"sha256:`+squawkSHA274LinuxAMD64+`"}]}`), nil
		})
		_, err := checker.FetchReleaseAssetDigests(t.Context(), "sbdchd", "squawk", "v2.74.0")
		require.ErrorIs(t, err, ErrReleaseChecksums)
		assert.Contains(t, err.Error(), `returned release "v2.75.0"`)
	})

	t.Run("non-200 response is an error", func(t *testing.T) {
		checker := newStubChecker(func(_ *http.Request) (*http.Response, error) {
			return textResponse(http.StatusNotFound, `{"message":"Not Found"}`), nil
		})
		_, err := checker.FetchReleaseAssetDigests(t.Context(), "sbdchd", "squawk", "v9.9.9")
		require.ErrorIs(t, err, ErrReleaseChecksums)
		require.ErrorIs(t, err, ErrGitHubAPI)
	})

	t.Run("malformed JSON is an error", func(t *testing.T) {
		checker := newStubChecker(func(_ *http.Request) (*http.Response, error) {
			return textResponse(http.StatusOK, `{`), nil
		})
		_, err := checker.FetchReleaseAssetDigests(t.Context(), "sbdchd", "squawk", "v2.74.0")
		require.ErrorIs(t, err, ErrReleaseChecksums)
	})

	t.Run("reads the real squawk release", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping integration test")
		}
		digests, err := NewVersionChecker(false).FetchReleaseAssetDigests(t.Context(), "sbdchd", "squawk", "v2.74.0")
		if err != nil {
			t.Logf("Network error (expected in some envs): %v", err)
			return
		}
		assert.Equal(t, squawkSHA274LinuxAMD64, digests["squawk-linux-x64"])
		assert.Equal(t, squawkSHA274LinuxARM64, digests["squawk-linux-arm64"])
		assert.Equal(t, squawkSHA274DarwinAMD64, digests["squawk-darwin-x64"])
		assert.Equal(t, squawkSHA274DarwinARM64, digests["squawk-darwin-arm64"])
		assert.Equal(t, squawkSHA274WindowsAMD64, digests["squawk-windows-x64.exe"])
	})
}
