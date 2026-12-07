package transform

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSourceModule = "github.com/mrz1836/go-broadcast"

func TestGoModuleTransformerName(t *testing.T) {
	assert.Equal(t, "go-module-path-replacer", NewGoModuleTransformer().Name())
}

func TestGoModuleTransformerTransform(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		sourceModule string
		targetModule string
		want         string
	}{
		{
			name:         "case-only difference from the repository name",
			content:      `"formatting.local": "github.com/mrz1836/go-broadcast",`,
			sourceModule: testSourceModule,
			targetModule: "github.com/bitcoinschema/go-bitcoin",
			want:         `"formatting.local": "github.com/bitcoinschema/go-bitcoin",`,
		},
		{
			name:         "source and target differ only in case",
			content:      "module: github.com/mrz1836/go-broadcast",
			sourceModule: testSourceModule,
			targetModule: "github.com/MRZ1836/Go-Broadcast",
			want:         "module: github.com/MRZ1836/Go-Broadcast",
		},
		{
			name:         "target with a major version suffix",
			content:      `"formatting.local": "github.com/mrz1836/go-broadcast",`,
			sourceModule: testSourceModule,
			targetModule: "github.com/bitcoinschema/go-bitcoin/v3",
			want:         `"formatting.local": "github.com/bitcoinschema/go-bitcoin/v3",`,
		},
		{
			name:         "target module outside github.com",
			content:      `"formatting.local": "github.com/mrz1836/go-broadcast",`,
			sourceModule: testSourceModule,
			targetModule: "myservice",
			want:         `"formatting.local": "myservice",`,
		},
		{
			name:         "target module with a different repository name",
			content:      "  module: github.com/mrz1836/go-broadcast\n",
			sourceModule: testSourceModule,
			targetModule: "github.com/bsv-blockchain/broadcaster",
			want:         "  module: github.com/bsv-blockchain/broadcaster\n",
		},
		{
			name:         "source module with a major version suffix",
			content:      "github.com/mrz1836/go-broadcast/v2\ngithub.com/mrz1836/go-broadcast/v2/internal/x\ngithub.com/mrz1836/go-broadcast\n",
			sourceModule: testSourceModule + "/v2",
			targetModule: "github.com/bitcoinschema/go-bitcoin/v3",
			want:         "github.com/bitcoinschema/go-bitcoin/v3\ngithub.com/bitcoinschema/go-bitcoin/v3/internal/x\ngithub.com/mrz1836/go-broadcast\n",
		},
		{
			name:         "VS Code goimports local prefix",
			content:      "{\n    \"gopls\": {\n        \"formatting.local\": \"github.com/mrz1836/go-broadcast\",\n    }\n}\n",
			sourceModule: testSourceModule,
			targetModule: "github.com/bitcoinschema/go-bitcoin/v3",
			want:         "{\n    \"gopls\": {\n        \"formatting.local\": \"github.com/bitcoinschema/go-bitcoin/v3\",\n    }\n}\n",
		},
		{
			name:         "MAGE-X module setting",
			content:      "project:\n  name: go-broadcast\n  module: github.com/mrz1836/go-broadcast\n  main: ./cmd/go-broadcast/main.go\n",
			sourceModule: testSourceModule,
			targetModule: "github.com/bitcoinschema/go-bitcoin/v3",
			want:         "project:\n  name: go-broadcast\n  module: github.com/bitcoinschema/go-bitcoin/v3\n  main: ./cmd/go-broadcast/main.go\n",
		},
		{
			name:         "gci prefix section",
			content:      `"prefix(github.com/mrz1836/go-broadcast)"`,
			sourceModule: testSourceModule,
			targetModule: "github.com/bitcoinschema/go-bitcoin/v3",
			want:         `"prefix(github.com/bitcoinschema/go-bitcoin/v3)"`,
		},
		{
			name:         "repository URL is left alone",
			content:      "https://github.com/mrz1836/go-broadcast",
			sourceModule: testSourceModule,
			targetModule: "github.com/bitcoinschema/go-bitcoin/v3",
			want:         "https://github.com/mrz1836/go-broadcast",
		},
		{
			name:         "longer path ending in the module path is left alone",
			content:      "pkg.go.dev/github.com/mrz1836/go-broadcast example.github.com/mrz1836/go-broadcast",
			sourceModule: testSourceModule,
			targetModule: "github.com/bitcoinschema/go-bitcoin/v3",
			want:         "pkg.go.dev/github.com/mrz1836/go-broadcast example.github.com/mrz1836/go-broadcast",
		},
		{
			name:         "longer repository name is left alone",
			content:      "github.com/mrz1836/go-broadcast-extra github.com/mrz1836/go-broadcast.git github.com/mrz1836/go-broadcast_x",
			sourceModule: testSourceModule,
			targetModule: "github.com/bitcoinschema/go-bitcoin/v3",
			want:         "github.com/mrz1836/go-broadcast-extra github.com/mrz1836/go-broadcast.git github.com/mrz1836/go-broadcast_x",
		},
		{
			name:         "package path inside the module",
			content:      `import "github.com/mrz1836/go-broadcast/internal/x"`,
			sourceModule: testSourceModule,
			targetModule: "github.com/bitcoinschema/go-bitcoin/v3",
			want:         `import "github.com/bitcoinschema/go-bitcoin/v3/internal/x"`,
		},
		{
			name:         "every occurrence, including adjacent ones",
			content:      "github.com/mrz1836/go-broadcast,github.com/mrz1836/go-broadcast\n(github.com/mrz1836/go-broadcast)",
			sourceModule: testSourceModule,
			targetModule: "example.com/m",
			want:         "example.com/m,example.com/m\n(example.com/m)",
		},
		{
			name:         "occurrence after a rejected one",
			content:      "github.com/mrz1836/go-broadcast-extra github.com/mrz1836/go-broadcast",
			sourceModule: testSourceModule,
			targetModule: "example.com/m",
			want:         "github.com/mrz1836/go-broadcast-extra example.com/m",
		},
		{
			name:         "empty source module is a no-op",
			content:      "github.com/mrz1836/go-broadcast",
			sourceModule: "",
			targetModule: "github.com/bitcoinschema/go-bitcoin/v3",
			want:         "github.com/mrz1836/go-broadcast",
		},
		{
			name:         "empty target module is a no-op",
			content:      "github.com/mrz1836/go-broadcast",
			sourceModule: testSourceModule,
			targetModule: "",
			want:         "github.com/mrz1836/go-broadcast",
		},
		{
			name:         "identical modules are a no-op",
			content:      "github.com/mrz1836/go-broadcast",
			sourceModule: testSourceModule,
			targetModule: testSourceModule,
			want:         "github.com/mrz1836/go-broadcast",
		},
		{
			name:         "content without the module path is unchanged",
			content:      "nothing to see here",
			sourceModule: testSourceModule,
			targetModule: "github.com/bitcoinschema/go-bitcoin/v3",
			want:         "nothing to see here",
		},
		{
			name:         "replacement metacharacters in the target are literal",
			content:      `"formatting.local": "github.com/mrz1836/go-broadcast",`,
			sourceModule: testSourceModule,
			targetModule: `example.com/$1/${1}/$$/\1`,
			want:         `"formatting.local": "example.com/$1/${1}/$$/\1",`,
		},
		{
			name:         "source module without a domain is a no-op",
			content:      "myservice uses the myservice module",
			sourceModule: "myservice",
			targetModule: "example.com/acme/myservice",
			want:         "myservice uses the myservice module",
		},
		{
			name:         "source module with a dot only after the first element is a no-op",
			content:      "local/pkg.v1 is local",
			sourceModule: "local/pkg.v1",
			targetModule: "example.com/m",
			want:         "local/pkg.v1 is local",
		},
		{
			name:         "regex metacharacters in the source are literal",
			content:      "example.com/a+b example.com/aab",
			sourceModule: "example.com/a+b",
			targetModule: "example.com/c",
			want:         "example.com/c example.com/aab",
		},
	}

	transformer := NewGoModuleTransformer()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := Context{
				SourceRepo:       "mrz1836/go-broadcast",
				TargetRepo:       "BitcoinSchema/go-bitcoin",
				FilePath:         ".vscode/settings.json",
				SourceModulePath: tt.sourceModule,
				TargetModulePath: tt.targetModule,
			}

			got, err := transformer.Transform([]byte(tt.content), ctx)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))
		})
	}
}

