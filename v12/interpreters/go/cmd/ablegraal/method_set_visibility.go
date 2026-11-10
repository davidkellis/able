package main

import (
	"sync"

	"able/interpreter-go/pkg/ast"
)

// Method-set visibility (§9.4). An inherent method is a receiver-syntax
// candidate when its methods block is declared in the calling package, in the
// kernel, in the package that declares the receiver's nominal type, in a
// package the caller imports, or in a dependency of an imported package that
// re-exports the type. Private methods stay inside their package. Unlike
// implementations, method sets of merely transitive dependencies are hidden.
func (g *gen) methodSetVisible(m *methodTarget) bool {
	if m == nil || m.fn == nil {
		return false
	}
	if activeGlobals == m.site {
		return true
	}
	if m.fn.IsPrivate {
		return false
	}
	caller := g.scopedMemberHome()
	if m.site == nil || m.site.home == nil || caller == nil || caller.full == "" {
		return m.visible()
	}
	decl := m.site.home.full
	if decl == caller.full || decl == kernelPackage {
		return true
	}
	base := targetBaseName(m.target)
	if packageDeclaresNominal(m.site.home, base) {
		return true
	}
	for _, dep := range caller.imports {
		if dep == nil {
			continue
		}
		if dep.full == decl {
			return true
		}
		if packageExposesNominal(dep, base) && !packageDeclaresNominal(dep, base) && packageDependsOn(dep, decl) {
			return true
		}
	}
	return false
}

const kernelPackage = "able.kernel"

var declaredNominals = struct {
	sync.Mutex
	byModule map[*ast.Module]map[string]bool
}{byModule: map[*ast.Module]map[string]bool{}}

// packageDeclaresNominal reports whether the package's own source declares a
// struct, union or interface with this name (an alias or import does not).
func packageDeclaresNominal(scope *pkgScope, name string) bool {
	if scope == nil || scope.ast == nil || name == "" {
		return false
	}
	declaredNominals.Lock()
	defer declaredNominals.Unlock()
	names, ok := declaredNominals.byModule[scope.ast]
	if !ok {
		names = map[string]bool{}
		for _, stmt := range scope.ast.Body {
			switch def := stmt.(type) {
			case *ast.StructDefinition:
				if def != nil && def.ID != nil {
					names[def.ID.Name] = true
				}
			case *ast.UnionDefinition:
				if def != nil && def.ID != nil {
					names[def.ID.Name] = true
				}
			case *ast.InterfaceDefinition:
				if def != nil && def.ID != nil {
					names[def.ID.Name] = true
				}
			}
		}
		declaredNominals.byModule[scope.ast] = names
	}
	return names[name]
}

func packageExposesNominal(scope *pkgScope, name string) bool {
	if scope == nil || name == "" {
		return false
	}
	if scope.structs[name] != nil || scope.ifaces[name] != nil || scope.types.unions[name] != nil {
		return true
	}
	if _, ok := scope.types.aliases[name]; ok {
		return true
	}
	_, ok := scope.types.structTemplates[name]
	return ok
}

func packageDependsOn(scope *pkgScope, full string) bool {
	seen := map[string]bool{}
	var walk func(*pkgScope) bool
	walk = func(current *pkgScope) bool {
		if current == nil || seen[current.full] {
			return false
		}
		seen[current.full] = true
		for _, dep := range current.imports {
			if dep != nil && (dep.full == full || walk(dep)) {
				return true
			}
		}
		return false
	}
	return walk(scope)
}

// defaultBodyUsesInterface reports whether a call on a Self-typed receiver
// inside an interface default body names a method of that interface. The
// body is checked generically, so the receiver's static type is the type
// parameter Self and only the interface (or its bases) supplies the method;
// the concrete type's inherent methods are not candidates there.
func (g *gen) defaultBodyUsesInterface(value valType, name string) bool {
	ctx := g.defaultInterfaceContext(value)
	if ctx == nil {
		return false
	}
	found, err := methodsNamed(value, name, g.structs, g.ifaces, ctx)
	if err != nil {
		return false
	}
	for _, method := range found {
		if method.iface != nil && (method.iface.className == ctx.className || interfaceProvides(ctx, method.iface.className)) {
			return true
		}
	}
	return false
}
