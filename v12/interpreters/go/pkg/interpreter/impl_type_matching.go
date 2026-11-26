package interpreter

import "able/interpreter-go/pkg/ast"

func matchTypeExpressionTemplate(template, actual ast.TypeExpression, genericNames map[string]struct{}, bindings map[string]ast.TypeExpression) bool {
	switch t := template.(type) {
	case *ast.SimpleTypeExpression:
		if t.Name == nil {
			return actual == nil
		}
		name := t.Name.Name
		if _, isGeneric := genericNames[name]; isGeneric {
			if existing, ok := bindings[name]; ok {
				if _, ok := existing.(*ast.WildcardTypeExpression); ok {
					if actual != nil {
						if _, ok := actual.(*ast.WildcardTypeExpression); !ok {
							bindings[name] = actual
						}
					}
					return true
				}
				if _, ok := actual.(*ast.WildcardTypeExpression); ok {
					return true
				}
				return typeExpressionsEqual(existing, actual)
			}
			bindings[name] = actual
			return true
		}
		return typeExpressionsEqual(template, actual)
	case *ast.GenericTypeExpression:
		switch other := actual.(type) {
		case *ast.GenericTypeExpression:
			if !matchTypeExpressionTemplate(t.Base, other.Base, genericNames, bindings) {
				return false
			}
			otherArgs := other.Arguments
			if len(otherArgs) == 0 && len(t.Arguments) > 0 {
				for idx := range t.Arguments {
					if !matchTypeExpressionTemplate(t.Arguments[idx], cachedWildcardTypeExpression, genericNames, bindings) {
						return false
					}
				}
				return true
			}
			if len(t.Arguments) != len(otherArgs) {
				return false
			}
			for idx := range t.Arguments {
				if !matchTypeExpressionTemplate(t.Arguments[idx], otherArgs[idx], genericNames, bindings) {
					return false
				}
			}
			return true
		case *ast.SimpleTypeExpression:
			if !matchTypeExpressionTemplate(t.Base, other, genericNames, bindings) {
				return false
			}
			for idx := range t.Arguments {
				if !matchTypeExpressionTemplate(t.Arguments[idx], cachedWildcardTypeExpression, genericNames, bindings) {
					return false
				}
			}
			return true
		default:
			return false
		}
	case *ast.FunctionTypeExpression:
		other, ok := actual.(*ast.FunctionTypeExpression)
		if !ok || len(t.ParamTypes) != len(other.ParamTypes) {
			return false
		}
		for idx, param := range t.ParamTypes {
			if !matchTypeExpressionTemplate(param, other.ParamTypes[idx], genericNames, bindings) {
				return false
			}
		}
		if !matchTypeExpressionTemplate(t.ReturnType, other.ReturnType, genericNames, bindings) {
			return false
		}
		// Callable signatures are invariant, even where template matching
		// elsewhere accepts a nullable or unbound type.
		return typeExpressionsEqual(substituteTypeParamsWithMap(t, bindings), other)
	case *ast.NullableTypeExpression:
		if typeExpressionIsNilOrWildcard(actual) {
			return true
		}
		if other, ok := actual.(*ast.NullableTypeExpression); ok {
			return matchTypeExpressionTemplate(t.InnerType, other.InnerType, genericNames, bindings)
		}
		return matchTypeExpressionTemplate(t.InnerType, actual, genericNames, bindings)
	case *ast.ResultTypeExpression:
		other, ok := actual.(*ast.ResultTypeExpression)
		if !ok {
			return false
		}
		return matchTypeExpressionTemplate(t.InnerType, other.InnerType, genericNames, bindings)
	case *ast.UnionTypeExpression:
		other, ok := actual.(*ast.UnionTypeExpression)
		if !ok || len(t.Members) != len(other.Members) {
			return false
		}
		for idx := range t.Members {
			if !matchTypeExpressionTemplate(t.Members[idx], other.Members[idx], genericNames, bindings) {
				return false
			}
		}
		return true
	default:
		return typeExpressionsEqual(template, actual)
	}
}