// TestGoModuleTransformerBeforeRepoTransformer verifies the chain order the sync
// uses: the module path takes the target's go.mod value, while URLs still take
// the target's configured Org/Repo from the repository name transformer.
func TestGoModuleTransformerBeforeRepoTransformer(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		content  string
		want     string
	}{
		{
			name:     "VS Code settings",
			filePath: ".vscode/settings.json",
			content:  `{"formatting.local": "github.com/mrz1836/go-broadcast", "url": "https://github.com/mrz1836/go-broadcast"}`,
			want:     `{"formatting.local": "github.com/bitcoinschema/go-bitcoin/v3", "url": "https://github.com/BitcoinSchema/go-bitcoin"}`,
		},
		{
			name:     "MAGE-X config",
			filePath: ".mage.yaml",
			content:  "project:\n  name: go-broadcast\n  module: github.com/mrz1836/go-broadcast\n",
			want:     "project:\n  name: go-bitcoin\n  module: github.com/bitcoinschema/go-bitcoin/v3\n",
		},
	}

	chain := NewChain(nil).
		Add(NewGoModuleTransformer()).
		Add(NewRepoTransformer())

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := Context{
				SourceRepo:       "mrz1836/go-broadcast",
				TargetRepo:       "BitcoinSchema/go-bitcoin",
				FilePath:         tt.filePath,
				SourceModulePath: testSourceModule,
				TargetModulePath: "github.com/bitcoinschema/go-bitcoin/v3",
			}

			got, err := chain.Transform(t.Context(), []byte(tt.content), ctx)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))
		})
	}
}

