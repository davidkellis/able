package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// nameWildcardParameters gives each `_` parameter (`{ a, _ => a }`,
// `fn(_: i32) -> i32`) a fresh local name no source can spell, so parameter
// lowering sees only plain names. The value is still never bound by name.
func nameWildcardParameters(module *ast.Module) {
	serial := 0
	fresh := func() *ast.Identifier {
		serial++
		return ast.ID(fmt.Sprintf("$wildcard_%d", serial))
	}
	ast.Walk(module, func(node ast.Node) bool {
		param, ok := node.(*ast.FunctionParameter)
		if !ok || param == nil {
			return true
		}
		switch name := param.Name.(type) {
		case *ast.WildcardPattern:
			param.Name = fresh()
		case *ast.TypedPattern:
			if _, wild := name.Pattern.(*ast.WildcardPattern); wild {
				name.Pattern = fresh()
			}
		}
		return true
	})
}
