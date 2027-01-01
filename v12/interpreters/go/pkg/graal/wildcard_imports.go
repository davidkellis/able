package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// Spec 13.4: two wildcard imports may bring one name with different meanings.
// Neither binds it; a use of it is an error. The package's own names and those
// of its selective imports come before wildcards.

// wildcardImports returns the names that wildcard imports of a module do not
// bind, and those among them that several bring, with the packages.
func wildcardImports(module *ast.Module, units map[string]*pkgScope) (map[string]bool, map[string][]string) {
	hidden := ast.OwnNames(module)
	var wildcards []*pkgScope
	for _, imp := range module.Imports {
		if imp == nil {
			continue
		}
		for _, name := range ast.SelectedNames(imp) {
			hidden[name] = true
		}
		if scope := publicPackageScope(units[joinPath(imp.PackagePath)]); imp.IsWildcard && scope != nil && !slices.Contains(wildcards, scope) {
			wildcards = append(wildcards, scope)
		}
	}
	if len(wildcards) < 2 {
		return hidden, nil
	}
	ambiguous := map[string][]string{}
	bound := map[string]*pkgScope{}
	for _, scope := range wildcards {
		for name := range publicNames(scope) {
			meaning := publicMeaning(scope, name)
			other := bound[name]
			switch {
			case meaning == nil || scope.private[name]:
			case len(ambiguous[name]) != 0:
				ambiguous[name] = append(ambiguous[name], scope.full)
			case hidden[name]:
			case other == nil:
				bound[name] = scope
			case publicMeaning(other, name) != meaning:
				ambiguous[name] = []string{other.full, scope.full}
			}
		}
	}
	for name := range ambiguous {
		hidden[name] = true
	}
	return hidden, ambiguous
}

// methodMeaning is the meaning of a name that only `methods` blocks declare:
// those of several packages form one overloaded name (spec 7.7).
type methodMeaning struct{}

// publicMeaning identifies the declaration that name stands for in a package.
func publicMeaning(scope *pkgScope, name string) any {
	globals := scope.types.globals
	if globals != nil && globals.namedImpls[name] != nil {
		return globals.namedImpls[name]
	}
	if target := scope.types.aliases[name]; target != nil {
		if declared := aliasedDeclaration(scope, name); declared != nil {
			return declared
		}
		return target
	}
	if template := scope.types.aliasTemplates[name]; template != nil {
		return template
	}
	if iface := scope.ifaces[name]; iface != nil && iface.className == errorClass {
		return errorClass
	}
	if declared := namedDeclaration(scope, name); declared != any(name) {
		return declared
	}
	if group := functionGroup(scope.fnByName[name], scope.generics[name]); len(group) != 0 {
		return group[0]
	}
	if globals == nil {
		return nil
	}
	if field := globals.byName[name]; field != nil {
		return field
	}
	if canonical := globals.bridgeNames[name]; canonical != "" {
		return canonical
	}
	if hasMethodExport(globals, name) {
		return methodMeaning{}
	}
	return nil
}

// unknownName words the error for a name without a meaning.
func unknownName(message, name string) string {
	if activeGlobals != nil && len(activeGlobals.ambiguous[name]) != 0 {
		return typechecker.AmbiguousImportMessage(name, activeGlobals.ambiguous[name])
	}
	return message
}
