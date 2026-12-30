// Package shadow gives a package's own types an identity distinct from the
// kernel and language types of the same name.
//
// A package's declaration of a name, or its import of another package's type
// of that name, shadows the kernel's binding in that package (§6.12.0). The
// checker and the compiler know many kernel types by name, so this pass
// resolves the names once, before either sees the program: a user type called
// `Add` becomes `Add$own` where it is declared and wherever it is named. `$`
// cannot occur in source, so the kernel's names keep one meaning everywhere.
// SourceName undoes the marking for display.
//
// An interface that repeats a language protocol keeps the name: it is the
// package's own supply of that protocol (see standIns).
package shadow

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

const marker = "$own"

// SourceName is the text with every marked name as the program wrote it. It
// also undoes the marks of names in code that a derive rule wrote.
func SourceName(text string) string {
	text = strings.ReplaceAll(text, marker, "")
	const rule = "$rule"
	for {
		at := strings.Index(text, rule)
		if at < 0 {
			return text
		}
		end := at + len(rule)
		for end < len(text) && text[end] >= '0' && text[end] <= '9' {
			end++
		}
		text = text[:at] + text[end:]
	}
}

// Marked is the identity of a user type called name.
func Marked(name string) string { return name + marker }

// Mark renames the shadowing types of every user package.
func Mark(packages map[string]*ast.Module) {
	m := &marking{packages: packages, exports: map[string]names{}, visiting: map[string]bool{}}
	for name, module := range packages {
		if module != nil && !languagePackage(name) {
			m.exported(name)
		}
	}
	for name, module := range packages {
		if module != nil && !languagePackage(name) {
			m.markModule(module, m.scopes[name])
		}
	}
}

// languagePackage reports the kernel and the standard library, whose own
// declarations of these names are the canonical ones.
func languagePackage(name string) bool {
	return name == "able" || strings.HasPrefix(name, "able.")
}

// names maps a source name to the identity it has in some scope.
type names map[string]string

type marking struct {
	packages map[string]*ast.Module
	scopes   map[string]names
	exports  map[string]names
	visiting map[string]bool
}

// scope returns the marked names of a package's top level.
func (m *marking) scope(name string) names {
	if scope, done := m.scopes[name]; done {
		return scope
	}
	if m.scopes == nil {
		m.scopes = map[string]names{}
	}
	module := m.packages[name]
	if module == nil || languagePackage(name) || m.visiting[name] {
		return nil
	}
	m.visiting[name] = true
	defer delete(m.visiting, name)
	scope := names{}
	declared := declaredTypes(module)
	values := declaredValues(module)
	for _, imp := range module.Imports {
		m.importNames(imp, scope, declared)
		if imp == nil {
			continue
		}
		for _, selector := range imp.Selectors {
			if selector == nil || selector.Name == nil {
				continue
			}
			local := selector.Name.Name
			if selector.Alias != nil {
				local = selector.Alias.Name
			}
			if _, own := values[local]; own && m.exportsAlias(pathName(imp.PackagePath), selector.Name.Name) {
				delete(scope, local)
				scope[typeKey(local)] = Marked(local)
			}
		}
	}
	repeated := standIns(module)
	for typ := range declared {
		if isLanguageName(typ) && !repeated[typ] && !renamesLanguageType(module, typ) {
			scope[typ] = Marked(typ)
		}
	}
	markAliases(module, values, scope)
	markValues(module, declared, scope)
	m.scopes[name] = scope
	return scope
}

