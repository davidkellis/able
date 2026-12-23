package driver

import "fmt"

// PackageNotFoundError preserves the loader diagnostic while allowing runtime
// resolvers to distinguish an absent namespace from a broken package dependency.
type PackageNotFoundError struct {
	Package  string
	Importer string
}

func (e *PackageNotFoundError) Error() string {
	if e.Importer != "" {
		return fmt.Sprintf("loader: package %s imports unknown package %s", e.Importer, e.Package)
	}
	return fmt.Sprintf("loader: package %s not found", e.Package)
}
