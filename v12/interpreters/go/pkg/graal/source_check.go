package graal

import (
	"fmt"
	"io"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

func jvmProgramChecker() *typechecker.ProgramChecker {
	checker := typechecker.NewProgramChecker()
	checker.HostTarget = ast.HostTargetJava
	return checker
}

// Checking uses its own AST. Checker inference must not rewrite the source
// subsequently lowered by either the static or dynamic compiler.
func checkCompilerSource(path, contextEntry, mode string, output io.Writer) error {
	_, err := checkCompilerProgram(path, contextEntry, mode, output)
	return err
}

// checkCompilerProgram checks the program and returns the checker's facts
// (empty when checking is off).
func checkCompilerProgram(path, contextEntry, mode string, output io.Writer) (typechecker.CheckResult, error) {
	if mode == "off" {
		return typechecker.CheckResult{}, nil
	}
	paths, err := moduleenv.EntrySearchPaths(contextEntry)
	if err != nil {
		return typechecker.CheckResult{}, err
	}
	loader, err := driver.NewLoader(paths)
	if err != nil {
		return typechecker.CheckResult{}, err
	}
	defer loader.Close()
	program, err := loader.LoadWithOptions(path, compilerLoadOptions())
	if err != nil {
		return typechecker.CheckResult{}, err
	}
	checkedPackages = map[string]string{}
	for _, module := range program.Modules {
		for _, file := range module.Files {
			checkedPackages[declarationPath(file)] = module.Package
		}
	}
	result, err := typechecker.CheckWithLibraryHints(jvmProgramChecker, program, func() (*driver.Program, error) {
		options := compilerLoadOptions()
		options.IncludeLibrary = true
		return loader.LoadWithOptions(path, options)
	})
	if err != nil {
		return typechecker.CheckResult{}, err
	}
	for _, diagnostic := range result.Diagnostics {
		checkerSpoke = true
		fmt.Fprintln(output, typechecker.DescribeModuleDiagnostic(diagnostic))
	}
	if mode == "strict" && typechecker.HasErrors(result.Diagnostics) {
		return result, fmt.Errorf("source checking failed with %d diagnostic(s)", len(result.Diagnostics))
	}
	return result, nil
}
