package programlower

import (
	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

// uniqueProgramLocalFunctions provides a descriptive-name fallback only when
// a package contains exactly one top-level declaration with that name.
// Overloads must arrive through the typechecker's exact callable selection.
func uniqueProgramLocalFunctions(
	program *semanticabi.ProgramImage,
	functionIDs map[*ast.FunctionDefinition]uint32,
	functionModules map[*ast.FunctionDefinition]*driver.Module,
) map[string]map[string]*ast.FunctionDefinition {
	locals := make(map[string]map[string]*ast.FunctionDefinition)
	counts := make(map[string]map[string]int)
	for function, module := range functionModules {
		if locals[module.Package] == nil {
			locals[module.Package] = make(map[string]*ast.FunctionDefinition)
			counts[module.Package] = make(map[string]int)
		}
		node := functionIDs[function]
		if program.Strings[program.Functions[node].QualifiedName] != function.ID.Name {
			continue
		}
		name := function.ID.Name
		counts[module.Package][name]++
		if counts[module.Package][name] == 1 {
			locals[module.Package][name] = function
		} else {
			delete(locals[module.Package], name)
		}
	}
	return locals
}
