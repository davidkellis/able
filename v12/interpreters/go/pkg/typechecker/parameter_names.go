package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// repeatedParameterDiagnostics reports a name that two parameters bind.
func repeatedParameterDiagnostics(params []*ast.FunctionParameter) []Diagnostic {
	var diags []Diagnostic
	seen := map[string]struct{}{}
	for _, param := range params {
		if param == nil {
			continue
		}
		target, ok := param.Name.(ast.AssignmentTarget)
		if !ok {
			continue
		}
		names := map[string]struct{}{}
		collectAssignmentTargetIdentifiers(target, names)
		for name := range names {
			if _, repeated := seen[name]; repeated && name != "_" {
				diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: parameter '%s' is declared twice", name), Node: param})
			}
			seen[name] = struct{}{}
		}
	}
	return diags
}
