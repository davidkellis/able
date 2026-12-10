package interpreter

import (
	"strings"
	"sync"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Method-set visibility (§9.4). An inherent method is a candidate for
// `receiver.name(...)` when its methods block is declared in the package that
// defines the receiver's type (the kernel for primitives and kernel types), in
// the calling package, in a package the call site imports in any form, or in a
// dependency of an imported package that re-exports the type. The method's
// name need not be in scope; free functions still require their names.

const kernelPackageName = "able.kernel"

// methodImportScope records imports for method-set visibility. Package-level
// imports apply to the whole package; imports inside functions or blocks
// apply only beneath the environment that evaluated them.
type methodImportScope struct {
	mu       sync.RWMutex
	packages map[string]map[string]bool
	blocks   map[*runtime.Environment]map[string]bool
	// declared maps nominal type declarations to their declaring package.
	declared map[ast.Node]string
}

func (i *Interpreter) recordTypeDeclaration(node ast.Node, env *runtime.Environment) {
	pkg, isPackageEnv := i.packageNamesByEnv[env]
	if !isPackageEnv || node == nil {
		return
	}
	if i.methodImports == nil {
		i.methodImports = &methodImportScope{}
	}
	scope := i.methodImports
	scope.mu.Lock()
	if scope.declared == nil {
		scope.declared = make(map[ast.Node]string)
	}
	scope.declared[node] = pkg
	scope.mu.Unlock()
}

func (i *Interpreter) recordMethodSetImport(env *runtime.Environment, imported string) {
	if imported == "" || env == nil {
		return
	}
	if i.methodImports == nil {
		i.methodImports = &methodImportScope{}
	}
	scope := i.methodImports
	scope.mu.Lock()
	var changed bool
	if pkg, isPackageEnv := i.packageNamesByEnv[env]; isPackageEnv {
		if scope.packages == nil {
			scope.packages = make(map[string]map[string]bool)
		}
		set := scope.packages[pkg]
		if set == nil {
			set = make(map[string]bool)
			scope.packages[pkg] = set
		}
		changed = !set[imported]
		set[imported] = true
	} else {
		if scope.blocks == nil {
			scope.blocks = make(map[*runtime.Environment]map[string]bool)
		}
		set := scope.blocks[env]
		if set == nil {
			set = make(map[string]bool)
			scope.blocks[env] = set
		}
		changed = !set[imported]
		set[imported] = true
	}
	scope.mu.Unlock()
	if changed {
		i.invalidateMethodCache()
	}
}

// blockMethodImports returns packages imported by enclosing block scopes of
// env, or nil when there are none. Results depending on them are not cached.
func (i *Interpreter) blockMethodImports(env *runtime.Environment) map[string]bool {
	scope := i.methodImports
	if scope == nil {
		return nil
	}
	scope.mu.RLock()
	defer scope.mu.RUnlock()
	if len(scope.blocks) == 0 {
		return nil
	}
	var out map[string]bool
	for current := env; current != nil; current = current.Parent() {
		if _, isPackageEnv := i.packageNamesByEnv[current]; isPackageEnv {
			break
		}
		for pkg := range scope.blocks[current] {
			if out == nil {
				out = make(map[string]bool)
			}
			out[pkg] = true
		}
	}
	return out
}

func (i *Interpreter) packageImports(pkg string) map[string]bool {
	scope := i.methodImports
	if scope == nil {
		return nil
	}
	scope.mu.RLock()
	defer scope.mu.RUnlock()
	set := scope.packages[pkg]
	if len(set) == 0 {
		return nil
	}
	snapshot := make(map[string]bool, len(set))
	for name := range set {
		snapshot[name] = true
	}
	return snapshot
}

// inherentMethodVisible applies the visibility rule to one inherent method of
// the type named typeName.
func (i *Interpreter) inherentMethodVisible(fn *runtime.FunctionValue, typeName, callerPkg string, blockImports map[string]bool) bool {
	if fn == nil || fn.MethodSet == nil || fn.Closure == nil {
		return true
	}
	declPkg := i.packageNameForEnvironment(fn.Closure)
	if declPkg == "" || callerPkg == "" || declPkg == callerPkg || declPkg == kernelPackageName {
		return true
	}
	if i.packageDeclaresType(declPkg, typeName) || blockImports[declPkg] {
		return true
	}
	imports := i.packageImports(callerPkg)
	if imports[declPkg] {
		return true
	}
	for imported := range imports {
		if i.packageReexportsTypeFrom(imported, typeName, declPkg) {
			return true
		}
	}
	return false
}

// packageDeclaresType reports whether pkg itself declares the nominal type
// (a binding of another package's type does not count).
func (i *Interpreter) packageDeclaresType(pkg, typeName string) bool {
	value, ok := i.packageRegistry[pkg][typeName]
	if !ok {
		return false
	}
	node, name := nominalDefinition(value)
	if node == nil || name != typeName {
		return false
	}
	scope := i.methodImports
	if scope == nil {
		return false
	}
	scope.mu.RLock()
	defer scope.mu.RUnlock()
	return scope.declared[node] == pkg
}

// packageReexportsTypeFrom reports whether pkg exposes typeName without
// declaring it and depends, directly or transitively, on declPkg.
func (i *Interpreter) packageReexportsTypeFrom(pkg, typeName, declPkg string) bool {
	if !i.packageExposesType(pkg, typeName) || i.packageDeclaresType(pkg, typeName) {
		return false
	}
	seen := map[string]bool{pkg: true}
	pending := []string{pkg}
	for len(pending) > 0 {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		for dep := range i.packageImports(current) {
			if dep == declPkg {
				return true
			}
			if !seen[dep] {
				seen[dep] = true
				pending = append(pending, dep)
			}
		}
	}
	return false
}

func (i *Interpreter) packageExposesType(pkg, typeName string) bool {
	for _, value := range i.packageRegistry[pkg] {
		if nominalDefinitionName(value) == typeName {
			return true
		}
	}
	if alias, ok := i.typeAliases[typeName]; ok && alias != nil {
		if _, ok := i.packageRegistry[pkg][typeName]; ok {
			return true
		}
	}
	prefix := pkg + "."
	for fq, target := range reexportedSymbols {
		if strings.HasPrefix(fq, prefix) && strings.HasSuffix(target, "."+typeName) {
			return true
		}
	}
	return false
}

func nominalDefinitionName(value runtime.Value) string {
	_, name := nominalDefinition(value)
	return name
}

func nominalDefinition(value runtime.Value) (ast.Node, string) {
	switch v := value.(type) {
	case *runtime.StructDefinitionValue:
		if v != nil && v.Node != nil && v.Node.ID != nil {
			return v.Node, v.Node.ID.Name
		}
	case runtime.StructDefinitionValue:
		if v.Node != nil && v.Node.ID != nil {
			return v.Node, v.Node.ID.Name
		}
	case *runtime.UnionDefinitionValue:
		if v != nil && v.Node != nil && v.Node.ID != nil {
			return v.Node, v.Node.ID.Name
		}
	case runtime.UnionDefinitionValue:
		if v.Node != nil && v.Node.ID != nil {
			return v.Node, v.Node.ID.Name
		}
	case *runtime.InterfaceDefinitionValue:
		if v != nil && v.Node != nil && v.Node.ID != nil {
			return v.Node, v.Node.ID.Name
		}
	case runtime.InterfaceDefinitionValue:
		if v.Node != nil && v.Node.ID != nil {
			return v.Node, v.Node.ID.Name
		}
	}
	return nil, ""
}

// visibleInherentCallable filters an inherent method family to its visible
// members.
func (i *Interpreter) visibleInherentCallable(method runtime.Value, typeName, callerPkg string, blockImports map[string]bool) runtime.Value {
	switch fn := method.(type) {
	case *runtime.FunctionValue:
		if i.inherentMethodVisible(fn, typeName, callerPkg, blockImports) {
			return fn
		}
		return nil
	case *runtime.FunctionOverloadValue:
		if fn == nil {
			return nil
		}
		kept := make([]*runtime.FunctionValue, 0, len(fn.Overloads))
		for _, entry := range fn.Overloads {
			if i.inherentMethodVisible(entry, typeName, callerPkg, blockImports) {
				kept = append(kept, entry)
			}
		}
		switch len(kept) {
		case 0:
			return nil
		case len(fn.Overloads):
			return fn
		case 1:
			return kept[0]
		default:
			return &runtime.FunctionOverloadValue{Overloads: kept}
		}
	default:
		return method
	}
}

// preferNamedFunction applies the §9.4 tie-break: a free function bound by
// name at the call site, whose receiver parameter has the receiver's nominal
// type, replaces inherent candidates with the same parameter count. Inherent
// methods reachable by name get no priority.
func (i *Interpreter) preferNamedFunction(acc *methodResolutionAccumulator, named runtime.Value, typeName string) {
	free, ok := named.(*runtime.FunctionValue)
	if !ok || free == nil || free.MethodSet != nil || typeName == "" {
		return
	}
	freeArity, freeReceiver, ok := functionReceiverShape(free)
	if !ok || freeReceiver != typeName {
		return
	}
	candidates := acc.functionCandidates
	if len(candidates) == 0 && acc.singleFunction != nil {
		candidates = []*runtime.FunctionValue{acc.singleFunction}
	}
	kept := make([]*runtime.FunctionValue, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate == free {
			continue
		}
		if candidate.MethodSet != nil {
			if arity, _, ok := functionReceiverShape(candidate); ok && arity == freeArity {
				continue
			}
		}
		kept = append(kept, candidate)
	}
	acc.singleFunction = nil
	acc.functionCandidates = nil
	for _, candidate := range kept {
		acc.addFunctionCandidate(candidate)
	}
	acc.addFunctionCandidate(free)
}

// functionReceiverShape returns a function's total parameter count (including
// an implicit shorthand receiver) and the nominal base name of its receiver
// parameter's declared type, if any.
func functionReceiverShape(fn *runtime.FunctionValue) (int, string, bool) {
	decl, ok := fn.Declaration.(*ast.FunctionDefinition)
	if !ok || decl == nil {
		return 0, "", false
	}
	if decl.IsMethodShorthand {
		return len(decl.Params) + 1, "", true
	}
	if len(decl.Params) == 0 || decl.Params[0] == nil {
		return len(decl.Params), "", true
	}
	return len(decl.Params), typeExpressionBaseName(decl.Params[0].ParamType), true
}

func typeExpressionBaseName(expr ast.TypeExpression) string {
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t != nil && t.Name != nil {
			return t.Name.Name
		}
	case *ast.GenericTypeExpression:
		if t != nil {
			return typeExpressionBaseName(t.Base)
		}
	}
	return ""
}

