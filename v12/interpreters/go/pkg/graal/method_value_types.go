package graal

import "able/interpreter-go/pkg/ast"

// These are signature views only. The method body and its lexical binders are
// always specialized by bindMethodTarget from the original declaration.
func methodValueType(expr ast.TypeExpression, names map[string]ast.TypeExpression) ast.TypeExpression {
	switch n := expr.(type) {
	case *ast.SimpleTypeExpression:
		if n == nil || n.Name == nil {
			return expr
		}
		if replacement := names[n.Name.Name]; replacement != nil {
			return replacement
		}
	case *ast.GenericTypeExpression:
		copy := *n
		copy.Base = methodValueType(n.Base, names)
		copy.Arguments = methodValueTypes(n.Arguments, names)
		return &copy
	case *ast.FunctionTypeExpression:
		copy := *n
		copy.ParamTypes = methodValueTypes(n.ParamTypes, names)
		copy.ReturnType = methodValueType(n.ReturnType, names)
		return &copy
	case *ast.NullableTypeExpression:
		copy := *n
		copy.InnerType = methodValueType(n.InnerType, names)
		return &copy
	case *ast.ResultTypeExpression:
		copy := *n
		copy.InnerType = methodValueType(n.InnerType, names)
		return &copy
	case *ast.UnionTypeExpression:
		copy := *n
		copy.Members = methodValueTypes(n.Members, names)
		return &copy
	}
	return expr
}

func methodValueTypes(exprs []ast.TypeExpression, names map[string]ast.TypeExpression) []ast.TypeExpression {
	result := make([]ast.TypeExpression, len(exprs))
	for i, expr := range exprs {
		result[i] = methodValueType(expr, names)
	}
	return result
}

func methodValueConstraints(constraints []*ast.InterfaceConstraint, names map[string]ast.TypeExpression) []*ast.InterfaceConstraint {
	result := make([]*ast.InterfaceConstraint, len(constraints))
	for i, constraint := range constraints {
		if constraint == nil {
			continue
		}
		copy := *constraint
		copy.InterfaceType = methodValueType(constraint.InterfaceType, names)
		result[i] = &copy
	}
	return result
}