func TestModulePath(t *testing.T) {
	tests := []struct {
		name  string
		goMod string
		want  string
	}{
		{
			name:  "plain module directive",
			goMod: "module github.com/mrz1836/go-broadcast\n\ngo 1.26.0\n",
			want:  "github.com/mrz1836/go-broadcast",
		},
		{
			name:  "major version suffix",
			goMod: "module github.com/bitcoinschema/go-bitcoin/v3\n",
			want:  "github.com/bitcoinschema/go-bitcoin/v3",
		},
		{
			name:  "path without a domain",
			goMod: "module myservice\n\ngo 1.24\n",
			want:  "myservice",
		},
		{
			name:  "comment lines before the directive",
			goMod: "// Package comment.\n// module example.com/commented\n\nmodule example.com/real\n",
			want:  "example.com/real",
		},
		{
			name:  "deprecation comment after the directive",
			goMod: "module example.com/m // Deprecated: use example.com/n\n",
			want:  "example.com/m",
		},
		{
			name:  "double-quoted path",
			goMod: "module \"example.com/quoted\"\n",
			want:  "example.com/quoted",
		},
		{
			name:  "double-quoted path with a comment",
			goMod: "module \"example.com/quoted\" // comment\n",
			want:  "example.com/quoted",
		},
		{
			name:  "back-quoted path",
			goMod: "module `example.com/raw`\n",
			want:  "example.com/raw",
		},
		{
			name:  "tab separator, indentation, and CRLF line endings",
			goMod: "\r\n  module\texample.com/tabbed\r\ngo 1.22\r\n",
			want:  "example.com/tabbed",
		},
		{
			name:  "no trailing newline",
			goMod: "module example.com/m",
			want:  "example.com/m",
		},
		{
			name:  "first module directive wins",
			goMod: "module example.com/first\nmodule example.com/second\n",
			want:  "example.com/first",
		},
		{
			name:  "missing module line",
			goMod: "go 1.22\n\nrequire example.com/dep v1.0.0\n",
			want:  "",
		},
		{
			name:  "only a commented-out module line",
			goMod: "// module example.com/m\n",
			want:  "",
		},
		{
			name:  "empty file",
			goMod: "",
			want:  "",
		},
		{
			name:  "module keyword without a path",
			goMod: "module\nmodule   // nothing\n",
			want:  "",
		},
		{
			name:  "longer word starting with module",
			goMod: "modules example.com/m\nmodulex\n",
			want:  "",
		},
		{
			name:  "malformed quoted path",
			goMod: "module \"example.com/m\n",
			want:  "",
		},
		{
			name:  "extra tokens after the path",
			goMod: "module example.com/m extra\n",
			want:  "",
		},
		{
			name:  "block form is not read",
			goMod: "module (\n\texample.com/m\n)\n",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ModulePath([]byte(tt.goMod)))
		})
	}
}
