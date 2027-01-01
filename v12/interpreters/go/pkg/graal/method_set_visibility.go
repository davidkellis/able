package graal

import (
	"slices"
	"strings"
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
	use := methodUse{caller, m}
	visible, known := visibleMethods[use]
	if !known {
		visible = methodSetVisibleIn(caller, m)
		visibleMethods[use] = visible
	}
	return visible
}

type methodUse struct {
	caller *pkgScope
	method *methodTarget
}

// visibleMethods is forgotten with implementationCandidates.
var visibleMethods = map[methodUse]bool{}

func methodSetVisibleIn(caller *pkgScope, m *methodTarget) bool {
	decl := m.site.home.full
	if decl == caller.full || decl == kernelPackage {
		return true
	}
	bases := methodTargetBaseNames(m)
	for _, base := range bases {
		if packageDeclaresNominal(m.site.home, base) {
			return true
		}
	}
	for _, dep := range caller.imports {
		if dep == nil {
			continue
		}
		if dep.full == decl {
			return true
		}
		for _, base := range bases {
			if packageReexportsNominal(dep, base) && packageDependsOn(dep, decl) {
				return true
			}
		}
	}
	return false
}

// methodTargetBaseNames is the methods block's target name and, when that
// name is an alias (`private type LocalRange = KernelRange`), the canonical
// nominal's own name: a method set declared through an alias extends the
// underlying type (§4.7), so re-exports of that type expose it.
func methodTargetBaseNames(m *methodTarget) []string {
	base := targetBaseName(m.target)
	names := []string{base}
	if base == "" {
		return names
	}
	structs, ifaces, leave := m.enter()
	defer leave()
	if m.site != nil && m.site.home != nil {
		// A generic alias (`type B T = Box T`) has no meaning without its
		// arguments, so follow its definition by name.
		types := &m.site.home.types
		name := base
		for range 32 {
			template := types.aliasTemplates[name]
			if template == nil {
				break
			}
			name = targetBaseName(template.target)
			names = append(names, name)
		}
		if template := types.structTemplates[name]; template != nil && template.name != name {
			names = append(names, template.name[strings.LastIndex(template.name, ".")+1:])
		}
	}
	resolved, err := resolveTypeEnv(ast.Ty(base), structs, ifaces, nil)
	if err != nil || resolved.kind != kindStruct {
		return names
	}
	if layout := layoutByClassName(structs, resolved.class); layout != nil && layout.name != "" && layout.name != base {
		canonical := layout.name
		if dot := strings.LastIndex(canonical, "."); dot >= 0 {
			canonical = canonical[dot+1:]
		}
		names = append(names, canonical)
	}
	return names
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

// packageReexportsNominal reports a package that re-exports a nominal it does
// not declare: a public alias (`type Range = KernelRange`) or an export
// statement. Merely importing the type does not re-export it, so method sets
// of the importer's own dependencies stay hidden (§9.4).
func packageReexportsNominal(scope *pkgScope, name string) bool {
	// The public view of a package imports the package first, then the
	// packages it re-exports.
	if scope != nil && scope.ast == nil && len(scope.imports) != 0 && scope.imports[0] != nil && scope.imports[0].full == scope.full {
		scope = scope.imports[0]
	}
	if scope == nil || scope.ast == nil || name == "" || packageDeclaresNominal(scope, name) {
		return false
	}
	return packageReexportsName(scope, name) || slices.ContainsFunc(scope.ast.Exports, func(export *ast.ExportStatement) bool { return export != nil && export.IsWildcard })
}

// packageReexportsName reports a nominal the package publishes by its name (a
// public alias or an export statement) without declaring it.
func packageReexportsName(scope *pkgScope, name string) bool {
	if scope == nil || scope.ast == nil || name == "" || packageDeclaresNominal(scope, name) {
		return false
	}
	for _, stmt := range scope.ast.Body {
		if alias, ok := stmt.(*ast.TypeAliasDefinition); ok && alias.ID != nil && alias.ID.Name == name && !alias.IsPrivate {
			return true
		}
	}
	for _, export := range scope.ast.Exports {
		if export != nil && !export.IsWildcard && export.Name != nil && export.Name.Name == name {
			return true
		}
	}
	return false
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

// packageReaches reports a package among scope's imports, directly or not.
func packageReaches(scope, want *pkgScope) bool {
	if scope == nil {
		return false
	}
	reached := packageReach[scope]
	if reached == nil {
		reached = map[*pkgScope]bool{}
		var walk func(*pkgScope)
		walk = func(current *pkgScope) {
			if current != nil && !reached[current] {
				reached[current] = true
				for _, imported := range current.imports {
					walk(imported)
				}
			}
		}
		walk(scope)
		if packageReach == nil {
			packageReach = map[*pkgScope]map[*pkgScope]bool{}
		}
		packageReach[scope] = reached
	}
	return want != nil && reached[want]
}

// packageReach has the answers of packageReaches until an import is added.
var packageReach map[*pkgScope]map[*pkgScope]bool

func (s *pkgScope) addImport(imported *pkgScope) {
	s.imports = append(s.imports, imported)
	packageReach = nil
}

func packageDependsOn(scope *pkgScope, full string) bool {
	// A public export view shares its package's name and imports the package
	// itself, so visited scopes are tracked by identity, not by name.
	seen := map[*pkgScope]bool{}
	var walk func(*pkgScope) bool
	walk = func(current *pkgScope) bool {
		if current == nil || seen[current] {
			return false
		}
		seen[current] = true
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
