package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
)

// maxScannedFileSize caps the size of a .github tree file scanned for pinned copies. Larger
// files are generated artifacts or images, never hand-written configuration.
const maxScannedFileSize = 2 << 20

// ReferenceUpdate rewrites every copy of a pinned value across the scanned files: a container
// image reference ("postgres:18.7@sha256:<digest>") or a bare SHA-256 digest that a checksum
// pin repeats outside its env file. Old is matched as a whole token (see referenceBoundary),
// so it never rewrites a longer name or digest that merely contains it.
type ReferenceUpdate struct {
	Old string // exact text to replace
	New string // replacement text
}

// sha256HexRunRegexp matches a run of 64 hex characters, used to shorten digests in logs.
var sha256HexRunRegexp = regexp.MustCompile(`[0-9a-fA-F]{64}`)

// shortenDigests abbreviates every 64-char hex digest in s to its first 12 characters so log
// lines stay readable ("postgres:18.7@sha256:64c8b0d31e4a…").
func shortenDigests(s string) string {
	return sha256HexRunRegexp.ReplaceAllStringFunc(s, func(digest string) string {
		return digest[:12] + "…"
	})
}

// isOverrideEnvFile reports whether name is a project-override (90-*) or local (99-*) env file.
// Those files belong to the project, not to the synced configuration, so the updater never
// reads or rewrites them.
func isOverrideEnvFile(name string) bool {
	return strings.HasPrefix(name, "90-") || strings.HasPrefix(name, "99-")
}

// discoverTreeFiles lists the files under githubDir (a repository's .github directory) that may
// repeat a pinned value: workflows, composite actions, ci-tester fixtures, docs, and the
// non-.env files of .github/env.
//
// Parameters:
// - githubDir: the .github directory to walk
// - envFiles: the env files already loaded by the updater; they are excluded from the result
//
// Returns:
// - The matching paths in lexical order, or an error when the walk fails
//
// Notes:
// - Symlinks and other non-regular files are skipped, never followed
// - 90-*/99-* override env files, *.backup files written by the updater, and files larger
// than maxScannedFileSize are skipped
func discoverTreeFiles(githubDir string, envFiles []string) ([]string, error) {
	loaded := make(map[string]struct{}, len(envFiles))
	for _, f := range envFiles {
		loaded[filepath.Clean(f)] = struct{}{}
	}
	envDir := filepath.Join(githubDir, "env")

	var files []string
	walkErr := filepath.WalkDir(githubDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		if strings.HasSuffix(path, ".backup") {
			return nil
		}
		if _, ok := loaded[filepath.Clean(path)]; ok {
			return nil
		}
		if filepath.Dir(path) == envDir && isOverrideEnvFile(d.Name()) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > maxScannedFileSize {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("failed to scan %s: %w", githubDir, walkErr)
	}
	return files, nil
}

// isReferenceNameByte reports whether b can continue an image name or a hex digest, i.e.
// whether a match next to it would be part of a longer token.
func isReferenceNameByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '.' || b == '_' || b == '-'
}

// referenceBoundary reports whether content[start:end] (an occurrence of ref) stands on its
// own rather than inside a longer token. The byte after it must not be alphanumeric (a longer
// digest); the byte before it must not continue a name or digest. A '/' before it is accepted
// only for "library/" on a namespace-less ref, because docker.io/library/postgres is the same
// official image as postgres, while any other namespace (bitnami/postgres) is a different one.
func referenceBoundary(content []byte, start, end int, ref string) bool {
	if end < len(content) {
		next := content[end]
		if next >= 'a' && next <= 'z' || next >= 'A' && next <= 'Z' || next >= '0' && next <= '9' {
			return false
		}
	}
	if start == 0 {
		return true
	}
	prev := content[start-1]
	if isReferenceNameByte(prev) {
		return false
	}
	if prev == '/' {
		return !strings.Contains(ref, "/") && bytes.HasSuffix(content[:start], []byte("library/"))
	}
	return true
}

// replacePinnedReference replaces every whole-token occurrence of oldRef in content with
// newRef and returns the new content and the number of replacements. Content is returned
// unchanged (same slice) when nothing matched.
func replacePinnedReference(content []byte, oldRef, newRef string) ([]byte, int) {
	if oldRef == "" || oldRef == newRef {
		return content, 0
	}
	old := []byte(oldRef)

	var out bytes.Buffer
	count := 0
	last := 0
	for searchFrom := 0; searchFrom <= len(content)-len(old); {
		idx := bytes.Index(content[searchFrom:], old)
		if idx < 0 {
			break
		}
		start := searchFrom + idx
		end := start + len(old)
		if !referenceBoundary(content, start, end, oldRef) {
			searchFrom = start + 1
			continue
		}
		out.Write(content[last:start])
		out.WriteString(newRef)
		last = end
		searchFrom = end
		count++
	}
	if count == 0 {
		return content, 0
	}
	out.Write(content[last:])
	return out.Bytes(), count
}
