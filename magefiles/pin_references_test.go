package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// hexDigest returns a fabricated 64-char lowercase hex digest made of c.
func hexDigest(c string) string {
	return strings.Repeat(c, 64)
}

func TestReplacePinnedReference(t *testing.T) {
	oldRef := "postgres:18.7@sha256:" + hexDigest("a")
	newRef := "postgres:18.8@sha256:" + hexDigest("b")
	oldDigest := hexDigest("c")
	newDigest := hexDigest("d")

	tests := []struct {
		name      string
		content   string
		old       string
		new       string
		want      string
		wantCount int
	}{
		{
			name:      "env assignment",
			content:   "MAGE_X_POSTGRES_IMAGE=" + oldRef + "\n",
			old:       oldRef,
			new:       newRef,
			want:      "MAGE_X_POSTGRES_IMAGE=" + newRef + "\n",
			wantCount: 1,
		},
		{
			name:      "quoted shell default and yaml values",
			content:   `DEFAULT="` + oldRef + `"` + "\nimage: " + oldRef + "\n  MAGE_X_POSTGRES_IMAGE: " + oldRef,
			old:       oldRef,
			new:       newRef,
			want:      `DEFAULT="` + newRef + `"` + "\nimage: " + newRef + "\n  MAGE_X_POSTGRES_IMAGE: " + newRef,
			wantCount: 3,
		},
		{
			name:      "markdown code span",
			content:   "| `" + oldRef + "` |",
			old:       oldRef,
			new:       newRef,
			want:      "| `" + newRef + "` |",
			wantCount: 1,
		},
		{
			name:      "docker.io/library spelling of an official image",
			content:   "image: docker.io/library/" + oldRef,
			old:       oldRef,
			new:       newRef,
			want:      "image: docker.io/library/" + newRef,
			wantCount: 1,
		},
		{
			name:    "other namespace is a different image",
			content: "image: bitnami/" + oldRef,
			old:     oldRef,
			new:     newRef,
			want:    "image: bitnami/" + oldRef,
		},
		{
			name:    "longer image name containing the old name",
			content: "image: mypostgres:18.7@sha256:" + hexDigest("a"),
			old:     oldRef,
			new:     newRef,
			want:    "image: mypostgres:18.7@sha256:" + hexDigest("a"),
		},
		{
			name:      "bare digest with sha256 prefix",
			content:   "sha256:" + oldDigest + "\nVAR=" + oldDigest,
			old:       oldDigest,
			new:       newDigest,
			want:      "sha256:" + newDigest + "\nVAR=" + newDigest,
			wantCount: 2,
		},
		{
			name:    "digest embedded in a longer hex run",
			content: "0" + oldDigest + " " + oldDigest + "f",
			old:     oldDigest,
			new:     newDigest,
			want:    "0" + oldDigest + " " + oldDigest + "f",
		},
		{
			name:    "no occurrence",
			content: "nothing to see",
			old:     oldRef,
			new:     newRef,
			want:    "nothing to see",
		},
		{
			name:    "identical old and new",
			content: oldRef,
			old:     oldRef,
			new:     oldRef,
			want:    oldRef,
		},
		{
			name:    "empty old",
			content: oldRef,
			old:     "",
			new:     newRef,
			want:    oldRef,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, count := replacePinnedReference([]byte(tt.content), tt.old, tt.new)
			assert.Equal(t, tt.want, string(got))
			assert.Equal(t, tt.wantCount, count)
		})
	}
}

func TestShortenDigests(t *testing.T) {
	assert.Equal(t, "postgres:18.7@sha256:aaaaaaaaaaaa…", shortenDigests("postgres:18.7@sha256:"+hexDigest("a")))
	assert.Equal(t, "v2.74.0", shortenDigests("v2.74.0"))
	assert.Equal(t, "bbbbbbbbbbbb… -> cccccccccccc…", shortenDigests(hexDigest("b")+" -> "+hexDigest("c")))
}

func TestDiscoverTreeFiles(t *testing.T) {
	root := t.TempDir()
	githubDir := filepath.Join(root, ".github")
	write := func(rel, content string) string {
		t.Helper()
		path := filepath.Join(githubDir, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		return path
	}

	envFile := write("env/20-postgres.env", "MAGE_X_POSTGRES_IMAGE=x\n")
	write("env/90-project.env", "override\n")
	write("env/99-local.env", "local\n")
	write("env/README.md", "docs\n")
	write("env/20-postgres.env.backup", "backup\n")
	workflow := write("workflows/fortress-test-matrix.yml", "jobs:\n")
	action := write("actions/configure-postgres/action.yml", "runs:\n")
	fixture := write("ci-tester/fixtures/pg-service/.github/workflows/ci.yml", "jobs:\n")
	envReadme := filepath.Join(githubDir, "env", "README.md")
	write("images/huge.bin", strings.Repeat("x", maxScannedFileSize+1))
	require.NoError(t, os.Symlink(workflow, filepath.Join(githubDir, "workflows", "link.yml")))

	files, err := discoverTreeFiles(githubDir, []string{envFile})
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{action, fixture, envReadme, workflow}, files)
	assert.IsNonDecreasing(t, files, "files are returned in lexical order")
}

func TestDiscoverTreeFilesMissingDirectory(t *testing.T) {
	_, err := discoverTreeFiles(filepath.Join(t.TempDir(), "missing"), nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to scan")
}

func TestIsOverrideEnvFile(t *testing.T) {
	tests := []struct {
		name string
		file string
		want bool
	}{
		{"project override", "90-project.env", true},
		{"local override", "99-local.env", true},
		{"synced core", "00-core.env", false},
		{"synced service", "20-postgres.env", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isOverrideEnvFile(tt.file))
		})
	}
}
