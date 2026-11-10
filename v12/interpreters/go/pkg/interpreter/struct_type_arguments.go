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
// inferring T from the field values (§7.1.4 bindings reach the value). It
// returns args unchanged, without allocating, when no argument names a bound
// type parameter.
func (i *Interpreter) structLiteralTypeArguments(args []ast.TypeExpression, env *runtime.Environment) []ast.TypeExpression {
	resolved, _ := i.structLiteralTypeArgumentsInterned(args, env)
	return resolved
}

// resolvedStructLiteralTypeArguments is resolveStructTypeArguments for a
// literal evaluated in env. A resolved tuple is already interned, so it skips
// the second tuple-cache lookup.
func (i *Interpreter) resolvedStructLiteralTypeArguments(def *ast.StructDefinition, args []ast.TypeExpression, env *runtime.Environment, positional []runtime.Value) ([]ast.TypeExpression, error) {
	resolved, interned := i.structLiteralTypeArgumentsInterned(args, env)
	if interned && def != nil && len(resolved) == len(def.GenericParams) {
		return resolved, nil
	}
	return i.resolveStructTypeArguments(def, resolved, nil, nil, positional)
}

// structLiteralTypeArgumentsInterned also reports whether the result is an
// interned tuple produced by resolution.
func (i *Interpreter) structLiteralTypeArgumentsInterned(args []ast.TypeExpression, env *runtime.Environment) ([]ast.TypeExpression, bool) {
	if len(args) == 0 || env == nil {
		return args, false
	}
	switch len(args) {
	// Small tuples come from the interpreter's interned tuple cache, so a
	// literal evaluated in a loop allocates nothing.
	case 1:
		a0, c0 := i.resolveLiteralTypeArgument(args[0], env)
		if !c0 {
			return args, false
		}
		return i.cachedTypeExpressionTuple1(a0), true
	case 2:
		a0, c0 := i.resolveLiteralTypeArgument(args[0], env)
		a1, c1 := i.resolveLiteralTypeArgument(args[1], env)
		if !c0 && !c1 {
			return args, false
		}
		return i.cachedTypeExpressionTuple2(a0, a1), true
	case 3:
		a0, c0 := i.resolveLiteralTypeArgument(args[0], env)
		a1, c1 := i.resolveLiteralTypeArgument(args[1], env)
		a2, c2 := i.resolveLiteralTypeArgument(args[2], env)
		if !c0 && !c1 && !c2 {
			return args, false
		}
		return i.cachedTypeExpressionTuple3(a0, a1, a2), true
	}
	var resolved []ast.TypeExpression
	for idx, arg := range args {
		next, changed := i.resolveLiteralTypeArgument(arg, env)
		if !changed {
			continue
		}
		if resolved == nil {
			resolved = append([]ast.TypeExpression(nil), args...)
		}
		resolved[idx] = next
	}
	if resolved == nil {
		return args, false
	}
	return resolved, false
}

func (i *Interpreter) resolveLiteralTypeArgument(arg ast.TypeExpression, env *runtime.Environment) (ast.TypeExpression, bool) {
	if simple, ok := arg.(*ast.SimpleTypeExpression); ok {
		if simple == nil || simple.Name == nil || simple.Name.Name == "" || isPrimitiveTypeName(simple.Name.Name) {
			return arg, false
		}
		raw, found := env.Lookup(simple.Name.Name)
		if !found {
			return arg, false
		}
		ref, bound := runtimeTypeRefExpression(raw)
		if !bound {
			return arg, false
		}
		if inner, same := ref.(*ast.SimpleTypeExpression); same && inner != nil && inner.Name != nil {
			if inner.Name.Name == simple.Name.Name {
				return arg, false
			}
			if isPrimitiveTypeName(inner.Name.Name) {
				return ref, true
			}
		}
		if !typeExpressionMentionsRuntimeBinding(ref, env) {
			return ref, true
		}
	} else if !typeExpressionMentionsRuntimeBinding(arg, env) {
		return arg, false
	}
	resolved := resolveRuntimeTypeBindings(arg, env, make(map[string]struct{}))
	return i.internLiteralTypeArgument(resolved), true
}

// typeExpressionMentionsRuntimeBinding reports whether a simple name inside
// expr is bound to a runtime type in env.
func typeExpressionMentionsRuntimeBinding(expr ast.TypeExpression, env *runtime.Environment) bool {
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t == nil || t.Name == nil || t.Name.Name == "" || isPrimitiveTypeName(t.Name.Name) {
			return false
		}
		raw, ok := env.Lookup(t.Name.Name)
		if !ok {
			return false
		}
		_, bound := runtimeTypeRefExpression(raw)
		return bound
	case *ast.GenericTypeExpression:
		if t == nil {
			return false
		}
		if typeExpressionMentionsRuntimeBinding(t.Base, env) {
			return true
		}
		for _, arg := range t.Arguments {
			if typeExpressionMentionsRuntimeBinding(arg, env) {
				return true
			}
		}
	case *ast.NullableTypeExpression:
		return t != nil && typeExpressionMentionsRuntimeBinding(t.InnerType, env)
	case *ast.ResultTypeExpression:
		return t != nil && typeExpressionMentionsRuntimeBinding(t.InnerType, env)
	case *ast.UnionTypeExpression:
		if t == nil {
			return false
		}
		for _, member := range t.Members {
			if typeExpressionMentionsRuntimeBinding(member, env) {
				return true
			}
		}
	case *ast.FunctionTypeExpression:
		if t == nil {
			return false
		}
		for _, param := range t.ParamTypes {
			if typeExpressionMentionsRuntimeBinding(param, env) {
				return true
			}
		}
		return typeExpressionMentionsRuntimeBinding(t.ReturnType, env)
	}
	return false
}

func (i *Interpreter) internLiteralTypeArgument(expr ast.TypeExpression) ast.TypeExpression {
	if i == nil || expr == nil {
		return expr
	}
	key := typeExpressionToString(expr)
	i.typeInfoCacheMu.Lock()
	defer i.typeInfoCacheMu.Unlock()
	if existing, ok := i.literalTypeArgumentIntern[key]; ok {
		return existing
	}
	if i.literalTypeArgumentIntern == nil {
		i.literalTypeArgumentIntern = make(map[string]ast.TypeExpression)
	}
	i.literalTypeArgumentIntern[key] = expr
	return expr
}
