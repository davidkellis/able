package graal

import (
	"fmt"
	"io"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// Checking uses its own AST. Checker inference must not rewrite the source
// subsequently lowered by either the static or dynamic compiler.
func checkCompilerSource(path, contextEntry, mode string, output io.Writer) error {
	if mode == "off" {
		return nil
	}
	paths, err := moduleenv.EntrySearchPaths(contextEntry)
	if err != nil {
		return err
	}
	loader, err := driver.NewLoader(paths)
	if err != nil {
		return err
	}
	defer loader.Close()
	program, err := loader.LoadWithOptions(path, compilerLoadOptions())
	if err != nil {
		return err
	}
	result, err := typechecker.NewProgramChecker().Check(program)
	if err != nil {
		return err
	}
	for _, diagnostic := range result.Diagnostics {
		fmt.Fprintln(output, typechecker.DescribeModuleDiagnostic(diagnostic))
	}
	if mode == "strict" && typechecker.HasErrors(result.Diagnostics) {
		return fmt.Errorf("source checking failed with %d diagnostic(s)", len(result.Diagnostics))
	}
	return nil
}
