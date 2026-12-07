package sync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-broadcast/internal/config"
	"github.com/mrz1836/go-broadcast/internal/gh"
	"github.com/mrz1836/go-broadcast/internal/git"
	"github.com/mrz1836/go-broadcast/internal/state"
	"github.com/mrz1836/go-broadcast/internal/transform"
)

const (
	moduleTestSourceRepo   = "mrz1836/go-broadcast"
	moduleTestTargetRepo   = "BitcoinSchema/go-bitcoin"
	moduleTestSourceModule = "github.com/mrz1836/go-broadcast"
	moduleTestTargetModule = "github.com/bitcoinschema/go-bitcoin/v3"

	// moduleTestSettings is the synced VS Code settings file as the source holds it.
	moduleTestSettings = "{\n    \"gopls\": {\n        \"formatting.local\": \"github.com/mrz1836/go-broadcast\",\n    },\n}\n"
	// moduleTestSettingsFixed is the settings file a target whose module is
	// moduleTestTargetModule must hold.
	moduleTestSettingsFixed = "{\n    \"gopls\": {\n        \"formatting.local\": \"github.com/bitcoinschema/go-bitcoin/v3\",\n    },\n}\n"
	// moduleTestSettingsLegacy is what the repository name transform alone produced.
	moduleTestSettingsLegacy = "{\n    \"gopls\": {\n        \"formatting.local\": \"github.com/BitcoinSchema/go-bitcoin\",\n    },\n}\n"

	moduleTestMageYAML      = "project:\n  name: go-broadcast\n  module: github.com/mrz1836/go-broadcast\n"
	moduleTestMageYAMLFixed = "project:\n  name: go-bitcoin\n  module: github.com/bitcoinschema/go-bitcoin/v3\n"
)

var errModuleTestRateLimited = errors.New("API rate limit exceeded")

// newModuleTestChain returns the transform chain the sync builds when a target
// enables repo_name.
func newModuleTestChain() transform.Chain {
	return transform.NewChain(nil).
		Add(transform.NewGoModuleTransformer()).
		Add(transform.NewRepoTransformer())
}

// writeModuleTestFiles writes files (relative path to content) below dir.
func writeModuleTestFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for filePath, content := range files {
		fullPath := filepath.Join(dir, filepath.FromSlash(filePath))
		require.NoError(t, os.MkdirAll(filepath.Dir(fullPath), 0o750))
		require.NoError(t, os.WriteFile(fullPath, []byte(content), 0o600))
	}
}

// expectTargetGoMod sets up the single target go.mod request a target sync may make.
func expectTargetGoMod(client *gh.MockClient, content *gh.FileContent, err error) {
	client.On("GetFile", mock.Anything, moduleTestTargetRepo, goModFile, "").Return(content, err).Once()
}

func TestGoModulePathsResolve(t *testing.T) {
	tests := []struct {
		name          string
		sourceGoMod   string // Empty means the source has no go.mod
		fetchesTarget bool
		targetContent *gh.FileContent
		targetErr     error
		wantSource    string
		wantTarget    string
		wantErr       error
	}{
		{
			name:          "both modules declared",
			sourceGoMod:   "module " + moduleTestSourceModule + "\n",
			fetchesTarget: true,
			targetContent: &gh.FileContent{Content: []byte("module " + moduleTestTargetModule + "\n\ngo 1.24\n")},
			wantSource:    moduleTestSourceModule,
			wantTarget:    moduleTestTargetModule,
		},
		{
			name:        "source has no go.mod",
			sourceGoMod: "",
		},
		{
			name:        "source go.mod declares no module",
			sourceGoMod: "go 1.26.0\n",
		},
		{
			name:          "target go.mod not found",
			sourceGoMod:   "module " + moduleTestSourceModule + "\n",
			fetchesTarget: true,
			targetErr:     gh.ErrFileNotFound,
			wantSource:    moduleTestSourceModule,
		},
		{
			name:          "target go.mod request fails",
			sourceGoMod:   "module " + moduleTestSourceModule + "\n",
			fetchesTarget: true,
			targetErr:     errModuleTestRateLimited,
			wantErr:       errModuleTestRateLimited,
		},
		{
			name:          "target go.mod declares no module",
			sourceGoMod:   "module " + moduleTestSourceModule + "\n",
			fetchesTarget: true,
			targetContent: &gh.FileContent{Content: []byte("go 1.24\n")},
			wantSource:    moduleTestSourceModule,
		},
		{
			name:          "target go.mod response without content",
			sourceGoMod:   "module " + moduleTestSourceModule + "\n",
			fetchesTarget: true,
			wantSource:    moduleTestSourceModule,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sourceDir := t.TempDir()
			if tt.sourceGoMod != "" {
				writeModuleTestFiles(t, sourceDir, map[string]string{goModFile: tt.sourceGoMod})
			}

			client := newTreeTestClient(t)
			if tt.fetchesTarget {
				expectTargetGoMod(client, tt.targetContent, tt.targetErr)
			}

			paths := newGoModulePaths(client, moduleTestTargetRepo, "", sourceDir, nil)
			source, target, err := paths.resolve(t.Context())

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantSource, source)
			assert.Equal(t, tt.wantTarget, target)
			client.AssertExpectations(t)
		})
	}
}

