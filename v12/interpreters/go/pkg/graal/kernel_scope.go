package graal

import (
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// kernelLoadNames are the kernel's names a module can use only with the
// kernel loaded. The rest (Array, Channel, Mutex, the errors, host bridges)
// the single-file path supplies itself, or fails and falls back to loading.
var kernelLoadNames = nameSet(`
	Display Clone Default PartialEq Eq PartialOrd Ord Hasher Hash Awaitable
	Add Sub Mul Div Rem Neg Not BitAnd BitOr BitXor Shl Shr Numeric
	Iterator Iterable Extend Indexed Pair Partition MapEntry
	ArrayIterator I32RangeIterator HashMapEntries MapAdapter FilterAdapter
	FilterMapAdapter TakeAdapter DropAdapter TakeWhileAdapter DropWhileAdapter
	ZipAdapter EnumerateAdapter ChainAdapter StepByAdapter ScanAdapter InspectAdapter
	Less Equal Greater Ordering HashMap Ratio Range RangeFactory KernelHasher
	AwaitWaker AwaitRegistration ArrayHandle HashMapHandle ChannelHandle MutexHandle
	ratio_from_float string_bytes_equal Failure`)

func nameSet(names string) map[string]bool {
	set := map[string]bool{}
	for _, name := range strings.Fields(names) {
		set[name] = true
	}
	return set
}

// referencesKernelScope reports a module that uses a kernel name it does not
// declare, so it needs the kernel.
func referencesKernelScope(module *ast.Module) bool {
	if module == nil {
		return false
	}
	declared := declaredNames(module.Body)
	found := false
	// Walk visits every node; once a reference is found, later nodes must
	// not clear it.
	ast.Walk(module, func(node ast.Node) bool {
		if found {
			return false
		}
		switch n := node.(type) {
		case *ast.Identifier:
			found = kernelLoadNames[n.Name] && !declared[n.Name]
		case *ast.FunctionCall:
			// A partial application of `same` binds the kernel's function.
			if id, ok := n.Callee.(*ast.Identifier); ok && id != nil && id.Name == "same" {
				found = len(n.Arguments) == 1 && !declared[id.Name]
			}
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

// linkKernelScope binds every public name of the kernel that a package
// neither declares nor imports (spec 6.12.0). A binding alone emits no code.
func linkKernelScope(scope *pkgScope, units map[string]*pkgScope) error {
	if scope.full == kernelPackage || scope.ast == nil {
		return nil
	}
	kernel := publicPackageScope(units[kernelPackage])
	if kernel == nil {
		return nil
	}
	// The kernel's implementations (the primitive ones) are visible wherever
	// its interfaces are, as with an import.
	if !slices.Contains(scope.imports, kernel) {
		scope.addImport(kernel)
	}
	declared := declaredNames(scope.ast.Body)
	for _, name := range kernelScopeNames(units[kernelPackage].ast) {
		// bindKernelBridges handles the host bridges.
		if strings.HasPrefix(name, "__able_") || declared[name] || scope.names(name) || len(activeGlobals.ambiguous[name]) != 0 {
			continue
		}
		if err := exportOne(scope, kernel, name, name); err != nil {
			return err
		}
		scope.kernelNames[name] = true
	}
	return nil
}

// names reports whether an import bound the name to a declaration.
func (scope *pkgScope) names(name string) bool {
	types := &scope.types
	return types.aliases[name] != nil || types.aliasTemplates[name] != nil ||
		types.structTemplates[name] != nil || types.unions[name] != nil || types.unionTemplates[name] != nil ||
		scope.structs[name] != nil || scope.ifaces[name] != nil || scope.aliases[name] != nil ||
		scope.generics[name] != nil || scope.fnByName[name] != nil ||
		types.globals != nil && (types.globals.byName[name] != nil || types.globals.namedImpls[name] != nil)
}

func (scope *pkgScope) removeName(name string) {
	delete(scope.types.aliases, name)
	delete(scope.types.aliasHomes, name)
	delete(scope.types.aliasTemplates, name)
	delete(scope.types.structTemplates, name)
	delete(scope.types.unions, name)
	delete(scope.types.unionTemplates, name)
	delete(scope.structs, name)
	delete(scope.ifaces, name)
	delete(scope.generics, name)
	delete(scope.fnByName, name)
	delete(scope.errorExports, name)
}

func kernelScopeNames(kernel *ast.Module) []string {
	private, seen := privateNames(kernel), map[string]bool{}
	var names []string
	for _, stmt := range kernel.Body {
		name, ok := declarationName(stmt)
		if ok && !private[name] && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names
}

func declaredNames(body []ast.Statement) map[string]bool {
	names := map[string]bool{}
	for _, stmt := range body {
		if name, ok := declarationName(stmt); ok {
			names[name] = true
		}
		if value, ok := stmt.(*ast.AssignmentExpression); ok {
			for _, id := range globalPatternNames(value.Left) {
				names[id.Name] = true
			}
		}
	}
	return names
}

func declarationName(stmt ast.Statement) (string, bool) {
	var id *ast.Identifier
	switch def := stmt.(type) {
	case *ast.InterfaceDefinition:
		id = def.ID
	case *ast.StructDefinition:
		id = def.ID
	case *ast.UnionDefinition:
		id = def.ID
	case *ast.TypeAliasDefinition:
		id = def.ID
	case *ast.FunctionDefinition:
		id = def.ID
	case *ast.ImplementationDefinition:
		id = def.ImplName
	case *ast.ExternFunctionBody:
		if def.Signature != nil {
			id = def.Signature.ID
		}
	}
	if id == nil {
		return "", false
	}
	return id.Name, true
}

// bindKernelBridges puts the kernel's host bridges in scope for a package
// that does not declare or import the same names.
func bindKernelBridges(scope *globalScope, module *ast.Module, units map[string]*pkgScope) {
	kernel := units[kernelPackage]
	if kernel == nil || kernel.types.globals == nil {
		return
	}
	declared := declaredNames(module.Body)
	for _, name := range kernelScopeNames(kernel.ast) {
		canonical := kernel.types.globals.bridgeNames[name]
		if canonical == "" || declared[name] || len(scope.ambiguous[name]) != 0 || scope.functionNames[name] || scope.bridgeNames[name] != "" {
			continue
		}
		if scope.bridgeNames == nil {
			scope.bridgeNames = map[string]string{}
		}
		scope.bridgeNames[name] = canonical
	}
}
