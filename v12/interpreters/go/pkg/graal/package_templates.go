package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

var allFunctionSpecs map[string]*fnSig

// Type arguments are resolved in the caller; template bodies and constraints
// are resolved in their defining package, including its private aliases.
func setTemplateHomes(scope *pkgScope) {
	if scope.full == "able.kernel" {
		kernelHashScope = scope
	}
	if scope.full == "able.collections.map" {
		mapLiteralInterface = scope.ifaces["Map"]
	}
	setMethodTargetHomes(scope)
	for name := range scope.types.aliases {
		if scope.types.aliasHomes[name] == nil {
			scope.types.aliasHomes[name] = scope
		}
	}
	for _, template := range scope.types.aliasTemplates {
		if template.home == nil {
			template.home = scope
		}
	}
	for _, template := range scope.types.structTemplates {
		if template.home == nil {
			template.home = scope
		}
	}
	for _, template := range scope.types.unionTemplates {
		if template.home == nil {
			template.home = scope
		}
	}
}

func exportAlias(dst, src *pkgScope, name, local string) (bool, error) {
	if target := src.types.aliases[name]; target != nil {
		if prior := dst.types.aliases[local]; prior != nil && sameAliasDeclaration(dst, local, src, name) {
			return true, nil
		} else if prior != nil && prior != target || dst.types.aliasTemplates[local] != nil {
			return true, fmt.Errorf("%s: imported type alias %s conflicts with an existing name", dst.full, local)
		}
		dst.types.aliases[local] = target
		dst.types.aliasHomes[local] = src.types.aliasHomes[name]
		return true, nil
	}
	if template := src.types.aliasTemplates[name]; template != nil {
		if prior := dst.types.aliasTemplates[local]; dst.types.aliases[local] != nil || prior != nil && prior != template {
			return true, fmt.Errorf("%s: imported type alias %s conflicts with an existing name", dst.full, local)
		}
		dst.types.aliasTemplates[local] = template
		return true, nil
	}
	return false, nil
}

// sameAliasDeclaration reports aliases of two packages that stand for one
// declaration: `type Numeric = KernelNumeric` of two libraries (spec 4.7).
func sameAliasDeclaration(left *pkgScope, leftName string, right *pkgScope, rightName string) bool {
	a, b := aliasedDeclaration(left, leftName), aliasedDeclaration(right, rightName)
	return a != nil && a == b
}

func aliasedDeclaration(scope *pkgScope, name string) any {
	for depth := 0; scope != nil && depth < 32; depth++ {
		target := scope.types.aliases[name]
		if target == nil {
			return namedDeclaration(scope, name)
		}
		simple, ok := target.(*ast.SimpleTypeExpression)
		if !ok || simple.Name == nil {
			return nil
		}
		if home := scope.types.aliasHomes[name]; home != nil {
			scope = home
		}
		if simple.Name.Name == name {
			return namedDeclaration(scope, name)
		}
		name = simple.Name.Name
	}
	return nil
}

func namedDeclaration(scope *pkgScope, name string) any {
	if iface := scope.ifaces[name]; iface != nil {
		return iface
	}
	if layout := scope.structs[name]; layout != nil {
		return layout
	}
	if template := scope.types.structTemplates[name]; template != nil {
		return template
	}
	if template := scope.types.unionTemplates[name]; template != nil {
		return template
	}
	if union := scope.types.unions[name]; union != nil {
		return union.className
	}
	return name // a built-in type
}
