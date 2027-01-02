package driver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// listedImports are the names that a project's package.yml gives to the files
// of the project: its own, the library's and those of its dependencies. Any
// other first part of an import is an error (spec 13.3), also when the package
// is at hand because another dependency needs it.
type listedImports struct {
	root     string // the directory of package.yml
	manifest string // how a message calls the file
	all, dev map[string]bool
}

// listedImportsOf reads the package.yml that names the packages below dir, and
// returns nil where there is none.
func listedImportsOf(root rootInfo, entryRoot string) (*listedImports, error) {
	if root.kind == RootStdlib || isKernelRoot(root.rootDir, root.rootName) {
		return nil, nil
	}
	dir := filepath.Clean(root.rootDir)
	for !isPackageRoot(dir) {
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, nil
		}
		dir = parent
	}
	path := filepath.Join(dir, "package.yml")
	manifest, err := LoadManifest(path)
	if err != nil {
		return nil, err
	}
	listed := &listedImports{root: dir, manifest: "package.yml", all: map[string]bool{"able": true, "kernel": true}, dev: map[string]bool{}}
	if dir != entryRoot {
		listed.manifest = displayPath(path)
	}
	listed.all[sanitizeSegment(manifest.Name)] = true
	for name := range manifest.Dependencies {
		listed.all[sanitizeSegment(name)] = true
	}
	for name := range manifest.DevDependencies {
		if name = sanitizeSegment(name); !listed.all[name] {
			listed.all[name], listed.dev[name] = true, true
		}
	}
	return listed, nil
}

// displayPath is the shorter of a path and the way to it from here.
func displayPath(path string) string {
	if cwd, err := os.Getwd(); err == nil {
		if relative, err := filepath.Rel(cwd, path); err == nil && len(relative) < len(path) {
			return relative
		}
	}
	return path
}

type unlistedImport struct {
	name    string // of the package
	failure error
}

// unlisted finds the imports of a parsed file that its project does not list.
// An import that only tests may have is an error.
func (l *listedImports) unlisted(module *ast.Module, file string) ([]unlistedImport, error) {
	if l == nil {
		return nil, nil
	}
	test := isTestSource(l.root, file)
	var missing []unlistedImport
	var failure error
	check := func(node ast.Node, path []*ast.Identifier) {
		if len(path) == 0 || path[0] == nil || failure != nil {
			return
		}
		name := path[0].Name
		switch {
		case !l.all[name]:
			section := "dependencies"
			if test {
				section = "dev_dependencies"
			}
			missing = append(missing, unlistedImport{joinIdentifiers(path), importError(node, file, fmt.Sprintf("%s is not listed in %s; add it under %s", name, l.manifest, section))})
		case l.dev[name] && !test:
			failure = importError(node, file, fmt.Sprintf("%s is listed under dev_dependencies, which only tests may import (files under tests and *.test.able); list it under dependencies in %s to use it here", name, l.manifest))
		}
	}
	ast.Walk(module, func(node ast.Node) bool {
		switch stmt := node.(type) {
		case *ast.ImportStatement:
			if stmt != nil {
				check(stmt, stmt.PackagePath)
			}
		case *ast.ExportStatement:
			if stmt != nil && stmt.IsWildcard {
				check(stmt, stmt.PackagePath)
			}
		}
		return failure == nil
	})
	return missing, failure
}

func importError(node ast.Node, file, message string) error {
	span := node.Span()
	return &ParserDiagnosticError{Diagnostic: ParserDiagnostic{
		Severity: SeverityError,
		Message:  message,
		Location: DiagnosticLocation{Path: file, Line: span.Start.Line, Column: span.Start.Column, EndLine: span.End.Line, EndColumn: span.End.Column},
	}}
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