// TestGoModulePathsResolveSourceReadError verifies a source go.mod that exists
// but cannot be read is an error, not a silent fallback.
func TestGoModulePathsResolveSourceReadError(t *testing.T) {
	sourceDir := t.TempDir()
	// A directory named go.mod exists but cannot be read as a file.
	require.NoError(t, os.Mkdir(filepath.Join(sourceDir, goModFile), 0o750))

	client := newTreeTestClient(t)
	// No go.mod expectation: the target is not requested after a source failure.

	paths := newGoModulePaths(client, moduleTestTargetRepo, "", sourceDir, nil)
	source, target, err := paths.resolve(t.Context())

	require.Error(t, err)
	assert.Empty(t, source)
	assert.Empty(t, target)
	client.AssertExpectations(t)
}

// TestGoModulePathsResolveCachesError verifies a failed lookup is not retried
// within one target sync and every caller sees the same error.
func TestGoModulePathsResolveCachesError(t *testing.T) {
	sourceDir := t.TempDir()
	writeModuleTestFiles(t, sourceDir, map[string]string{goModFile: "module " + moduleTestSourceModule + "\n"})

	client := newTreeTestClient(t)
	expectTargetGoMod(client, nil, errModuleTestRateLimited)

	paths := newGoModulePaths(client, moduleTestTargetRepo, "", sourceDir, nil)
	for range 3 {
		_, _, err := paths.resolve(t.Context())
		require.ErrorIs(t, err, errModuleTestRateLimited)
	}

	client.AssertExpectations(t)
	client.AssertNumberOfCalls(t, "GetFile", 1)
}

func TestGoModulePathsResolveNil(t *testing.T) {
	var paths *goModulePaths
	source, target, err := paths.resolve(t.Context())

	require.NoError(t, err)
	assert.Empty(t, source)
	assert.Empty(t, target)
}

// TestGoModulePathsResolveFetchesTargetOnce verifies concurrent and repeated
// lookups share a single target go.mod request.
func TestGoModulePathsResolveFetchesTargetOnce(t *testing.T) {
	sourceDir := t.TempDir()
	writeModuleTestFiles(t, sourceDir, map[string]string{goModFile: "module " + moduleTestSourceModule + "\n"})

	client := newTreeTestClient(t)
	client.On("GetFile", mock.Anything, moduleTestTargetRepo, goModFile, "develop").
		Return(&gh.FileContent{Content: []byte("module " + moduleTestTargetModule + "\n")}, nil).Once()

	paths := newGoModulePaths(client, moduleTestTargetRepo, "develop", sourceDir, nil)

	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Go(func() {
			source, target, err := paths.resolve(t.Context())
			errs[i] = err
			assert.Equal(t, moduleTestSourceModule, source)
			assert.Equal(t, moduleTestTargetModule, target)
		})
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}

	source, target, err := paths.resolve(t.Context())
	require.NoError(t, err)
	assert.Equal(t, moduleTestSourceModule, source)
	assert.Equal(t, moduleTestTargetModule, target)

	client.AssertExpectations(t)
	client.AssertNumberOfCalls(t, "GetFile", 1)
}

func TestGoModulePathsServes(t *testing.T) {
	paths := newGoModulePaths(nil, "owner/repo", "main", "", nil)

	assert.True(t, paths.serves(config.TargetConfig{Repo: "owner/repo", Branch: "main"}))
	assert.False(t, paths.serves(config.TargetConfig{Repo: "owner/other", Branch: "main"}))
	assert.False(t, paths.serves(config.TargetConfig{Repo: "owner/repo", Branch: "develop"}))

	var nilPaths *goModulePaths
	assert.False(t, nilPaths.serves(config.TargetConfig{Repo: "owner/repo", Branch: "main"}))
}

