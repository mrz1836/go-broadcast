package sync

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/sirupsen/logrus"

	"github.com/mrz1836/go-broadcast/internal/config"
	"github.com/mrz1836/go-broadcast/internal/gh"
	"github.com/mrz1836/go-broadcast/internal/transform"
)

// goModFile is the file whose module directive names a repository's root module.
const goModFile = "go.mod"

// goModulePaths resolves the root Go module paths of a target sync's source and
// target repositories for the go-module-path-replacer transform.
//
// The source path is read from the source clone and the target path from the
// target branch with a single GetFile request, both on first use and at most once
// per target sync. A go.mod that does not exist on either side, or one without a
// module directive, leaves that path empty; the transform then does nothing and
// the sync behaves as it did before module paths were rewritten.
//
// Any other failure to read either go.mod (a rate limit, a network error) is
// returned as an error instead. Falling back to the repository name there would
// write github.com/<Org>/<Repo> over a target that already holds its real module
// path, so a transient error would open a pull request reverting it.
//
// A goModulePaths is safe for concurrent use and, like targetTree, is bound to one
// repository and branch for the lifetime of one target sync.
type goModulePaths struct {
	client    gh.Client
	repo      string
	branch    string // As configured; empty means the repository's default branch
	sourceDir string // Root of the source clone
	logger    *logrus.Entry

	once   sync.Once
	source string
	target string
	err    error
}

// newGoModulePaths returns a goModulePaths for the given target repository and
// branch whose source repository is cloned at sourceDir. Nothing is read until
// the first call to resolve.
func newGoModulePaths(client gh.Client, repo, branch, sourceDir string, logger *logrus.Entry) *goModulePaths {
	if logger == nil {
		logger = logrus.NewEntry(logrus.StandardLogger())
	}
	return &goModulePaths{
		client:    client,
		repo:      repo,
		branch:    branch,
		sourceDir: sourceDir,
		logger:    logger,
	}
}

// serves reports whether m describes the branch that target syncs against.
// It is false for a nil goModulePaths.
func (m *goModulePaths) serves(target config.TargetConfig) bool {
	return m != nil && m.repo == target.Repo && m.branch == target.Branch
}

// resolve returns the source and target module paths, reading both go.mod files
// on the first call. Either path is empty when that go.mod does not exist or
// declares no module. The error, when set, is returned by every call and both
// paths are empty. A nil goModulePaths resolves to two empty paths.
func (m *goModulePaths) resolve(ctx context.Context) (source, target string, err error) {
	if m == nil {
		return "", "", nil
	}
	m.once.Do(func() {
		m.source, m.target, m.err = m.load(ctx)
	})
	return m.source, m.target, m.err
}

// load reads the source go.mod and, only when it declares a module, fetches the
// target go.mod. A go.mod that does not exist yields an empty path; any other
// failure to read one is returned.
func (m *goModulePaths) load(ctx context.Context) (source, target string, err error) {
	log := m.logger.WithFields(logrus.Fields{
		"target_repo":   m.repo,
		"target_branch": m.branch,
	})

	sourceContent, err := os.ReadFile(filepath.Join(m.sourceDir, goModFile))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			log.Debug("Source has no go.mod; Go module paths will not be rewritten")
			return "", "", nil
		}
		return "", "", fmt.Errorf("failed to read source go.mod: %w", err)
	}
	source = transform.ModulePath(sourceContent)
	if source == "" {
		log.Debug("Source go.mod declares no module; Go module paths will not be rewritten")
		return "", "", nil
	}

	fileContent, err := m.client.GetFile(ctx, m.repo, goModFile, m.branch)
	if err != nil {
		if errors.Is(err, gh.ErrFileNotFound) {
			log.Debug("Target has no go.mod; Go module paths will not be rewritten")
			return source, "", nil
		}
		return "", "", fmt.Errorf("failed to read go.mod from %s: %w", m.repo, err)
	}
	if fileContent != nil {
		target = transform.ModulePath(fileContent.Content)
	}
	if target == "" {
		log.Debug("Target go.mod declares no module; Go module paths will not be rewritten")
		return source, "", nil
	}

	log.WithFields(logrus.Fields{
		"source_module": source,
		"target_module": target,
	}).Debug("Resolved Go module paths for rewriting")

	return source, target, nil
}
