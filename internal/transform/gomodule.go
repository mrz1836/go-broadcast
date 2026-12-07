package transform

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// goModuleTransformer rewrites the source repository's Go module path to the
// target repository's Go module path.
//
// The repository name transformer maps "org/repo" to the target's configured
// "Org/Repo", which is right for URLs but not for Go module paths: a module path
// can differ from github.com/<Org>/<Repo> in case, by a /vN suffix, or entirely.
// Tools such as goimports -local match module paths as case-sensitive prefixes,
// so a module path that is only right up to case is still wrong.
type goModuleTransformer struct {
	cache *RegexCache
}

// NewGoModuleTransformer creates a transformer that replaces the source Go module
// path with the target Go module path.
//
// The transformer reads both paths from Context.SourceModulePath and
// Context.TargetModulePath and does nothing unless both are set and differ and
// the source path begins with a domain (see isDomainModulePath).
// It must run before the repository name transformer, which would otherwise
// rewrite the source module path to github.com/<Org>/<Repo> first.
func NewGoModuleTransformer() Transformer {
	return &goModuleTransformer{
		cache: getDefaultCache(),
	}
}

// Name returns the name of this transformer
func (g *goModuleTransformer) Name() string {
	return "go-module-path-replacer"
}

// Transform replaces every whole-token occurrence of the source module path with
// the target module path.
//
// An occurrence counts only when it is not preceded by any of [A-Za-z0-9._/-],
// so URLs such as https://github.com/org/repo and longer paths are left alone,
// and not followed by any of [A-Za-z0-9._-], so github.com/org/repo-extra is left
// alone. A following "/" is allowed because github.com/org/repo/internal/x is an
// import path inside the module.
//
// Parameters:
// - content: The file content to transform
// - ctx: Transform context; only SourceModulePath and TargetModulePath are used
//
// Returns:
// - The content with each occurrence replaced, or content itself when nothing matches
// - An error only if the match pattern cannot be compiled
func (g *goModuleTransformer) Transform(content []byte, ctx Context) ([]byte, error) {
	source, target := ctx.SourceModulePath, ctx.TargetModulePath
	if source == "" || target == "" || source == target || !utf8.ValidString(source) || !isDomainModulePath(source) {
		return content, nil
	}

	// RE2 has no lookaround, so the pattern consumes the preceding character to
	// check the leading boundary, and the trailing boundary is checked below.
	// Leaving the following character unconsumed lets it serve as the leading
	// boundary of an adjacent occurrence, as in "a/b,a/b".
	re, err := g.cache.CompileRegex(`(?:^|[^A-Za-z0-9._/-])(` + regexp.QuoteMeta(source) + `)`)
	if err != nil {
		return content, fmt.Errorf("failed to compile module path pattern: %w", err)
	}

	matches := re.FindAllSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content, nil
	}

	// The target path is copied literally rather than expanded as a regexp
	// replacement template, so a "$" in it needs no escaping.
	var result []byte
	last := 0
	for _, m := range matches {
		start, end := m[2], m[3]
		if end < len(content) && isModulePathTrailingByte(content[end]) {
			continue
		}
		result = append(result, content[last:start]...)
		result = append(result, target...)
		last = end
	}
	if result == nil {
		return content, nil
	}

	return append(result, content[last:]...), nil
}

// isDomainModulePath reports whether the first element of path contains a dot,
// as in github.com/org/repo. A module path without one, such as "myservice", can be
// an ordinary word, so it is never searched for in content.
func isDomainModulePath(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return strings.Contains(first, ".")
}

// isModulePathTrailingByte reports whether b continues a module path element, so
// that a module path followed by b is part of a longer name. "/" is not included:
// a module path followed by "/" is a package path inside that module.
func isModulePathTrailingByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' ||
		b == '.' || b == '_' || b == '-'
}

// ModulePath returns the module path declared by the module directive of a go.mod
// file, or "" when there is none.
//
// It handles comments, tabs, and quoted ("..." or `...`) module paths. Anything
// else it cannot read with certainty, such as a module directive in block form
// or extra tokens after the path, yields "" rather than a guess.
//
// Parameters:
// - goMod: The raw contents of a go.mod file
//
// Returns:
// - The module path, or "" when the file declares none or it cannot be read
//
// Notes:
// - This mirrors golang.org/x/mod/modfile.ModulePath without adding that module as a dependency
func ModulePath(goMod []byte) string {
	for len(goMod) > 0 {
		line := goMod
		goMod = nil
		if i := bytes.IndexByte(line, '\n'); i >= 0 {
			line, goMod = line[:i], line[i+1:]
		}
		// Module paths cannot contain "//", so everything after it is a comment.
		if i := bytes.Index(line, []byte("//")); i >= 0 {
			line = line[:i]
		}
		line = bytes.TrimSpace(line)

		rest, found := bytes.CutPrefix(line, []byte("module"))
		if !found {
			continue
		}
		trimmed := bytes.TrimSpace(rest)
		if len(trimmed) == len(rest) || len(trimmed) == 0 {
			// "modulex" is a different word, and "module" alone names nothing.
			continue
		}

		return parseModulePathToken(trimmed)
	}

	return ""
}

// parseModulePathToken returns the module path in token, the trimmed remainder
// of a module directive, or "" when token is not exactly one well-formed path.
func parseModulePathToken(token []byte) string {
	if token[0] == '"' || token[0] == '`' {
		path, err := strconv.Unquote(string(token))
		if err != nil {
			return ""
		}
		return path
	}

	// "(" opens a block, and whitespace means extra tokens; neither is a path.
	if token[0] == '(' || bytes.IndexFunc(token, unicode.IsSpace) >= 0 {
		return ""
	}

	return string(token)
}
