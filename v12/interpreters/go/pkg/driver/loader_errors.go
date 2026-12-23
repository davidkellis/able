package driver

import (
	"fmt"
	"strings"
)

// PackageNotFoundError preserves the loader diagnostic while allowing runtime
// resolvers to distinguish an absent namespace from a broken package dependency.
type PackageNotFoundError struct {
	Package  string
	Importer string
	Place    string // file:line:column of the import, when known
}

func (e *PackageNotFoundError) Error() string {
	if e.Place != "" {
		return fmt.Sprintf("loader: %s package %s imports unknown package %s", e.Place, e.Importer, e.Package)
	}
	if e.Importer != "" {
		return fmt.Sprintf("loader: package %s imports unknown package %s", e.Importer, e.Package)
	}
	return fmt.Sprintf("loader: package %s not found", e.Package)
}

// importPlace finds the import of a package among a package's files.
func importPlace(files []*fileModule, name string) string {
	for _, file := range files {
		if file.ast == nil {
			continue
		}
		for _, statement := range file.ast.Imports {
			if statement == nil {
				continue
			}
			parts := make([]string, 0, len(statement.PackagePath))
			for _, part := range statement.PackagePath {
				parts = append(parts, part.Name)
			}
			if path := strings.Join(parts, "."); path == name || strings.HasSuffix(name, "."+path) {
				start := statement.Span().Start
				return fmt.Sprintf("%s:%d:%d", file.path, start.Line, start.Column)
			}
		}
	}
	return ""
}
