package graal

import "able/interpreter-go/pkg/ast"

// The compatibility registry indexes substitutions by declaration parameter.
// General receiver patterns belong to the shared method target matcher.
func legacyOwnerParameters(target ast.TypeExpression, names []string) bool {
	if len(names) == 0 {
		return true
	}
	applied, ok := target.(*ast.GenericTypeExpression)
	if !ok || len(applied.Arguments) != len(names) {
		return false
	}
	for i, arg := range applied.Arguments {
		name, ok := typeNameOf(arg)
		if !ok || name != names[i] {
			return false
		}
	}
	return true
}
