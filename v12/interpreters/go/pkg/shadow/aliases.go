package shadow

import "able/interpreter-go/pkg/ast"

// Aliases live in the type namespace only (§4.7.3): `type Path = String` and
// `fn Path() -> Path` coexist. An alias whose name is also a value's in some
// scope is marked in type positions there; the value keeps the name.

// typeKey is the key of a name that is marked in type positions only.
func typeKey(name string) string { return "type " + name }

// declaredValues maps the values a package's top level names to whether they
// are public.
func declaredValues(module *ast.Module) map[string]bool {
	values := map[string]bool{}
	add := func(id *ast.Identifier, private bool) {
		if id != nil {
			values[id.Name] = values[id.Name] || !private
		}
	}
	for _, stmt := range module.Body {
		switch def := stmt.(type) {
		case *ast.FunctionDefinition:
			add(def.ID, def.IsPrivate)
		case *ast.ExternFunctionBody:
			if def.Signature != nil {
				add(def.Signature.ID, def.Signature.IsPrivate)
			}
		case *ast.ImplementationDefinition:
			add(def.ImplName, def.IsPrivate)
		case *ast.AssignmentExpression:
			if id, ok := def.Left.(*ast.Identifier); ok {
				add(id, false)
			}
		}
	}
	return values
}

func declaredAlias(module *ast.Module, name string) *ast.TypeAliasDefinition {
	for _, stmt := range module.Body {
		if alias, ok := stmt.(*ast.TypeAliasDefinition); ok && alias.ID != nil && alias.ID.Name == name {
			return alias
		}
	}
	return nil
}

// markAliases adds the aliases a package declares beside a value of the same
// name to its scope.
func markAliases(module *ast.Module, values map[string]bool, scope names) {
	for name := range values {
		if declaredAlias(module, name) != nil {
			delete(scope, name)
			scope[typeKey(name)] = Marked(name)
		}
	}
}

// exportsAlias reports that a public name of owner is a type alias.
func (m *marking) exportsAlias(owner, name string) bool {
	module := m.packages[owner]
	if module == nil {
		return false
	}
	alias := declaredAlias(module, name)
	return alias != nil && !alias.IsPrivate
}

// typePosition renames the identifier of a type name.
func (r *renamer) typePosition(id *ast.Identifier, scope names) {
	if id == nil || r.seen[id] {
		return
	}
	if marked, ok := scope[typeKey(id.Name)]; ok {
		id.Name = marked
		r.keep(id)
	}
}

// aliasSelectors splits each selector that names both an alias and a value
// into one for each, and gives an alias its marked local name.
func (r *renamer) aliasSelectors(imp *ast.ImportStatement, scope names) {
	owner := pathName(imp.PackagePath)
	exported := r.marking.exported(owner)
	var selectors []*ast.ImportSelector
	for _, selector := range imp.Selectors {
		if selector == nil || selector.Name == nil {
			selectors = append(selectors, selector)
			continue
		}
		name, local := selector.Name.Name, selector.Name.Name
		if selector.Alias != nil {
			local = selector.Alias.Name
		}
		marked, split := exported[typeKey(name)]
		if !split {
			if target, ok := scope[typeKey(local)]; ok && r.marking.exportsAlias(owner, name) {
				alias := ast.ID(target)
				ast.SetSpan(alias, selector.Name.Span())
				selector.Alias = alias
				r.keep(alias)
			}
			selectors = append(selectors, selector)
			continue
		}
		typeName, typeLocal := ast.ID(marked), ast.ID(Marked(local))
		ast.SetSpan(typeName, selector.Name.Span())
		ast.SetSpan(typeLocal, selector.Name.Span())
		typeSelector := ast.NewImportSelector(typeName, typeLocal)
		ast.SetSpan(typeSelector, selector.Span())
		selectors = append(selectors, typeSelector)
		if declaredValues(r.marking.packages[owner])[name] {
			selectors = append(selectors, selector)
		}
	}
	imp.Selectors = selectors
}
