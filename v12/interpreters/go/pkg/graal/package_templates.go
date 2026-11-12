package graal

import "fmt"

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
		if prior := dst.types.aliases[local]; prior != nil && prior != target || dst.types.aliasTemplates[local] != nil {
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
