package driver

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
	"able/interpreter-go/pkg/shadow"
)

// ExpandDerivedImplementations supplies method bodies while all imported
// declarations are available, before the checker or a backend sees the AST.
func ExpandDerivedImplementations(program *Program) error {
	packages := PackageModules(program)
	// A derive names the kernel's interfaces, whatever the package calls its
	// own types.
	shadow.Mark(packages)
	for _, module := range packages {
		derive.ExpandConstructorTargets(module, packages)
	}
	for _, module := range packages {
		derive.FillImplementationTypes(module, packages)
	}
	for _, module := range program.Modules {
		if module != nil {
			if err := derive.ExpandPackage(module.AST, packages, module.NodeOrigins); err != nil {
				return err
			}
		}
	}
	return nil
}

// PackageModules gives the packages of a program by name.
func PackageModules(program *Program) map[string]*ast.Module {
	packages := make(map[string]*ast.Module, len(program.Modules))
	for _, module := range program.Modules {
		if module != nil {
			packages[module.Package] = module.AST
		}
	}
	return packages
}
