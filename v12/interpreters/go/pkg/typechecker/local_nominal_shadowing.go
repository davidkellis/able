package typechecker

import "able/interpreter-go/pkg/ast"

// localNominalNames collects the structs and unions a module declares.
func localNominalNames(module *ast.Module) map[string]struct{} {
	names := map[string]struct{}{}
	if module == nil {
		return names
	}
	for _, stmt := range module.Body {
		switch def := stmt.(type) {
		case *ast.StructDefinition:
			if def.ID != nil && def.ID.Name != "" {
				names[def.ID.Name] = struct{}{}
			}
		case *ast.UnionDefinition:
			if def.ID != nil && def.ID.Name != "" {
				names[def.ID.Name] = struct{}{}
			}
		}
	}
	return names
}

// shadowedForeignImplementation reports an implementation from another
// package whose target is a struct or union named like one this module
// declares. Nominal types are keyed by name here, but the module's own
// declaration shadows the foreign type (spec 6.12.0: a package's `struct
// IndexError` is not the kernel's), so the foreign implementation is for a
// different type.
func (c *Checker) shadowedForeignImplementation(spec ImplementationSpec) bool {
	if len(c.localNominalNames) == 0 || ownIdentity(spec.Target) {
		return false
	}
	name := implementationTargetNominalName(spec.Target)
	if name == "" {
		return false
	}
	_, shadowed := c.localNominalNames[name]
	return shadowed
}

func implementationTargetNominalName(target Type) string {
	switch t := target.(type) {
	case StructType:
		return t.StructName
	case StructInstanceType:
		return t.StructName
	case UnionType:
		return t.UnionName
	case AppliedType:
		return implementationTargetNominalName(t.Base)
	}
	return ""
}