// TestRepositorySyncProcessFileRewritesGoModulePath verifies the synced VS Code
// settings carry the target's real module path, and that a target without a
// readable go.mod gets exactly what the repository name transform produced before.
func TestRepositorySyncProcessFileRewritesGoModulePath(t *testing.T) {
	tests := []struct {
		name          string
		targetContent *gh.FileContent
		targetErr     error
		wantSettings  string
		wantMageYAML  string
	}{
		{
			name:          "target module from go.mod",
			targetContent: &gh.FileContent{Content: []byte("module " + moduleTestTargetModule + "\n\ngo 1.24\n")},
			wantSettings:  moduleTestSettingsFixed,
			wantMageYAML:  moduleTestMageYAMLFixed,
		},
		{
			name:         "target go.mod not found",
			targetErr:    gh.ErrFileNotFound,
			wantSettings: moduleTestSettingsLegacy,
			wantMageYAML: "project:\n  name: go-bitcoin\n  module: github.com/BitcoinSchema/go-bitcoin\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sourceDir := t.TempDir()
			writeModuleTestFiles(t, sourceDir, map[string]string{
				goModFile:               "module " + moduleTestSourceModule + "\n\ngo 1.26.0\n",
				".vscode/settings.json": moduleTestSettings,
				".mage.yaml":            moduleTestMageYAML,
			})

			client := newTreeTestClient(t)
			expectTargetGoMod(client, tt.targetContent, tt.targetErr)
			client.On("GetFile", mock.Anything, moduleTestTargetRepo, ".vscode/settings.json", "").
				Return(&gh.FileContent{Content: []byte("{}\n")}, nil).Once()
			client.On("GetFile", mock.Anything, moduleTestTargetRepo, ".mage.yaml", "").
				Return(nil, gh.ErrFileNotFound).Once()

			logger := logrus.NewEntry(logrus.New())
			target := config.TargetConfig{Repo: moduleTestTargetRepo, Transform: config.Transform{RepoName: true}}
			rs := &RepositorySync{
				engine:      &Engine{gh: client, transform: newModuleTestChain()},
				target:      target,
				sourceState: &state.SourceState{Repo: moduleTestSourceRepo},
				logger:      logger,
				modulePaths: newGoModulePaths(client, target.Repo, target.Branch, sourceDir, logger),
			}

			settings, err := rs.processFile(t.Context(), sourceDir, config.FileMapping{Src: ".vscode/settings.json", Dest: ".vscode/settings.json"})
			require.NoError(t, err)
			require.NotNil(t, settings)
			assert.Equal(t, tt.wantSettings, string(settings.Content))

			mageYAML, err := rs.processFile(t.Context(), sourceDir, config.FileMapping{Src: ".mage.yaml", Dest: ".mage.yaml"})
			require.NoError(t, err)
			require.NotNil(t, mageYAML)
			assert.Equal(t, tt.wantMageYAML, string(mageYAML.Content))

			client.AssertExpectations(t)
			client.AssertNumberOfCalls(t, "GetFile", 3) // go.mod once, then each synced file
		})
	}
}

// TestRepositorySyncProcessFileFailsOnGoModError verifies a failed target go.mod
// request fails the file mapping instead of writing github.com/<Org>/<Repo> over
// a module path the target may already hold.
func TestRepositorySyncProcessFileFailsOnGoModError(t *testing.T) {
	sourceDir := t.TempDir()
	writeModuleTestFiles(t, sourceDir, map[string]string{
		goModFile:               "module " + moduleTestSourceModule + "\n",
		".vscode/settings.json": moduleTestSettings,
	})

	client := newTreeTestClient(t)
	expectTargetGoMod(client, nil, errModuleTestRateLimited)
	// No settings.json expectation: the file fails before its target content is read.

	logger := logrus.NewEntry(logrus.New())
	target := config.TargetConfig{Repo: moduleTestTargetRepo, Transform: config.Transform{RepoName: true}}
	rs := &RepositorySync{
		engine:      &Engine{gh: client, transform: newModuleTestChain()},
		target:      target,
		sourceState: &state.SourceState{Repo: moduleTestSourceRepo},
		logger:      logger,
		modulePaths: newGoModulePaths(client, target.Repo, target.Branch, sourceDir, logger),
	}

	change, err := rs.processFile(t.Context(), sourceDir, config.FileMapping{Src: ".vscode/settings.json", Dest: ".vscode/settings.json"})
	require.ErrorIs(t, err, errModuleTestRateLimited)
	assert.Nil(t, change)
	client.AssertExpectations(t)
}

