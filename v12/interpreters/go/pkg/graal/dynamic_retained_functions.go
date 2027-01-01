package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Functions of loaded code are compiled again with each later unit, so that
// one calls the newest version of another. That needs the package's variables
// as well, which the units share. A struct that implements Error carries its
// method bodies in its class, which every unit makes anew: a later unit cannot
// take over a variable of that type. The functions beside such a variable stay
// those of the unit that declared it.
func (state *dynamicDeclarationState) keepFunctionsBesideUnsharedVariables(module *ast.Module) {
	variables := false
	functions := map[string]bool{}
	for _, node := range module.Body {
		switch declaration := node.(type) {
		case *ast.AssignmentExpression:
			for _, name := range globalPatternNames(declaration.Left) {
				if global, found := state.globals[name.Name]; found {
					variables = variables || holdsErrorStruct(global)
				}
			}
		case *ast.FunctionDefinition:
			functions[dynamicDeclarationKey(declaration)] = true
		}
	}
	if variables {
		state.declarations = slices.DeleteFunc(state.declarations, func(record dynamicDeclaration) bool { return functions[record.key] })
	}
}

func holdsErrorStruct(global dynamicGlobal) bool {
	for _, record := range saveDynamicNominals(map[string]dynamicGlobal{"": global}) {
		if record.Error {
			return true
		}
	}
	return false
}
