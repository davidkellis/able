package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// qualifiedTypeDiagnostics reports qualified type names (`lib.Nope`) in
// signatures and declarations that the imported package does not export
// (spec 13.5). A name whose qualifier no top-level import binds is left to
// the check of the block whose import may bind it.
func (c *Checker) qualifiedTypeDiagnostics(module *ast.Module) []Diagnostic {
	var diags []Diagnostic
	local := map[string]bool{}
	ast.Walk(module, func(node ast.Node) bool {
		if imp, ok := node.(*ast.ImportStatement); ok {
			local[lastImportSegment(imp.PackagePath)] = true
			if imp.Alias != nil {
				local[imp.Alias.Name] = true
			}
		}
		return true
	})
	for _, imp := range module.Imports {
		if imp != nil && imp.Alias != nil {
			delete(local, imp.Alias.Name)
		} else if imp != nil {
			delete(local, lastImportSegment(imp.PackagePath))
		}
	}
	ast.Walk(module, func(node ast.Node) bool {
		simple, ok := node.(*ast.SimpleTypeExpression)
		if !ok || simple.Name == nil || simple.Name.Name == dynamicPackageName || c.unknownTypes[simple] {
			return true
		}
		dot := strings.LastIndexByte(simple.Name.Name, '.')
		if dot <= 0 || local[simple.Name.Name[:dot]] {
			return true
		}
		owner, _ := c.global.Lookup(simple.Name.Name[:dot])
		pkg, ok := owner.(PackageType)
		if !ok || pkg.Symbols == nil {
			return true
		}
		name := simple.Name.Name[dot+1:]
		if pkg.Symbols[name] == nil {
			diags = append(diags, Diagnostic{Message: "typechecker: " + missingPackageSymbol(pkg, name, "type"), Node: simple})
		}
		return true
	})
	return diags
}

func (c *Checker) unknownStructMessage(env *Environment, name string) string {
	if dot := strings.LastIndexByte(name, '.'); dot > 0 {
		if owner, _ := env.Lookup(name[:dot]); owner != nil {
			if pkg, ok := owner.(PackageType); ok && pkg.PrivateSymbols[name[dot+1:]] != nil {
				return "typechecker: " + missingPackageSymbol(pkg, name[dot+1:], "struct")
			}
		}
	}
	return fmt.Sprintf("typechecker: unknown struct '%s'", name) + packageHint(env, name) + foreignWord(name)
}

// missingImplementationMessage explains `s: Show := value` where no
// implementation of Show for the value's type is in scope here ("" for any
// other pattern): narrowing advice would not help.
func (c *Checker) missingImplementationMessage(pattern ast.Pattern, value Type) string {
	typed, ok := pattern.(*ast.TypedPattern)
	if !ok || nominalBaseName(value) == "" {
		return ""
	}
	if _, _, view := interfaceFromType(value); view {
		return ""
	}
	if _, union := unionName(value); union {
		return ""
	}
	annotation := c.resolveTypeReference(typed.TypeAnnotation)
	iface, args, ok := interfaceFromType(annotation)
	if !ok {
		return ""
	}
	advice := "no implementation that applies to it is in scope (spec 13.5)"
	if hint := c.hiddenImplementationHint(value, iface, args); hint != "" {
		advice = hint
	} else if _, detail := c.typeImplementsInterface(value, iface, args); detail != "" {
		advice = detail
	} else if detail := c.onlyUnionImplements(value, iface); detail != "" {
		advice = detail
	}
	return fmt.Sprintf("typechecker: %s does not implement %s here: %s", typeName(value), typeName(annotation), advice)
}

// unknownInterfaceMessage explains the interface name of an impl that means
// nothing; with a package before the dot, which of the two is unknown.
func unknownInterfaceMessage(env *Environment, name string) string {
	if dot := strings.LastIndexByte(name, '.'); dot > 0 {
		owner, _ := env.Lookup(name[:dot])
		if pkg, ok := owner.(PackageType); ok {
			return missingPackageSymbol(pkg, name[dot+1:], "interface")
		}
		return fmt.Sprintf("unknown package '%s' in %s: import it first", name[:dot], name)
	}
	return fmt.Sprintf("impl references unknown interface '%s'", name) + similarInterfaceNote(env, name)
}

func missingPackageSymbol(pkg PackageType, name, kind string) string {
	if pkg.PrivateSymbols[name] != nil {
		return fmt.Sprintf("package '%s' symbol '%s' is private", pkg.Package, name)
	}
	return fmt.Sprintf("package '%s' has no %s '%s'", pkg.Package, kind, name)
}

// lookupTypeName finds a type by name, including a package-qualified name
// (`lib.Oops`, spec 13.4) through the package alias bound by an import.
func (c *Checker) lookupTypeName(name string) (Type, bool) {
	return c.lookupScopedTypeName(c.global, name)
}

// lookupScopedTypeName finds a type name written inside a function: the
// imports of the enclosing blocks, innermost first, then env (§13.4).
func (c *Checker) lookupScopedTypeName(env *Environment, name string) (Type, bool) {
	for i := len(c.blockImports) - 1; i >= 0; i-- {
		names := c.blockImports[i].names
		for j := len(names) - 1; j >= 0; j-- {
			if typ, ok := lookupTypeNameIn(names[j], name); ok {
				return typ, true
			}
		}
	}
	return lookupTypeNameIn(env, name)
}

func lookupTypeNameIn(env *Environment, name string) (Type, bool) {
	if env == nil {
		return nil, false
	}
	if typ, ok := env.Lookup(name); ok {
		return typ, true
	}
	dot := strings.LastIndexByte(name, '.')
	if dot <= 0 || dot == len(name)-1 {
		return nil, false
	}
	owner, ok := env.Lookup(name[:dot])
	if !ok {
		return nil, false
	}
	pkg, ok := owner.(PackageType)
	if !ok {
		return nil, false
	}
	typ, ok := pkg.Symbols[name[dot+1:]]
	return typ, ok
}
