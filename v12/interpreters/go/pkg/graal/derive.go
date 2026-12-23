package graal

import (
	"errors"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// A derive has to prove its field obligations even in dynamic source or with
// the optional source checker disabled. Check a separate AST so the checker's
// type inference cannot change what the compiler lowers.
func checkSourceDerives(path string, searchPaths []driver.SearchPath, program *driver.Program) error {
	if !programHasDerives(program) {
		return nil
	}
	if checkedLaterUse.program != nil {
		return deriveFailure(*checkedLaterUse.program)
	}
	loader, err := driver.NewLoader(searchPaths)
	if err != nil {
		return err
	}
	defer loader.Close()
	checkingProgram, err := loader.LoadWithOptions(path, compilerLoadOptions())
	if err != nil {
		return err
	}
	result, err := typechecker.NewProgramChecker().Check(checkingProgram)
	if err != nil {
		return err
	}
	return deriveFailure(result)
}

func deriveFailure(result typechecker.CheckResult) error {
	for _, diagnostic := range result.Diagnostics {
		if declaration, ok := diagnostic.Diagnostic.Node.(*ast.ImplementationDefinition); ok && declaration.Derived {
			return errors.New(typechecker.DescribeModuleDiagnostic(diagnostic))
		}
	}
	return nil
}

func programHasDerives(program *driver.Program) bool {
	for _, module := range program.Modules {
		if module == nil || module.AST == nil {
			continue
		}
		for _, statement := range module.AST.Body {
			if declaration, ok := statement.(*ast.ImplementationDefinition); ok && declaration.Derived {
				return true
			}
		}
	}
	return false
}

// expandDerives fills the derives of a single source file.
func expandDerives(filename string, module *ast.Module) error {
	origins := map[ast.Node]string{}
	for _, statement := range module.Body {
		origins[statement] = filename
	}
	return derive.Expand(module, nil, origins)
}
