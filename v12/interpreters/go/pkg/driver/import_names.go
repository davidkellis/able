package driver

import (
	"fmt"
	"maps"
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// ImportedRoot is what the first part of an import means in one project.
type ImportedRoot struct {
	Name string // the name the packages of that root are loaded under
	// TestsOnly marks a dev dependency: only test files may import it.
	TestsOnly bool
}

// importNames turns the first part of an import, as the files of one root
// write it, into the name that root's packages are loaded under (spec 13.3).
// A dependency goes by its key in package.yml, so two projects can name one
// package differently, and a package can have another name than in its own
// files.
type importNames struct {
	rootDir string
	roots   map[string]ImportedRoot
}

// newImportNames returns nil for a root whose imports mean what they say.
func newImportNames(rootDir, ownName, loadedName string, imports map[string]ImportedRoot) *importNames {
	if ownName == loadedName && len(imports) == 0 {
		return nil
	}
	roots := maps.Clone(imports)
	if roots == nil {
		roots = map[string]ImportedRoot{}
	}
	roots[ownName] = ImportedRoot{Name: loadedName}
	return &importNames{rootDir: rootDir, roots: roots}
}

// resolve rewrites the import statements of a parsed file.
func (n *importNames) resolve(module *ast.Module, file string) error {
	if n == nil {
		return nil
	}
	var failure error
	test := isTestSource(n.rootDir, file)
	rename := func(node ast.Node, path []*ast.Identifier) (bound string) {
		if len(path) == 0 || path[0] == nil || failure != nil {
			return ""
		}
		root, ok := n.roots[path[0].Name]
		if !ok {
			return ""
		}
		if root.TestsOnly && !test {
			span := node.Span()
			failure = &ParserDiagnosticError{Diagnostic: ParserDiagnostic{
				Severity: SeverityError,
				Message:  fmt.Sprintf("%s is listed under dev_dependencies, which only tests may import (files under tests and *.test.able); list it under dependencies in package.yml to use it here", path[0].Name),
				Location: DiagnosticLocation{Path: file, Line: span.Start.Line, Column: span.Start.Column, EndLine: span.End.Line, EndColumn: span.End.Column},
			}}
			return ""
		}
		if root.Name == path[0].Name {
			return ""
		}
		written := path[0].Name
		path[0].Name = root.Name
		if len(path) == 1 {
			return written
		}
		return ""
	}
	// `import forms` binds the name that stands there.
	bind := func(alias *ast.Identifier, wildcard bool, selectors []*ast.ImportSelector, name string) *ast.Identifier {
		if name == "" || alias != nil || wildcard || len(selectors) != 0 {
			return alias
		}
		return ast.NewIdentifier(name)
	}
	ast.Walk(module, func(node ast.Node) bool {
		switch stmt := node.(type) {
		case *ast.ImportStatement:
			if stmt != nil {
				stmt.Alias = bind(stmt.Alias, stmt.IsWildcard, stmt.Selectors, rename(stmt, stmt.PackagePath))
			}
		case *ast.DynImportStatement:
			if stmt != nil {
				stmt.Alias = bind(stmt.Alias, stmt.IsWildcard, stmt.Selectors, rename(stmt, stmt.PackagePath))
			}
		case *ast.ExportStatement:
			if stmt != nil {
				rename(stmt, stmt.PackagePath)
			}
		}
		return failure == nil
	})
	return failure
}

// isTestSource reports a file that may use the dev dependencies of the
// project in rootDir: a test module, or any file under its tests directory.
func isTestSource(rootDir, file string) bool {
	if isTestModulePath(file) {
		return true
	}
	rel, err := filepath.Rel(rootDir, file)
	return err == nil && strings.HasPrefix(filepath.ToSlash(rel), "tests/")
}

// resolveSearchRoot finds the root a search path names and the names of its
// packages and imports.
func resolveSearchRoot(path SearchPath) (rootInfo, error) {
	dir, own, err := discoverRootForPath(path.Path)
	if err != nil {
		return rootInfo{}, err
	}
	name := own
	if path.Name != "" {
		name = path.Name
	}
	kind, source := determineSearchRootMetadata(path, dir, name)
	return rootInfo{rootDir: dir, rootName: name, kind: kind, stdlibSource: source, project: path.Project && isPackageRoot(dir), names: newImportNames(dir, own, name, path.Imports)}, nil
}

// importNamesOf returns what the imports of the project in dir mean, which its
// search path says.
func importNamesOf(dir, name string, searchPaths []SearchPath) *importNames {
	for _, path := range searchPaths {
		if path.Name == "" && len(path.Imports) != 0 && filepath.Clean(path.Path) == filepath.Clean(dir) {
			return newImportNames(dir, name, name, path.Imports)
		}
	}
	return nil
}

// coveredRoot reports whether the packages of a root are already those of a
// root that was seen: of an overlapping directory, or of the same library
// reached by another path (`kernel` and `kernel/src`). A library inside a
// user's directory is a root of its own, and so is a project inside another.
func coveredRoot(seen map[string]rootInfo, root rootInfo) bool {
	clean := filepath.Clean(root.rootDir)
	for dir, previous := range seen {
		if dir == clean || isSourceDirectoryOf(dir, clean) || isSourceDirectoryOf(clean, dir) {
			return true
		}
		if root.project && isPackageRoot(dir) {
			continue
		}
		if pathsOverlap(dir, clean) && (root.kind != RootStdlib || previous.kind == RootStdlib) {
			return true
		}
	}
	return false
}

// MergeSearchPaths appends the search paths that are not in paths yet. A
// dependency's path, which says what the package is called, replaces a plain
// one for the same directory.
func MergeSearchPaths(paths, more []SearchPath) []SearchPath {
	index := make(map[string]int, len(paths))
	for i, path := range paths {
		index[filepath.Clean(path.Path)] = i
	}
	for _, path := range more {
		clean := filepath.Clean(path.Path)
		at, known := index[clean]
		switch {
		case !known:
			index[clean] = len(paths)
			paths = append(paths, path)
		case path.Name != "" && paths[at].Name == "":
			paths[at] = path
		}
	}
	return paths
}
