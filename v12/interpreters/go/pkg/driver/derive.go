package driver

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
)

// ExpandDerivedImplementations supplies method bodies while all imported
// declarations are available, before the checker or a backend sees the AST.
func ExpandDerivedImplementations(program *Program) error {
	packages := make(map[string]*ast.Module, len(program.Modules))
	for _, module := range program.Modules {
		if module != nil {
			packages[module.Package] = module.AST
		}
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
