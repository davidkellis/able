//go:build !(js && wasm)

package interpreter

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"able/interpreter-go/pkg/ast"
	goParser "able/interpreter-go/pkg/parser"
)

func parseSourceModule(path string) (*ast.Module, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read source %s: %w", path, err)
	}
	parser, err := goParser.NewModuleParser()
	if err != nil {
		return nil, fmt.Errorf("module parser init: %w", err)
	}
	defer parser.Close()
	module, err := parser.ParseModule(data)
	if err != nil {
		return nil, fmt.Errorf("parse module %s: %w", path, err)
	}
	return module, nil
}

// parseKernelSourceModule parses every kernel source file into one module,
// the entry file first, as the package loader does for a multi-file package.
func parseKernelSourceModule(root, entry string) (*ast.Module, error) {
	module, err := parseSourceModule(entry)
	if err != nil {
		return nil, err
	}
	paths, err := filepath.Glob(filepath.Join(root, "*.able"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	for _, path := range paths {
		if path == entry {
			continue
		}
		part, err := parseSourceModule(path)
		if err != nil {
			return nil, err
		}
		module.Imports = append(module.Imports, part.Imports...)
		module.Body = append(module.Body, part.Body...)
	}
	return module, nil
}