func (i *Interpreter) methodReceiverTypeName(receiver runtime.Value, nominal string, hasNominal bool, info *typeInfo, hasInfo *bool, loaded *bool) string {
	if hasNominal {
		return nominal
	}
	if i.ensureMethodReceiverTypeInfo(receiver, info, hasInfo, loaded) {
		return info.name
	}
	return ""
}

// declaredInPackage reports whether every function of callable is declared
// in pkg. A private method stays usable inside its declaring package (spec
// 9.4, 13.5).
func (i *Interpreter) declaredInPackage(callable runtime.Value, pkg string) bool {
	if pkg == "" {
		return false
	}
	declared := func(fn *runtime.FunctionValue) bool {
		return fn != nil && fn.Closure != nil && i.packageNameForEnvironment(fn.Closure) == pkg
	}
	switch fn := callable.(type) {
	case *runtime.FunctionValue:
		return declared(fn)
	case *runtime.FunctionOverloadValue:
		if fn == nil || len(fn.Overloads) == 0 {
			return false
		}
		for _, entry := range fn.Overloads {
			if !declared(entry) {
				return false
			}
		}
		return true
	}
	return false
}

// checkPrivateMethodFrom rejects a private method called from outside its
// declaring package.
func (i *Interpreter) checkPrivateMethodFrom(callerPkg, funcName, context string, callable runtime.Value) error {
	if i.declaredInPackage(callable, callerPkg) {
		return nil
	}
	return checkPrivateMethod(funcName, context, callable)
}
