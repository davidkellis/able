package driver

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// PackageNotFoundError preserves the loader diagnostic while allowing runtime
// resolvers to distinguish an absent namespace from a broken package dependency.
type PackageNotFoundError struct {
	Package  string
	Importer string
	Location DiagnosticLocation // of the import, when known
	Similar  []string           // packages that may have been meant
}

func (e *PackageNotFoundError) Error() string {
	if e.Importer != "" {
		message := fmt.Sprintf("loader: %spackage %s imports unknown package %s", locationPrefix(e.Location), e.Importer, e.Package)
		if len(e.Similar) != 0 {
			message += "; did you mean " + strings.Join(e.Similar, ", ") + "?"
		}
		return message
	}
	return fmt.Sprintf("loader: package %s not found", e.Package)
}

func locationPrefix(location DiagnosticLocation) string {
	if text := formatDiagnosticLocation(location); text != "" {
		return text + " "
	}
	return ""
}

// importLocation finds the import or wildcard export that names dep.
func importLocation(mod *Module, dep string) DiagnosticLocation {
	var found ast.Node
	ast.Walk(mod.AST, func(node ast.Node) bool {
		var path []*ast.Identifier
		switch stmt := node.(type) {
		case *ast.ImportStatement:
			path = stmt.PackagePath
		case *ast.ExportStatement:
			path = stmt.PackagePath
		}
		if found == nil && len(path) != 0 && joinIdentifiers(path) == dep {
			found = node
		}
		return found == nil
	})
	if found == nil {
		return DiagnosticLocation{}
	}
	span := found.Span()
	return DiagnosticLocation{Path: mod.NodeOrigins[found], Line: span.Start.Line, Column: span.Start.Column}
}

// importCycleError reports the packages of a cycle in importing order; chain
// ends with the package that was already being loaded.
func importCycleError(chain []string, loaded map[string]*Module) error {
	last := chain[len(chain)-1]
	for i, name := range chain {
		if name == last {
			chain = chain[i:]
			break
		}
	}
	location := DiagnosticLocation{}
	if mod := loaded[chain[len(chain)-2]]; mod != nil {
		location = importLocation(mod, last)
	}
	return fmt.Errorf("loader: %simport cycle: %s", locationPrefix(location), strings.Join(chain, " -> "))
}
