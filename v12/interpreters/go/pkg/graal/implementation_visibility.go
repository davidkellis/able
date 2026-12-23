package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

// Implementation visibility (§13.5). A package uses an unnamed implementation
// that it declares, that a package it imports provides, or that is declared at
// home (with the interface or a type of its target) of an interface among its
// dependencies. There is no fallback to implementations elsewhere in the
// program: a dependency never picks one for its importer, and a program's own
// interfaces do not reach into the code of its dependencies. Generic code
// receives the implementations its caller chose as evidence (bodyEvidence and
// the dictionaries of its type arguments).

type visibleImplementation struct {
	imports int // of the asking package when asked; linking adds more
	visible bool
}

// seesImplementation reports a public implementation, declared in site for an
// interface of the package contract, that code of scope uses.
func (scope *pkgScope) seesImplementation(site *globalScope, definition *ast.ImplementationDefinition, contract *pkgScope) bool {
	if scope == nil || site == nil || site.home == nil || definition == nil {
		return false
	}
	if known, ok := scope.implementations[definition]; ok && known.imports == len(scope.imports) {
		return known.visible
	}
	visible := homeImplementation(site.home, definition) && dependsOnInterface(scope.moduleImports(), scope, contract)
	if !visible {
		query := &exposureQuery{site: site, definition: definition, seen: map[*pkgScope]bool{}}
		visible = slices.ContainsFunc(scope.moduleImports(), query.exposedBy)
	}
	if scope.implementations == nil {
		scope.implementations = map[*ast.ImplementationDefinition]visibleImplementation{}
	}
	scope.implementations[definition] = visibleImplementation{len(scope.imports), visible}
	return visible
}

// dependsOnInterface reports an interface package that scope is, or that is
// among the direct and indirect imports given. Kernel interfaces always are.
func dependsOnInterface(imports []*pkgScope, scope, contract *pkgScope) bool {
	return contract == nil || contract == scope || contract.full == kernelPackage ||
		slices.ContainsFunc(imports, func(imported *pkgScope) bool { return packageReaches(imported, contract) })
}

// moduleImports lists the imports in effect in the whole package.
func (scope *pkgScope) moduleImports() []*pkgScope {
	if len(scope.blockImports) == 0 {
		return scope.imports
	}
	return slices.DeleteFunc(slices.Clone(scope.imports), func(imported *pkgScope) bool { return slices.Contains(scope.blockImports, imported) })
}

// homeImplementation reports an implementation visible in every package; the
// kernel's are always in scope.
func homeImplementation(home *pkgScope, definition *ast.ImplementationDefinition) bool {
	if home.full == kernelPackage {
		return true
	}
	if known, ok := home.homeImplementations[definition]; ok {
		return known
	}
	if home.homeImplementations == nil {
		home.homeImplementations = map[*ast.ImplementationDefinition]bool{}
	}
	atHome := driver.HomeImplementation(home.ast, definition)
	home.homeImplementations[definition] = atHome
	return atHome
}

type exposureQuery struct {
	site       *globalScope
	definition *ast.ImplementationDefinition
	bases      []string // names of the target type, once needed
	seen       map[*pkgScope]bool
}

// exposedBy reports a package whose import brings the implementation into
// scope: its own, one of a package it re-exports whole, or, when it re-exports
// the target type, one its own imports expose (§13.4).
func (query *exposureQuery) exposedBy(scope *pkgScope) bool {
	var whole []*pkgScope
	// The public view of a package imports the package first, then the
	// packages it re-exports whole.
	if scope != nil && scope.ast == nil && len(scope.imports) != 0 && scope.imports[0] != nil && scope.imports[0].full == scope.full {
		scope, whole = scope.imports[0], scope.imports[1:]
	}
	if scope == nil || query.seen[scope] {
		return false
	}
	query.seen[scope] = true
	if scope == query.site.home || scope.full == query.site.home.full || slices.ContainsFunc(whole, query.exposedBy) {
		return true
	}
	if scope.ast == nil {
		return false
	}
	if query.bases == nil {
		query.bases = methodTargetBaseNames(&methodTarget{target: query.definition.TargetType, site: query.site, types: query.site.home.types})
	}
	for _, base := range query.bases {
		if packageReexportsName(scope, base) {
			return slices.ContainsFunc(scope.moduleImports(), query.exposedBy)
		}
	}
	return false
}
