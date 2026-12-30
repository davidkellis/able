package graal

import (
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// implementationMethodPrefix marks the exported name of a method that a
// package's implementations give to values. It is kept apart from a function
// or an inherent method of the same name.
const implementationMethodPrefix = "$impl$"

// implementationMethodExports lists the methods of the implementations that
// scope declares at home (spec 13.5). Each has its contracts: the package of the
// interface, and the struct that the implementation is for (see offeredTarget).
// Code sees the implementation when it depends on that package.
func implementationMethodExports(scope *pkgScope) map[string][]string {
	contracts := map[string]map[string]bool{}
	for _, template := range interfaceImplTemplates {
		if template.home != scope || !offersImplementation(template) {
			continue
		}
		contract := interfacePackage(namedInterface(template)) + ":" + offeredTarget(template)
		interfaceMembers(namedInterface(template), map[*ifaceLayout]bool{}, func(owner *ifaceLayout, sig *ast.FunctionSignature) bool {
			if len(sig.Params) != 0 && interfaceSelfType(paramTypeExpr(sig.Params[0]), owner) {
				if contracts[sig.Name.Name] == nil {
					contracts[sig.Name.Name] = map[string]bool{}
				}
				contracts[sig.Name.Name][contract] = true
			}
			return false
		})
	}
	exports := map[string][]string{}
	for name, packages := range contracts {
		exports[name] = sortedNames(packages)
	}
	return exports
}

func offersImplementation(template *interfaceImplTemplate) bool {
	definition := template.definition
	return definition != nil && definition.ImplName == nil && !definition.IsPrivate && namedInterface(template) != nil &&
		homeImplementation(template.home, definition)
}

// namedInterface is the interface an implementation names. A generic alias
// (`type Add L R = kernel.Add L R`) leaves template.iface unset until the
// implementation is applied.
func namedInterface(template *interfaceImplTemplate) *ifaceLayout {
	if template.iface != nil || template.definition == nil || template.definition.InterfaceName == nil {
		return template.iface
	}
	defer currentTypes().activate()
	template.types.activate()
	return openInterfaceNamed(template.definition.InterfaceName.Name, template.ifaces, template.structs)
}

// offeredTarget names the struct of its own package that an implementation is
// for, or is "*" when values of several types can have it.
func offeredTarget(template *interfaceImplTemplate) string {
	if template.home == nil || template.home.ast == nil { // such as a program that is one source
		return "*"
	}
	site := template.home.types.globals
	if site == nil {
		return "*"
	}
	names := methodTargetBaseNames(&methodTarget{target: template.definition.TargetType, site: site, types: template.home.types})
	name := names[len(names)-1]
	if name == "" || strings.Trim(name, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_") != "" {
		return "*"
	}
	for _, statement := range template.home.ast.Body {
		if definition, ok := statement.(*ast.StructDefinition); ok && definition.ID != nil && definition.ID.Name == name {
			return name
		}
	}
	return "*"
}

func interfacePackage(layout *ifaceLayout) string {
	if layout.home == nil {
		return kernelPackage
	}
	return layout.home.full
}

// implementationMethodExport reports a method that implementationMethodExports
// lists, and whether an interface declares it with type parameters.
func implementationMethodExport(scope *pkgScope, name string) (found, generic bool) {
	for _, template := range interfaceImplTemplates {
		if template.home != scope || !offersImplementation(template) {
			continue
		}
		interfaceMembers(namedInterface(template), map[*ifaceLayout]bool{}, func(_ *ifaceLayout, sig *ast.FunctionSignature) bool {
			if sig.Name.Name == name {
				found, generic = true, generic || len(sig.GenericParams) != 0
			}
			return false
		})
	}
	return found, generic
}

// openMemberContracts lists the packages, among the ones that home depends on,
// whose interfaces have a method of this name: the implementations of a value's
// own package for them are in scope. Those for the kernel's interfaces are in
// scope everywhere, so the kernel, which home may not have loaded, is left out.
func openMemberContracts(home *pkgScope, name string) []string {
	if home == nil || !home.dynamicSource {
		return nil
	}
	reached, packages := map[*pkgScope]bool{}, map[string]bool{}
	layouts := map[*ifaceLayout]bool{}
	var walk func(*pkgScope)
	walk = func(scope *pkgScope) {
		if scope == nil || reached[scope] {
			return
		}
		reached[scope] = true
		for _, layout := range scope.ifaces {
			layouts[layout] = true
		}
		for _, imported := range scope.imports {
			walk(imported)
		}
	}
	walk(home)
	for layout := range layouts {
		if layout != nil && layout.home != nil && layout.home.full != kernelPackage && reached[layout.home] &&
			interfaceDeclares(layout, name, map[*ifaceLayout]bool{}) {
			packages[interfacePackage(layout)] = true
		}
	}
	return sortedNames(packages)
}

// implementingPackages lists the packages of this program with an
// implementation that has a method of this name.
func implementingPackages(name string, packages map[string]bool) {
	for _, template := range interfaceImplTemplates {
		if template.home != nil && !packages[template.home.full] &&
			interfaceDeclares(namedInterface(template), name, map[*ifaceLayout]bool{}) {
			packages[template.home.full] = true
		}
	}
}

func sortedNames(names map[string]bool) []string {
	sorted := make([]string, 0, len(names))
	for name := range names {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)
	return sorted
}

func joinedLines(names []string) string { return "\n" + strings.Join(names, "\n") + "\n" }
