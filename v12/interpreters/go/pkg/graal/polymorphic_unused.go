package graal

import "able/interpreter-go/pkg/ast"

// A universally accepted, unread parameter needs no concrete representation.
// Repeated binders, constraints, type uses and contextual literals keep their
// ordinary specialization and caller-side checks.
func unusedPolymorphicParameters(fn *ast.FunctionDefinition) []int {
	if fn == nil || fn.ReturnType == nil || len(fn.WhereClause) != 0 {
		return nil
	}
	generic := map[string]bool{}
	for _, param := range fn.GenericParams {
		if param == nil || param.Name == nil || len(param.Constraints) != 0 {
			return nil
		}
		generic[param.Name.Name] = true
	}
	used, occurrences := map[string]bool{}, map[string]int{}
	visit := func(node ast.Node) bool {
		if id, ok := node.(*ast.Identifier); ok {
			used[id.Name] = true
		}
		return true
	}
	if fn.Body != nil {
		ast.Walk(fn.Body, visit)
	}
	if fn.ReturnType != nil {
		ast.Walk(fn.ReturnType, visit)
	}
	for _, param := range fn.Params {
		if param == nil {
			return nil
		}
		if typ := paramTypeExpr(param); typ != nil {
			ast.Walk(typ, func(node ast.Node) bool {
				if id, ok := node.(*ast.Identifier); ok && generic[id.Name] {
					occurrences[id.Name]++
				}
				return true
			})
		}
	}
	var erased []int
	for index, param := range fn.Params {
		name, err := paramIdent(param)
		typ, plain := paramTypeExpr(param).(*ast.SimpleTypeExpression)
		if err == nil && plain && typ.Name != nil && generic[typ.Name.Name] && occurrences[typ.Name.Name] == 1 && !used[typ.Name.Name] && !used[name] {
			erased = append(erased, index)
		}
	}
	return erased
}

func applyUnusedPolymorphicParameters(request *dynamicGenericRequest, fn *ast.FunctionDefinition) {
	if len(request.Types) != 0 {
		return
	}
	for _, literal := range request.Literals {
		if literal != "" {
			return
		}
	}
	for _, index := range unusedPolymorphicParameters(fn) {
		if position := index + 1; position < len(request.Args) {
			request.Args[position] = describeDynamicGlobalType(fieldValueType())
		}
	}
}