// TestBatchProcessorSkipsFilesOnGoModError verifies a failed target go.mod
// request leaves repo_name files out of the change set, so no pull request
// reverts a target's module path, while files without repo_name still sync.
func TestBatchProcessorSkipsFilesOnGoModError(t *testing.T) {
	sourceDir := t.TempDir()
	writeModuleTestFiles(t, sourceDir, map[string]string{
		goModFile:               "module " + moduleTestSourceModule + "\n",
		".vscode/settings.json": moduleTestSettings,
		"plain.txt":             "no transform\n",
	})

	client := newTreeTestClient(t)
	expectTargetGoMod(client, nil, errModuleTestRateLimited)
	client.On("GetFile", mock.Anything, moduleTestTargetRepo, "plain.txt", "").Return(nil, gh.ErrFileNotFound).Once()

	logger := logrus.NewEntry(logrus.New())
	target := config.TargetConfig{Repo: moduleTestTargetRepo}
	engine := &Engine{gh: client, transform: newModuleTestChain()}
	processor := NewBatchProcessor(engine, target, &state.SourceState{Repo: moduleTestSourceRepo}, logger, 2)
	processor.modulePaths = newGoModulePaths(client, target.Repo, target.Branch, sourceDir, logger)

	jobs := []FileJob{
		NewFileJob(".vscode/settings.json", ".vscode/settings.json", config.Transform{RepoName: true}),
		NewFileJob("plain.txt", "plain.txt", config.Transform{}),
	}

	changes, err := processor.ProcessFiles(t.Context(), sourceDir, jobs)
	require.NoError(t, err)
	require.Len(t, changes, 1)
	assert.Equal(t, "plain.txt", changes[0].Path)
	client.AssertExpectations(t)
}

// TestRepositorySyncProcessFileSkipsGoModWithoutRepoName verifies a target that
// does not enable repo_name never requests its go.mod.
func TestRepositorySyncProcessFileSkipsGoModWithoutRepoName(t *testing.T) {
	sourceDir := t.TempDir()
	writeModuleTestFiles(t, sourceDir, map[string]string{
		goModFile:               "module " + moduleTestSourceModule + "\n",
		".vscode/settings.json": moduleTestSettings,
	})

	client := newTreeTestClient(t)
	client.On("GetFile", mock.Anything, moduleTestTargetRepo, ".vscode/settings.json", "").
		Return(nil, gh.ErrFileNotFound).Once()
	// No go.mod expectation: an unexpected request fails the test.

	logger := logrus.NewEntry(logrus.New())
	target := config.TargetConfig{
		Repo:      moduleTestTargetRepo,
		Transform: config.Transform{Variables: map[string]string{"UNUSED": "value"}},
	}
	rs := &RepositorySync{
		engine:      &Engine{gh: client, transform: newModuleTestChain()},
		target:      target,
		sourceState: &state.SourceState{Repo: moduleTestSourceRepo},
		logger:      logger,
		modulePaths: newGoModulePaths(client, target.Repo, target.Branch, sourceDir, logger),
	}

	change, err := rs.processFile(t.Context(), sourceDir, config.FileMapping{Src: ".vscode/settings.json", Dest: ".vscode/settings.json"})
	require.NoError(t, err)
	require.NotNil(t, change)
	assert.NotContains(t, string(change.Content), moduleTestTargetModule)
	client.AssertExpectations(t)
}

// TestBatchProcessorRewritesGoModulePathOncePerTarget verifies concurrent workers
// share one target go.mod request and each file gets the target's module path.
func TestBatchProcessorRewritesGoModulePathOncePerTarget(t *testing.T) {
	sourceDir := t.TempDir()
	files := map[string]string{
		goModFile:               "module " + moduleTestSourceModule + "\n",
		".vscode/settings.json": moduleTestSettings,
		".mage.yaml":            moduleTestMageYAML,
		"a.txt":                 "local prefix: github.com/mrz1836/go-broadcast\n",
		"b.txt":                 "import github.com/mrz1836/go-broadcast/internal/x\n",
	}
	writeModuleTestFiles(t, sourceDir, files)

	client := newTreeTestClient(t)
	expectTargetGoMod(client, &gh.FileContent{Content: []byte("module " + moduleTestTargetModule + "\n")}, nil)
	for _, name := range []string{".vscode/settings.json", ".mage.yaml", "a.txt", "b.txt"} {
		client.On("GetFile", mock.Anything, moduleTestTargetRepo, name, "").Return(nil, gh.ErrFileNotFound).Once()
	}

	logger := logrus.NewEntry(logrus.New())
	target := config.TargetConfig{Repo: moduleTestTargetRepo}
	engine := &Engine{gh: client, transform: newModuleTestChain()}
	processor := NewBatchProcessor(engine, target, &state.SourceState{Repo: moduleTestSourceRepo}, logger, 4)
	processor.modulePaths = newGoModulePaths(client, target.Repo, target.Branch, sourceDir, logger)

	repoName := config.Transform{RepoName: true}
	jobs := []FileJob{
		NewFileJob(".vscode/settings.json", ".vscode/settings.json", repoName),
		NewFileJob(".mage.yaml", ".mage.yaml", repoName),
		NewFileJob("a.txt", "a.txt", repoName),
		NewFileJob("b.txt", "b.txt", repoName),
	}

	changes, err := processor.ProcessFiles(t.Context(), sourceDir, jobs)
	require.NoError(t, err)

	byPath := make(map[string]string, len(changes))
	for _, change := range changes {
		byPath[change.Path] = string(change.Content)
	}
	assert.Equal(t, map[string]string{
		".vscode/settings.json": moduleTestSettingsFixed,
		".mage.yaml":            moduleTestMageYAMLFixed,
		"a.txt":                 "local prefix: github.com/bitcoinschema/go-bitcoin/v3\n",
		"b.txt":                 "import github.com/bitcoinschema/go-bitcoin/v3/internal/x\n",
	}, byPath)

	client.AssertExpectations(t)
}

