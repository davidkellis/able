package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func resolveRuntimeTypeBindings(expr ast.TypeExpression, env *runtime.Environment, seen map[string]struct{}) ast.TypeExpression {
	if expr == nil || env == nil {
		return expr
	}
	switch value := expr.(type) {
	case *ast.SimpleTypeExpression:
		if value == nil || value.Name == nil || value.Name.Name == "" {
			return expr
		}
		name := value.Name.Name
		if _, resolving := seen[name]; resolving {
			return expr
		}
		raw, ok := env.Lookup(name)
		if !ok {
			return expr
		}
		ref, ok := runtimeTypeRefExpression(raw)
		if !ok {
			return expr
		}
		seen[name] = struct{}{}
		resolved := resolveRuntimeTypeBindings(ref, env, seen)
		delete(seen, name)
		return resolved
	case *ast.GenericTypeExpression:
		if value == nil {
			return expr
		}
		base := resolveRuntimeTypeBindings(value.Base, env, seen)
		args := make([]ast.TypeExpression, len(value.Arguments))
		for index, arg := range value.Arguments {
			args[index] = resolveRuntimeTypeBindings(arg, env, seen)
		}
		return ast.NewGenericTypeExpression(base, args)
	case *ast.NullableTypeExpression:
		inner := resolveRuntimeTypeBindings(value.InnerType, env, seen)
		return ast.NewNullableTypeExpression(inner)
	case *ast.ResultTypeExpression:
		inner := resolveRuntimeTypeBindings(value.InnerType, env, seen)
		return ast.NewResultTypeExpression(inner)
	case *ast.UnionTypeExpression:
		members := make([]ast.TypeExpression, len(value.Members))
		for index, member := range value.Members {
			members[index] = resolveRuntimeTypeBindings(member, env, seen)
		}
		return ast.NewUnionTypeExpression(members)
	case *ast.FunctionTypeExpression:
		params := make([]ast.TypeExpression, len(value.ParamTypes))
		for index, param := range value.ParamTypes {
			params[index] = resolveRuntimeTypeBindings(param, env, seen)
		}
		result := resolveRuntimeTypeBindings(value.ReturnType, env, seen)
		return ast.NewFunctionTypeExpression(params, result)
	default:
		return expr
	}
}

func runtimeTypeRefExpression(value runtime.Value) (ast.TypeExpression, bool) {
	var ref runtime.TypeRefValue
	switch typed := value.(type) {
	case runtime.TypeRefValue:
		ref = typed
	case *runtime.TypeRefValue:
		if typed == nil {
			return nil, false
		}
		ref = *typed
	default:
		return nil, false
	}
	if ref.Type != nil {
		return ref.Type, true
	}
	if ref.TypeName == "" {
		return nil, false
	}
	if len(ref.TypeArgs) == 0 {
		return ast.Ty(ref.TypeName), true
	}
	return ast.Gen(ast.Ty(ref.TypeName), ref.TypeArgs...), true
}

// structuralRuntimeTypeBinding reports whether a bound type argument needs a
// complete-type binding because it is not a nominal application.
func structuralRuntimeTypeBinding(expr ast.TypeExpression) bool {
	switch expr.(type) {
	case *ast.NullableTypeExpression, *ast.UnionTypeExpression, *ast.ResultTypeExpression, *ast.FunctionTypeExpression:
		return true
	}
	return false
}
