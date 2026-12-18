package graal

import "able/interpreter-go/pkg/ast"

// referencesKernelResidentInterface reports a module that names a
// kernel-resident interface it does not declare, so it needs the kernel.
func referencesKernelResidentInterface(module *ast.Module) bool {
	if module == nil {
		return false
	}
	resident := map[string]bool{}
	for _, name := range kernelResidentInterfaces {
		resident[name] = true
	}
	for _, stmt := range module.Body {
		if def, ok := stmt.(*ast.InterfaceDefinition); ok && def.ID != nil {
			delete(resident, def.ID.Name)
		}
	}
	found := false
	// Walk visits every node; once a reference is found, later nodes must
	// not clear it.
	ast.Walk(module, func(node ast.Node) bool {
		if found {
			return false
		}
		switch n := node.(type) {
		case *ast.SimpleTypeExpression:
			found = n.Name != nil && resident[n.Name.Name]
		case *ast.ImplementationDefinition:
			found = n.InterfaceName != nil && resident[n.InterfaceName.Name]
		case *ast.MemberAccessExpression:
			// A static call on a primitive type name (`i32.default()`)
			// reaches the kernel's implementations.
			if id, ok := n.Object.(*ast.Identifier); ok && id != nil {
				found = primitiveTypeNames[id.Name]
			}
		}
		return !found
	})
	return found
}

var primitiveTypeNames = map[string]bool{
	"i8": true, "i16": true, "i32": true, "i64": true, "i128": true,
	"u8": true, "u16": true, "u32": true, "u64": true, "u128": true,
	"f32": true, "f64": true, "bool": true, "char": true, "String": true,
}

// linkKernelResidentInterfaces binds the kernel-resident interfaces a
// package neither declares nor imports, as if it imported them by name.
// Error and the standard errors, also kernel names, are already ambient in
// every package (addBuiltinErrors); the kernel's IndexError, RangeError,
// ParseError, Span and MatchError share those runtime classes
// (kernel_error_identity.go), so they are not bound here.
func linkKernelResidentInterfaces(scope *pkgScope, units map[string]*pkgScope) error {
	if scope.full == "able.kernel" || scope.ast == nil {
		return nil
	}
	kernel := publicPackageScope(units["able.kernel"])
	if kernel == nil {
		return nil
	}
	declared := map[string]bool{}
	for _, stmt := range scope.ast.Body {
		switch def := stmt.(type) {
		case *ast.InterfaceDefinition:
			if def.ID != nil {
				declared[def.ID.Name] = true
			}
		case *ast.StructDefinition:
			if def.ID != nil {
				declared[def.ID.Name] = true
			}
		case *ast.UnionDefinition:
			if def.ID != nil {
				declared[def.ID.Name] = true
			}
		case *ast.TypeAliasDefinition:
			if def.ID != nil {
				declared[def.ID.Name] = true
			}
		}
	}
	// The kernel's implementations of these interfaces (the primitive ones)
	// are visible wherever the interfaces are, as with an import.
	imported := false
	for _, dep := range scope.imports {
		if dep == kernel {
			imported = true
		}
	}
	if !imported {
		scope.imports = append(scope.imports, kernel)
	}
	for _, name := range kernelResidentInterfaces {
		if declared[name] || scope.ifaces[name] != nil || scope.types.aliases[name] != nil {
			continue
		}
		if err := exportOne(scope, kernel, name, name); err != nil {
			continue // an imported binding of the same name takes precedence
		}
	}
	for _, name := range kernelScopeTypes {
		if declared[name] || scope.types.structTemplates[name] != nil || scope.types.aliases[name] != nil {
			continue
		}
		if err := exportOne(scope, kernel, name, name); err != nil {
			continue
		}
	}
	return nil
}

// kernelScopeTypes are the kernel's iteration types, in scope in every
// package as the interfaces are (spec 6.12.0).
var kernelScopeTypes = []string{
	"IteratorEnd", "Indexed", "Pair", "Partition", "MapEntry", "ArrayIterator",
	"I32RangeIterator", "MapAdapter", "FilterAdapter", "FilterMapAdapter",
	"TakeAdapter", "DropAdapter", "TakeWhileAdapter", "DropWhileAdapter",
	"ZipAdapter", "EnumerateAdapter", "ChainAdapter", "StepByAdapter",
	"ScanAdapter", "InspectAdapter",
}