// exported returns the marked names a package gives its importers.
func (m *marking) exported(name string) names {
	if out, done := m.exports[name]; done {
		return out
	}
	scope := m.scope(name)
	module := m.packages[name]
	if module == nil || languagePackage(name) {
		return nil
	}
	out := names{}
	m.exports[name] = out
	for typ := range declaredTypes(module) {
		if marked, ok := scope[typ]; ok {
			out[typ] = marked
		}
		if marked, ok := scope[typeKey(typ)]; ok {
			if alias := declaredAlias(module, typ); alias != nil && !alias.IsPrivate {
				out[typeKey(typ)] = marked
			}
		}
	}
	for name, public := range declaredValues(module) {
		if marked, ok := scope[valueKey(name)]; ok && public {
			out[valueKey(name)] = marked
		}
	}
	for _, export := range module.Exports {
		switch {
		case export == nil:
		case export.IsWildcard:
			for typ, marked := range m.exported(pathName(export.PackagePath)) {
				if _, own := out[typ]; !own {
					out[typ] = marked
				}
			}
		case export.Name != nil:
			for _, key := range []string{export.Name.Name, valueKey(export.Name.Name)} {
				if marked, ok := scope[key]; ok {
					out[key] = marked
				}
			}
		}
	}
	return out
}

// importNames adds the marked names an import binds to scope. A name the
// package declares itself takes precedence over a wildcard import.
func (m *marking) importNames(imp *ast.ImportStatement, scope names, declared map[string]bool) {
	if imp == nil {
		return
	}
	owner := pathName(imp.PackagePath)
	exported := m.exported(owner)
	if imp.IsWildcard {
		for name, marked := range exported {
			if !declared[name] {
				scope[name] = marked
			}
		}
	}
	if !imp.IsWildcard && len(imp.Selectors) == 0 && len(imp.PackagePath) != 0 {
		alias := imp.PackagePath[len(imp.PackagePath)-1].Name
		if imp.Alias != nil {
			alias = imp.Alias.Name
		}
		for name, marked := range exported {
			if typ, only := strings.CutPrefix(name, typeKey("")); only {
				scope[typeKey(alias+"."+typ)] = alias + "." + marked
				continue
			}
			name = strings.TrimPrefix(name, valueKey(""))
			scope[alias+"."+name] = alias + "." + marked
		}
	}
	for _, selector := range imp.Selectors {
		if selector == nil || selector.Name == nil {
			continue
		}
		name := selector.Name.Name
		local := name
		if selector.Alias != nil {
			local = selector.Alias.Name
		}
		if _, only := exported[typeKey(name)]; only {
			scope[typeKey(local)] = Marked(local)
			continue
		}
		if _, value := exported[valueKey(name)]; value && local == name {
			scope[valueKey(local)] = Marked(local)
			continue
		}
		if _, marked := exported[name]; marked && local == name {
			scope[local] = Marked(local)
		} else if local != name && isLanguageName(local) && m.exportsType(owner, name) {
			scope[local] = Marked(local)
		}
	}
}

// exportsType reports a public type declaration, following re-exports.
func (m *marking) exportsType(owner, name string) bool {
	module := m.packages[owner]
	if module == nil {
		return false
	}
	if declaredTypes(module)[name] {
		return true
	}
	for _, export := range module.Exports {
		if export == nil {
			continue
		}
		if export.IsWildcard && m.exportsType(pathName(export.PackagePath), name) {
			return true
		}
		if export.Name != nil && export.Name.Name == name {
			for _, imp := range module.Imports {
				if imp != nil && pathName(imp.PackagePath) != owner && m.exportsType(pathName(imp.PackagePath), name) {
					return true
				}
			}
		}
	}
	return false
}

func declaredTypes(module *ast.Module) map[string]bool {
	types := map[string]bool{}
	for _, stmt := range module.Body {
		if id := typeDeclaration(stmt); id != nil {
			types[id.Name] = true
		}
	}
	return types
}

func typeDeclaration(stmt ast.Statement) *ast.Identifier {
	switch def := stmt.(type) {
	case *ast.StructDefinition:
		return def.ID
	case *ast.UnionDefinition:
		return def.ID
	case *ast.InterfaceDefinition:
		return def.ID
	case *ast.TypeAliasDefinition:
		return def.ID
	}
	return nil
}

func pathName(path []*ast.Identifier) string {
	parts := make([]string, 0, len(path))
	for _, id := range path {
		if id != nil {
			parts = append(parts, id.Name)
		}
	}
	return strings.Join(parts, ".")
}
