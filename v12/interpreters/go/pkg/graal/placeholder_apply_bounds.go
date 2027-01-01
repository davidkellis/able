package graal

import "able/interpreter-go/pkg/ast"

// appliedParameters writes a parameter `f: F` with the bound `F: Apply A R` as
// the function type `A -> R`: its argument expects a function too, so it
// bounds a placeholder (`twice(@ + 1, 3)`, spec 7.6.3).
func appliedParameters(params []*ast.FunctionParameter, generics []*ast.GenericParameter, where []*ast.WhereClauseConstraint) []*ast.FunctionParameter {
	applied := map[string]*ast.FunctionTypeExpression{}
	note := func(name string, constraints []*ast.InterfaceConstraint) {
		for _, constraint := range constraints {
			if constraint == nil {
				continue
			}
			bound, ok := constraint.InterfaceType.(*ast.GenericTypeExpression)
			if !ok || len(bound.Arguments) != 2 {
				continue
			}
			if base, _ := typeNameOf(bound.Base); base == applyProtocol {
				applied[name] = ast.NewFunctionTypeExpression(bound.Arguments[:1], bound.Arguments[1])
			}
		}
	}
	for _, generic := range generics {
		if generic != nil && generic.Name != nil {
			note(generic.Name.Name, generic.Constraints)
		}
	}
	for _, clause := range where {
		if clause != nil {
			if name, ok := typeNameOf(clause.TypeParam); ok {
				note(name, clause.Constraints)
			}
		}
	}
	if len(applied) == 0 {
		return params
	}
	written := make([]*ast.FunctionParameter, len(params))
	for i, param := range params {
		written[i] = param
		if param == nil {
			continue
		}
		if name, ok := typeNameOf(param.ParamType); ok && applied[name] != nil {
			written[i] = ast.NewFunctionParameter(param.Name, applied[name])
		}
	}
	return written
}
