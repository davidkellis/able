package graal

import "able/interpreter-go/pkg/ast"

// resolveFactType resolves a type the checker inferred. The checker names a type
// as its package does, and a value may have a type of a package this one does
// not import by name (`bs.push(lib.wrap(1))`): such a name is looked up in the
// packages reached through imports, and used when they agree on it.
func (g *gen) resolveFactType(expr ast.TypeExpression) (valType, error) {
	typ, err := resolveTypeEnv(expr, g.structs, g.ifaces, g.subst)
	if err == nil || g.fn == nil || g.fn.home == nil {
		return typ, err
	}
	placed, ok := g.placeFactNames(expr)
	if !ok {
		return valType{}, err
	}
	return resolveTypeEnv(placed, g.structs, g.ifaces, g.subst)
}

// placeFactNames replaces each named type in expr by its resolution.
func (g *gen) placeFactNames(expr ast.TypeExpression) (ast.TypeExpression, bool) {
	list := func(exprs []ast.TypeExpression) ([]ast.TypeExpression, bool) {
		out := make([]ast.TypeExpression, len(exprs))
		for i, item := range exprs {
			var ok bool
			if out[i], ok = g.placeFactNames(item); !ok {
				return nil, false
			}
		}
		return out, true
	}
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		return g.placeFactName(t)
	case *ast.GenericTypeExpression:
		arguments, ok := list(t.Arguments)
		if !ok {
			return nil, false
		}
		return g.placeFactName(ast.NewGenericTypeExpression(t.Base, arguments))
	case *ast.NullableTypeExpression:
		inner, ok := g.placeFactNames(t.InnerType)
		return ast.NewNullableTypeExpression(inner), ok
	case *ast.UnionTypeExpression:
		members, ok := list(t.Members)
		return ast.NewUnionTypeExpression(members), ok
	case *ast.FunctionTypeExpression:
		params, ok := list(t.ParamTypes)
		ret, known := g.placeFactNames(t.ReturnType)
		return ast.NewFunctionTypeExpression(params, ret), ok && known
	}
	return nil, false
}

func (g *gen) placeFactName(expr ast.TypeExpression) (ast.TypeExpression, bool) {
	if _, err := resolveTypeEnv(expr, g.structs, g.ifaces, g.subst); err == nil {
		return expr, true
	}
	previous := currentTypes()
	defer previous.activate()
	var found *valType
	seen := map[*pkgScope]bool{g.fn.home: true}
	pending := append([]*pkgScope(nil), g.fn.home.imports...)
	for len(pending) != 0 {
		scope := pending[0]
		pending = pending[1:]
		if scope == nil || seen[scope] {
			continue
		}
		seen[scope] = true
		pending = append(pending, scope.imports...)
		scope.types.activate()
		typ, err := resolveTypeEnv(expr, scope.structs, scope.ifaces, nil)
		if err != nil {
			continue
		}
		if found != nil && !found.same(typ) {
			return nil, false
		}
		found = &typ
	}
	if found == nil {
		return nil, false
	}
	return resolvedTypeExpression(*found)
}