// TestRepositorySyncExecuteKeepsFixedModulePath verifies end to end that a target
// already holding its real module path is up to date: the next sync neither
// reverts it nor fetches the target go.mod more than once across file and
// directory mappings.
func TestRepositorySyncExecuteKeepsFixedModulePath(t *testing.T) {
	sourceFiles := map[string]string{
		goModFile:               "module " + moduleTestSourceModule + "\n\ngo 1.26.0\n",
		".vscode/settings.json": moduleTestSettings,
		".mage.yaml":            moduleTestMageYAML,
	}

	ghClient := newTreeTestClient(t)
	ghClient.On("ListBranches", mock.Anything, moduleTestTargetRepo).Return([]gh.Branch{}, nil).Once()
	ghClient.On("GetGitTree", mock.Anything, moduleTestTargetRepo, defaultBranchRef, true).
		Return(&gh.GitTree{Tree: []gh.GitTreeNode{
			dirNode(".vscode"),
			blobNode(".vscode/settings.json", []byte(moduleTestSettingsFixed)),
			blobNode(".mage.yaml", []byte(moduleTestMageYAMLFixed)),
			blobNode(goModFile, []byte("module "+moduleTestTargetModule+"\n")),
		}}, nil).Once()
	expectTargetGoMod(ghClient, &gh.FileContent{Content: []byte("module " + moduleTestTargetModule + "\n")}, nil)
	// No other GetFile expectation: the tree proves both synced files already match.

	gitClient := &git.MockClient{}
	gitClient.Test(t)
	gitClient.On("Clone", mock.Anything, "https://github.com/"+moduleTestSourceRepo+".git", mock.Anything, mock.Anything).
		Return(nil).Run(func(args mock.Arguments) {
		writeModuleTestFiles(t, args.String(2), sourceFiles)
	}).Once()
	gitClient.On("Checkout", mock.Anything, mock.Anything, "abc123").Return(nil).Once()

	engine := &Engine{
		config:    &config.Config{Groups: []config.Group{{Defaults: config.DefaultConfig{BranchPrefix: "chore/sync-files"}}}},
		gh:        ghClient,
		git:       gitClient,
		transform: newModuleTestChain(),
		options:   DefaultOptions(),
		logger:    logrus.New(),
	}
	repoSync := &RepositorySync{
		engine: engine,
		target: config.TargetConfig{
			Repo:        moduleTestTargetRepo,
			Files:       []config.FileMapping{{Src: ".mage.yaml", Dest: ".mage.yaml"}},
			Directories: []config.DirectoryMapping{{Src: ".vscode", Dest: ".vscode", Transform: config.Transform{RepoName: true}}},
			Transform:   config.Transform{RepoName: true},
		},
		sourceState: &state.SourceState{Repo: moduleTestSourceRepo, Branch: "master", LatestCommit: "abc123"},
		logger:      logrus.NewEntry(logrus.New()),
	}

	require.NoError(t, repoSync.Execute(context.Background()))

	assert.Equal(t, targetTreeStats{TreeRequests: 1, RequestsAvoided: 2}, repoSync.targetTree.stats())
	ghClient.AssertExpectations(t)
	ghClient.AssertNumberOfCalls(t, "GetFile", 1)
	gitClient.AssertExpectations(t) // Nothing is committed
}
