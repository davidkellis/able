package testcli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ExitEmptySelection is `able test`'s status when filters exclude every test.
const ExitEmptySelection = 3

// EmptySelectionMessage reports it.
const EmptySelectionMessage = "able test: no tests match the filters"

// Selective reports whether any filter narrows the tests to run.
func (f Filters) Selective() bool {
	return len(f.IncludePaths)+len(f.ExcludePaths)+len(f.IncludeNames)+len(f.ExcludeNames)+len(f.IncludeTags)+len(f.ExcludeTags) > 0
}

// DisplayPath spells an absolute path the way test files are reported:
// relative to the working directory when below it, with forward slashes.
func DisplayPath(path string) string {
	if cwd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(cwd, path); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			path = rel
		}
	}
	return filepath.ToSlash(path)
}

// SelectFiles applies the path filters, each a test file or a directory, to
// the test files found. It returns the filters with their paths spelled as
// DisplayPath spells files.
func SelectFiles(files []string, filters Filters) ([]string, Filters, error) {
	include, err := absolutePaths("--path", filters.IncludePaths)
	if err != nil {
		return nil, filters, err
	}
	exclude, err := absolutePaths("--exclude-path", filters.ExcludePaths)
	if err != nil {
		return nil, filters, err
	}
	var selected []string
	for _, file := range files {
		if (len(include) == 0 || withinAny(file, include)) && !withinAny(file, exclude) {
			selected = append(selected, file)
		}
	}
	filters.IncludePaths, filters.ExcludePaths = displayPaths(include), displayPaths(exclude)
	return selected, filters, nil
}

func absolutePaths(flag string, paths []string) ([]string, error) {
	var resolved []string
	for _, path := range paths {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", flag, path, err)
		}
		if _, err := os.Stat(abs); err != nil {
			return nil, fmt.Errorf("%s %s: no such test file or directory", flag, path)
		}
		resolved = append(resolved, abs)
	}
	return resolved, nil
}

func displayPaths(paths []string) []string {
	shown := []string{}
	for _, path := range paths {
		shown = append(shown, DisplayPath(path))
	}
	return shown
}

func withinAny(file string, roots []string) bool {
	for _, root := range roots {
		if rel, err := filepath.Rel(root, file); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
