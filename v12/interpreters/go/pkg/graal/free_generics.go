package graal

import (
	"able/interpreter-go/pkg/ast"
)

func inferFreeGenerics(fn *ast.FunctionDefinition, bound []string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) {
	if fn == nil {
		return
	}
	defer settleFunctionConstructors(fn, ifaces)
	known := map[string]bool{}
	for _, name := range bound {
		known[name] = true
	}
	for _, param := range fn.GenericParams {
		if param != nil && param.Name != nil {
			known[param.Name.Name] = true
		}
	}
	var visit func(ast.TypeExpression)
	visit = func(t ast.TypeExpression) {
		switch n := t.(type) {
		case *ast.SimpleTypeExpression:
			if n == nil || n.Name == nil || known[n.Name.Name] || !ast.IsTypeParameterName(n.Name.Name) || knownTypeName(n.Name.Name, structs, ifaces) {
				return
			}
			known[n.Name.Name] = true
			fn.GenericParams = append(fn.GenericParams, ast.NewGenericParameter(ast.NewIdentifier(n.Name.Name), nil))
		case *ast.GenericTypeExpression:
			if n == nil {
				return
			}
			visit(n.Base)
			for _, arg := range n.Arguments {
				visit(arg)
			}
		case *ast.FunctionTypeExpression:
			if n == nil {
				return
			}
			for _, param := range n.ParamTypes {
				visit(param)
			}
			visit(n.ReturnType)
		case *ast.NullableTypeExpression:
			if n != nil {
				visit(n.InnerType)
			}
		case *ast.ResultTypeExpression:
			if n != nil {
				visit(n.InnerType)
			}
		case *ast.UnionTypeExpression:
			if n == nil {
				return
			}
			for _, member := range n.Members {
				visit(member)
			}
		}
	}
	for _, param := range fn.Params {
		if param != nil {
			visit(paramTypeExpr(param))
		}
	}
	visit(fn.ReturnType)
	for _, clause := range fn.WhereClause {
		if clause != nil {
			visit(clause.TypeParam)
			for _, constraint := range clause.Constraints {
				if applied, ok := constraint.InterfaceType.(*ast.GenericTypeExpression); ok {
					for _, arg := range applied.Arguments {
						visit(arg)
					}
				}
			}
		}
	}
}
