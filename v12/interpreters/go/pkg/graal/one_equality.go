package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// rejectSecondEquality refuses an unnamed `PartialEq Self` beside an Eq for the
// same type, also where one of the two comes from another package (spec
// 14.1.5). The checker says so for checked code. Implementations with bounds
// may cover different types, so they are left alone here.
func rejectSecondEquality(filename string, added []*ast.ImplementationDefinition, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	for _, impl := range added {
		name, key := equalityOf(impl, structs, ifaces)
		if name == "" {
			continue
		}
		for _, other := range interfaceImplTemplates {
			if other.definition == impl {
				break // the later one of the two is at fault
			}
			if second, otherKey := equalityOf(other.definition, other.structs, other.ifaces); second != "" && second != name && otherKey == key {
				place := ""
				if other.home != nil && (activeGlobals == nil || other.home != activeGlobals.home) {
					place = " in " + other.home.full
				}
				return placeError(filename, impl, fmt.Errorf("%s already has an equality (%s%s): Eq includes PartialEq, so keep one of the two or give this one a name (spec 14.1.5)",
					ast.TypeLabel(impl.TargetType), second, place))
			}
		}
	}
	return nil
}

// equalityOf names the interface by which an implementation without type
// parameters gives its type an equality with itself, and the type.
func equalityOf(impl *ast.ImplementationDefinition, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (iface, key string) {
	if impl == nil || impl.InterfaceName == nil || impl.ImplName != nil || len(impl.GenericParams) != 0 {
		return "", ""
	}
	layout := ifaceNamed(impl.InterfaceName.Name, ifaces, structs)
	if layout == nil || layout.name != "Eq" && layout.name != "PartialEq" {
		return "", ""
	}
	target, err := resolveTypeEnv(impl.TargetType, structs, ifaces, nil)
	if err != nil {
		return "", ""
	}
	if layout.name == "PartialEq" {
		if len(impl.InterfaceArgs) != 1 {
			return "", ""
		}
		if other, err := resolveTypeEnv(impl.InterfaceArgs[0], structs, ifaces, map[string]valType{"Self": target}); err != nil || !other.same(target) {
			return "", ""
		}
	}
	return layout.name, typeKey(target)
}
