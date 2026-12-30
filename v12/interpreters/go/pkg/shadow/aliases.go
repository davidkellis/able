package shadow

import "able/interpreter-go/pkg/ast"

// Aliases live in the type namespace only (§4.7.3): `type Path = String` and
// `fn Path() -> Path` coexist. An alias whose name is also a value's in some
// scope is marked in type positions there; the value keeps the name.

// typeKey is the key of a name that is marked in type positions only.
func typeKey(name string) string { return "type " + name }

// valueKey is the key of a name that is marked except in type positions: a
// function or named implementation that hides a kernel type's name as a value
// (`Mul = impl Monoid for i32`) leaves the type itself to type positions.
func valueKey(name string) string { return "value " + name }

// markValues adds a package's values named like a language type to its scope,
// except beside an alias of the name, which carries the mark (already renamed
// when a module is marked again).
func markValues(module *ast.Module, declared map[string]bool, scope names) {
	for name := range declaredValues(module) {
		if _, alias := scope[typeKey(name)]; !alias && isLanguageName(name) && !declared[name] && !declared[Marked(name)] {
			scope[valueKey(name)] = Marked(name)
		}
	}
}

// declaredValues maps the functions and named implementations of a package's
// top level to whether they are public. A binding is not among them: `X := T`
// beside `type X = T` names the same type.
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

// typeName renames a name that can only be a type's.
func (r *renamer) typeName(id *ast.Identifier, scope names) {
	r.typePosition(id, scope)
	if id == nil || r.seen[id] {
		return
	}
	if marked, ok := scope[id.Name]; ok {
		id.Name = marked
	}
	r.keep(id)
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

// renamesLanguageType reports an alias that gives a language type its own
// name again: `type Range = KernelRange` with `Range::KernelRange` imported.
func renamesLanguageType(module *ast.Module, name string) bool {
	alias := declaredAlias(module, name)
	if alias == nil {
		return false
	}
	target := alias.TargetType
	if applied, ok := target.(*ast.GenericTypeExpression); ok {
		target = applied.Base
	}
	simple, ok := target.(*ast.SimpleTypeExpression)
	if !ok || simple.Name == nil {
		return false
	}
	for _, imp := range module.Imports {
		if imp == nil || !languagePackage(pathName(imp.PackagePath)) {
			continue
		}
		for _, selector := range imp.Selectors {
			if selector != nil && selector.Alias != nil && selector.Alias.Name == simple.Name.Name {
				return selector.Name != nil && selector.Name.Name == name
			}
		}
	}
	return false
}
