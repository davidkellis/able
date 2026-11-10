package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func structHasGenericConstraints(def *ast.StructDefinition) bool {
	if def == nil || len(def.GenericParams) == 0 {
		return false
	}
	return hasAnyGenericConstraints(def.GenericParams, def.WhereClause)
}

func (i *Interpreter) resolvedStructInstanceTypeArguments(inst *runtime.StructInstanceValue) []ast.TypeExpression {
	return i.resolvedStructInstanceTypeArgumentsWithSeen(inst, nil)
}

// structLiteralTypeArguments resolves a struct literal's explicit type
// arguments against the runtime type bindings of the enclosing generic call,
// so `EqMatcher T { … }` inside `eq<?i32>` records `EqMatcher ?i32` rather than
// inferring T from the field values (§7.1.4 bindings reach the value).
func (i *Interpreter) structLiteralTypeArguments(args []ast.TypeExpression, env *runtime.Environment) []ast.TypeExpression {
	if len(args) == 0 || env == nil {
		return args
	}
	var resolved []ast.TypeExpression
	for idx, arg := range args {
		next := arg
		switch typed := arg.(type) {
		case *ast.SimpleTypeExpression:
			if typed == nil || typed.Name == nil || typed.Name.Name == "" {
				continue
			}
			raw, ok := env.Lookup(typed.Name.Name)
			if !ok {
				continue
			}
			ref, ok := runtimeTypeRefExpression(raw)
			if !ok {
				continue
			}
			next = resolveRuntimeTypeBindings(ref, env, map[string]struct{}{typed.Name.Name: {}})
		case *ast.GenericTypeExpression, *ast.NullableTypeExpression, *ast.UnionTypeExpression, *ast.ResultTypeExpression, *ast.FunctionTypeExpression:
			next = resolveRuntimeTypeBindings(arg, env, make(map[string]struct{}))
		default:
			continue
		}
		if resolved == nil {
			resolved = append([]ast.TypeExpression(nil), args...)
		}
		resolved[idx] = next
	}
	if resolved == nil {
		return args
	}
	return resolved
}
