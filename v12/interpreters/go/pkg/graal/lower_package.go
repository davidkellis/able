package graal

import (
	"encoding/hex"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

type pkgScope struct {
	unavailableProducer map[string]bool
	assignmentContracts map[string]bool
	dynamicSource       bool
	types               typeScope
	full                string
	ast                 *ast.Module
	structs             map[string]*structLayout
	ifaces              map[string]*ifaceLayout
	fns                 []*fnSig
	fnByName            map[string]*fnSig
	generics            map[string]*fnSig
	specs               map[string]*fnSig
	aliases             map[string]*pkgScope
	imports             []*pkgScope
	private             map[string]bool
	errorExports        map[string]bool
	exports             *pkgScope
}

func aliasesOf(fn *fnSig) map[string]*pkgScope {
	if fn == nil || fn.home == nil {
		return nil
	}
	return fn.home.aliases
}

func compileLoadedProgram(path string, program *driver.Program, dynamicSource ...bool) ([]byte, error) {
	if program.Entry == nil || program.Entry.AST == nil {
		return nil, fmt.Errorf("%s: package has no entry", path)
	}
	if err := captureScopedProgram(program, dynamicSource...); err != nil {
		return nil, err
	}
	units := map[string]*pkgScope{}
	var order []*pkgScope
	for _, mod := range driver.KernelFirst(program.Modules) {
		if mod == nil || mod.AST == nil {
			continue
		}
		for node, path := range mod.NodeOrigins {
			sourceOrigins[node] = path
		}
		prefix := ""
		if mod.Package != program.Entry.Package {
			prefix = "p" + hex.EncodeToString([]byte(mod.Package))
		}
		scope, err := compilePackage(mod.Package, mod.AST, prefix, units)
		if err != nil {
			return nil, err
		}
		scope.dynamicSource = runtimeSourceFlag(dynamicSource) && mod.Package == program.Entry.Package
		units[mod.Package] = scope
		order = append(order, scope)
	}
	entry := units[program.Entry.Package]
	if entry == nil {
		return nil, fmt.Errorf("%s: entry package %s was not loaded", path, program.Entry.Package)
	}
	programEntry = entry
	var fns []*fnSig
	structs := map[string]*structLayout{}
	var structOrder []*structLayout
	ifaces := map[string]*ifaceLayout{}
	seenStruct := map[string]bool{}
	seenIface := map[string]bool{}
	for _, scope := range order {
		for _, fn := range scope.fns {
			if fn.home == nil {
				fn.home = scope
			}
			fns = append(fns, fn)
		}
		for name, layout := range scope.structs {
			layout = preferredRuntimeErrorLayout(layout)
			if strings.Contains(name, ".") || seenStruct[layout.className] {
				continue
			}
			seenStruct[layout.className] = true
			structs[layout.className] = layout
			structOrder = append(structOrder, layout)
		}
		for name, iface := range scope.ifaces {
			if strings.Contains(name, ".") || iface.className == "" || iface.className == errorClass || seenIface[iface.className] {
				continue
			}
			seenIface[iface.className] = true
			ifaces[iface.className] = iface
		}
	}
	return finishProgram(program.Entry.Package, fns, nil, structs, structOrder, ifaces)
}

func compilePackage(full string, module *ast.Module, prefix string, units map[string]*pkgScope) (*pkgScope, error) {
	supplyKernelPrimitiveClone(full, module)
	supplyKernelPrimitiveDisplay(full, module)
	supplyKernelHostHandles(full, module)
	previous := currentTypes()
	defer previous.activate()
	emptyTypes().activate()
	if err := prepareModuleGlobals(full, module, units); err != nil {
		return nil, err
	}
	scope := &pkgScope{types: currentTypes(), full: full, ast: module,
		structs: map[string]*structLayout{}, ifaces: map[string]*ifaceLayout{},
		fnByName: map[string]*fnSig{}, generics: map[string]*fnSig{}, specs: map[string]*fnSig{},
		aliases: map[string]*pkgScope{}, private: privateNames(module), errorExports: map[string]bool{}}
	for _, stmt := range module.Body {
		if def, ok := stmt.(*ast.InterfaceDefinition); ok && def.ID != nil && def.ID.Name == "Error" {
			scope.errorExports["Error"] = true
		}
	}
	activeGlobals.home = scope
	if err := linkImports(scope, units); err != nil {
		return nil, err
	}
	if err := linkDynamicDeclarationTypes(scope, units); err != nil {
		return nil, err
	}
	if err := validateNamedImplementationImports(scope); err != nil {
		return nil, err
	}
	if err := resolveModuleBindings(full, module); err != nil {
		return nil, err
	}
	if err := collectAliases(full, module); err != nil {
		return nil, err
	}
	ifaces, err := declareInterfaces(full, module, prefix, scope.ifaces)
	if err != nil {
		return nil, err
	}
	scope.ifaces = ifaces
	structs, _, err := collectStructs(full, module, ifaces, prefix, scope.structs)
	if err != nil {
		return nil, err
	}
	scope.structs = structs
	module = normalizeCanonicalPrimitiveClones(scope, module)
	scope.ast = module
	if err := rejectPrimitiveCloneRedefinitions(scope, module); err != nil {
		return nil, err
	}
	if err := rejectPrimitiveDisplayRedefinitions(scope, module); err != nil {
		return nil, err
	}
	if err := rejectHostHandleCapabilityRedefinitions(scope, module); err != nil {
		return nil, err
	}
	if err := defineInterfaceMethods(full, module, ifaces, structs); err != nil {
		return nil, err
	}
	fns, generics, err := collectFunctions(full, module, structs, ifaces, prefix)
	if err != nil {
		return nil, err
	}
	scope.fns = fns
	for _, fn := range fns {
		if fn.home == nil {
			setFunctionHome(fn, scope)
		}
		if fn.generic {
			continue
		}
		if prior := scope.fnByName[fn.name]; prior != nil && !sameFunctionGroup(prior, fn) {
			return nil, fmt.Errorf("%s: function %s conflicts with an imported name", full, fn.name)
		}
		scope.fnByName[fn.name] = fn
		if fn.subst != nil {
			scope.specs[fn.jvm] = fn
		}
	}
	for name, fn := range generics {
		if scope.generics[name] != nil {
			return nil, fmt.Errorf("%s: generic function %s conflicts with an imported name", full, name)
		}
		setFunctionHome(fn, scope)
		scope.generics[name] = fn
	}
	scope.types = currentTypes()
	setTemplateHomes(scope)
	if err := collectPackageExports(scope, units); err != nil {
		return nil, err
	}
	return scope, nil
}

func privateNames(module *ast.Module) map[string]bool {
	priv := map[string]bool{}
	if module == nil {
		return priv
	}
	for _, stmt := range module.Body {
		switch n := stmt.(type) {
		case *ast.FunctionDefinition:
			if n.ID != nil && n.IsPrivate {
				priv[n.ID.Name] = true
			}
		case *ast.ExternFunctionBody:
			if n.Signature != nil && n.Signature.ID != nil && n.Signature.IsPrivate {
				priv[n.Signature.ID.Name] = true
			}
		case *ast.StructDefinition:
			if n.ID != nil && n.IsPrivate {
				priv[n.ID.Name] = true
			}
		case *ast.InterfaceDefinition:
			if n.ID != nil && n.IsPrivate {
				priv[n.ID.Name] = true
			}
		case *ast.UnionDefinition:
			if n.ID != nil && n.IsPrivate {
				priv[n.ID.Name] = true
			}
		case *ast.TypeAliasDefinition:
			if n.ID != nil && n.IsPrivate {
				priv[n.ID.Name] = true
			}
		case *ast.ImplementationDefinition:
			if n.ImplName != nil && n.IsPrivate {
				priv[n.ImplName.Name] = true
			}
		}
	}
	// Visibility belongs to each overload. A public declaration keeps the
	// name exportable; selection still filters its private siblings.
	for _, stmt := range module.Body {
		if fn, ok := stmt.(*ast.FunctionDefinition); ok && fn.ID != nil && !fn.IsPrivate {
			delete(priv, fn.ID.Name)
		}
		if external, ok := stmt.(*ast.ExternFunctionBody); ok && external.Target == ast.HostTargetJava && external.Signature != nil && external.Signature.ID != nil && !external.Signature.IsPrivate {
			delete(priv, external.Signature.ID.Name)
		}
	}
	return priv
}

func linkImports(scope *pkgScope, units map[string]*pkgScope) error {
	if scope.ast == nil {
		return nil
	}
	for _, imp := range scope.ast.Imports {
		if imp == nil || len(imp.PackagePath) == 0 {
			return fmt.Errorf("%s: import is missing a package", scope.full)
		}
		targetName := joinPath(imp.PackagePath)
		target := publicPackageScope(units[targetName])
		if target == nil {
			return fmt.Errorf("%s: package %s is not loaded", scope.full, targetName)
		}
		scope.imports = append(scope.imports, target)
		alias := imp.PackagePath[len(imp.PackagePath)-1].Name
		if imp.Alias != nil {
			alias = imp.Alias.Name
		}
		if len(imp.Selectors) == 0 && !imp.IsWildcard {
			if prior := scope.aliases[alias]; prior != nil && prior != target {
				return fmt.Errorf("%s: duplicate package alias %s", scope.full, alias)
			}
			scope.aliases[alias] = target
			if err := exportPackage(scope, target, alias); err != nil {
				return err
			}
			continue
		}
		if imp.IsWildcard {
			if err := exportAll(scope, target); err != nil {
				return err
			}
		}
		for _, sel := range imp.Selectors {
			if sel == nil || sel.Name == nil {
				return fmt.Errorf("%s: import selector is missing a name", scope.full)
			}
			local := sel.Name.Name
			if sel.Alias != nil {
				local = sel.Alias.Name
			}
			if err := exportOne(scope, target, sel.Name.Name, local); err != nil {
				return err
			}
		}
	}
	return linkKernelResidentInterfaces(scope, units)
}

// kernelResidentInterfaces are always in scope (spec 6.12.0).
var kernelResidentInterfaces = []string{
	"Display", "Clone", "Default", "PartialEq", "Eq", "PartialOrd", "Ord",
	"Hasher", "Hash", "Awaitable", "Add", "Sub", "Mul", "Div", "Rem", "Neg",
	"Not", "BitAnd", "BitOr", "BitXor", "Shl", "Shr", "Numeric",
}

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
	ast.Walk(module, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SimpleTypeExpression:
			found = n.Name != nil && resident[n.Name.Name]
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
	return nil
}

func joinPath(parts []*ast.Identifier) string {
	names := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != nil {
			names = append(names, part.Name)
		}
	}
	return strings.Join(names, ".")
}

func exportPackage(dst, src *pkgScope, alias string) error {
	if err := exportNamedImplementations(dst, src, alias+"."); err != nil {
		return err
	}
	for name := range src.types.aliases {
		if !src.private[name] && !strings.Contains(name, ".") {
			if _, err := exportAlias(dst, src, name, alias+"."+name); err != nil {
				return err
			}
		}
	}
	for name := range src.types.aliasTemplates {
		if !src.private[name] && !strings.Contains(name, ".") {
			if _, err := exportAlias(dst, src, name, alias+"."+name); err != nil {
				return err
			}
		}
	}
	for name, template := range src.types.structTemplates {
		if !src.private[name] && !strings.Contains(name, ".") {
			dst.types.structTemplates[alias+"."+name] = template
		}
	}
	for name, union := range src.types.unions {
		if src.private[name] || strings.ContainsAny(name, ".:") {
			continue
		}
		dst.types.unions[alias+"."+name] = union
	}
	for name, template := range src.types.unionTemplates {
		if !src.private[name] && !strings.Contains(name, ".") {
			dst.types.unionTemplates[alias+"."+name] = template
		}
	}
	for name, layout := range src.structs {
		if !exportableStruct(layout) || src.private[name] || strings.Contains(name, ".") {
			continue
		}
		dst.structs[alias+"."+name] = layout
	}
	for name, iface := range src.ifaces {
		if !exportableInterface(src, name, iface) || src.private[name] || strings.Contains(name, ".") || strings.Contains(name, "/") || iface.template != nil {
			continue
		}
		dst.ifaces[alias+"."+name] = iface
		noteErrorExport(dst, alias+"."+name, iface)
	}
	return nil
}

func exportAll(dst, src *pkgScope) error {
	if err := exportNamedImplementations(dst, src, ""); err != nil {
		return err
	}
	for name := range src.types.aliases {
		if !src.private[name] && !strings.Contains(name, ".") {
			if _, err := exportAlias(dst, src, name, name); err != nil {
				return err
			}
		}
	}
	for name := range src.types.aliasTemplates {
		if !src.private[name] && !strings.Contains(name, ".") {
			if _, err := exportAlias(dst, src, name, name); err != nil {
				return err
			}
		}
	}
	for name, template := range src.types.structTemplates {
		if src.private[name] || strings.Contains(name, ".") {
			continue
		}
		if prior := dst.types.structTemplates[name]; prior != nil && prior != template {
			return fmt.Errorf("%s: imported type %s conflicts with an existing name", dst.full, name)
		}
		dst.types.structTemplates[name] = template
	}
	for name := range src.generics {
		if !src.private[name] && !strings.Contains(name, ".") {
			if err := exportOne(dst, src, name, name); err != nil {
				return err
			}
		}
	}
	for name, union := range src.types.unions {
		if src.private[name] || strings.ContainsAny(name, ".:") {
			continue
		}
		if prior := dst.types.unions[name]; prior != nil {
			if prior.className == union.className {
				continue
			}
			return fmt.Errorf("%s: imported union %s conflicts with an existing name", dst.full, name)
		}
		dst.types.unions[name] = union
	}
	for name, template := range src.types.unionTemplates {
		if src.private[name] || strings.Contains(name, ".") {
			continue
		}
		if prior := dst.types.unionTemplates[name]; prior != nil && prior != template {
			return fmt.Errorf("%s: imported union %s conflicts with an existing name", dst.full, name)
		}
		dst.types.unionTemplates[name] = template
	}
	for name, sig := range src.fnByName {
		if sig == nil || sig.subst != nil || sig.fn == nil || sig.fn.ID == nil || strings.Contains(name, ".") || src.private[name] {
			continue
		}
		if err := exportOne(dst, src, name, name); err != nil {
			return err
		}
	}
	for name, layout := range src.structs {
		if !exportableStruct(layout) || src.private[name] || strings.Contains(name, ".") {
			continue
		}
		if prior := dst.structs[name]; prior != nil && prior != layout {
			return fmt.Errorf("%s: imported struct %s conflicts with an existing name", dst.full, name)
		}
		dst.structs[name] = layout
	}
	for name, iface := range src.ifaces {
		if !exportableInterface(src, name, iface) || src.private[name] || strings.Contains(name, ".") || strings.Contains(name, "/") || iface.template != nil {
			continue
		}
		if existing := dst.ifaces[name]; existing != nil && existing != iface && !(existing.className == errorClass && iface.className == errorClass) {
			return fmt.Errorf("%s: imported interface %s conflicts with an existing name", dst.full, name)
		}
		dst.ifaces[name] = iface
		noteErrorExport(dst, name, iface)
	}
	return nil
}

func exportOne(dst, src *pkgScope, name, local string) error {
	if src.private[name] {
		return fmt.Errorf("%s: %s is private in %s", dst.full, name, src.full)
	}
	if src.types.globals != nil && src.types.globals.namedImpls[name] != nil {
		return importNamedImplementation(dst, src.types.globals.namedImpls[name], local)
	}
	if found, err := exportAlias(dst, src, name, local); found || err != nil {
		return err
	}
	if src.types.globals != nil && src.types.globals.bridgeNames[name] != "" {
		return nil
	}
	methodExported := hasMethodExport(src.types.globals, name)
	if methodExported {
		importMethodBindings(dst.types.globals, src.types.globals, name, local)
	}
	if src.types.globals != nil && src.types.globals.byName[name] != nil {
		return nil // identities were linked before lexical resolution
	}
	if template := src.types.structTemplates[name]; template != nil {
		if prior := dst.types.structTemplates[local]; prior != nil && prior != template {
			return fmt.Errorf("%s: imported type %s conflicts with an existing name", dst.full, local)
		}
		dst.types.structTemplates[local] = template
		return nil
	}
	if fn := src.generics[name]; fn != nil {
		if prior := dst.generics[local]; prior != nil && !sameFunctionGroup(prior, fn) {
			return fmt.Errorf("%s: imported function %s conflicts with an existing name", dst.full, local)
		}
		dst.generics[local] = fn
		return nil
	}
	if union := src.types.unions[name]; union != nil {
		if prior := dst.types.unions[local]; prior != nil && prior != union {
			return fmt.Errorf("%s: imported union %s conflicts with an existing name", dst.full, local)
		}
		dst.types.unions[local] = union
		return nil
	}
	if template := src.types.unionTemplates[name]; template != nil {
		if prior := dst.types.unionTemplates[local]; prior != nil && prior != template {
			return fmt.Errorf("%s: imported union %s conflicts with an existing name", dst.full, local)
		}
		dst.types.unionTemplates[local] = template
		return nil
	}
	if sig := src.fnByName[name]; sig != nil && sig.subst == nil {
		if prior := dst.fnByName[local]; prior != nil && !sameFunctionGroup(prior, sig) {
			return fmt.Errorf("%s: imported name %s conflicts with an existing name", dst.full, local)
		}
		dst.fnByName[local] = sig
		return nil
	}
	if layout := src.structs[name]; layout != nil && exportableStruct(layout) && !strings.Contains(name, ".") {
		if prior := dst.structs[local]; prior != nil && prior != layout {
			return fmt.Errorf("%s: imported struct %s conflicts with an existing name", dst.full, local)
		}
		dst.structs[local] = layout
		return nil
	}
	if iface := src.ifaces[name]; iface != nil && exportableInterface(src, name, iface) {
		if existing := dst.ifaces[local]; existing != nil && existing != iface && !(existing.className == errorClass && iface.className == errorClass) {
			return fmt.Errorf("%s: imported interface %s conflicts with an existing name", dst.full, local)
		}
		dst.ifaces[local] = iface
		noteErrorExport(dst, local, iface)
		return nil
	}
	if methodExported {
		return nil
	}
	return fmt.Errorf("%s: %s is not exported by %s", dst.full, name, src.full)
}

func finishProgram(filename string, fns []*fnSig, generics map[string]*fnSig, structs map[string]*structLayout, structOrder []*structLayout, ifaces map[string]*ifaceLayout) ([]byte, error) {
	var err error
	fns, err = applyDynamicGenericRequest(filename, fns)
	if err != nil {
		return nil, err
	}
	reserveInitialFunctions(fns)
	for _, fn := range fns {
		if fn.subst != nil {
			allFunctionSpecs[fn.jvm] = fn
		}
	}
	for _, field := range globalFields {
		if !field.emitted() {
			continue
		}
		if err := field.infer(); err != nil {
			return nil, err
		}
	}
	for _, fn := range fns {
		if fn.home != nil && fn.home.types.globals != nil && fn.fn == fn.home.types.globals.init && fn.name != dynamicEvaluationEntry {
			globalInitializers = append(globalInitializers, fn)
		}
	}
	unionMethodInfos = nil
	if err := applyInterfaceDemands(filename, structs, ifaces); err != nil {
		return nil, err
	}
	unionMethodSeen = map[string]unionMethodSpec{}
	structMethodInfos = nil
	structMethodSeen = map[string]unionMethodSpec{}
	lambdaInfos = nil
	lambdaClasses = nil
	resetLargeStrings()
	lambdaSerial = 0
	funcValueClasses = map[string]string{}
	awaitFallbacks = nil
	pool := newConstPool()
	var spawns []spawnSite
	arrays := map[string]valType{}
	for _, field := range globalFields {
		noteArrayType(arrays, field.typ)
	}
	for _, fn := range fns {
		noteArrayType(arrays, fn.ret)
		for _, param := range fn.params {
			noteArrayType(arrays, param)
		}
	}
	for _, layout := range structOrder {
		for _, field := range layout.fields {
			noteArrayType(arrays, field.typ)
		}
	}
	methods := make([]methodInfo, 0, len(fns)+1)
	byName := make(map[string]*fnSig, len(fns))
	specs := map[string]*fnSig{}
	for _, fn := range fns {
		if fn.generic {
			continue
		}
		byName[fn.name] = fn
		if fn.subst != nil {
			specs[fn.jvm] = fn
		}
	}
	for _, fn := range fns {
		if fn.generic {
			continue
		}
		context := &gen{file: filename, fns: byName, spawns: &spawns, structs: structs,
			arrays: arrays, ifaces: ifaces, generics: generics, specs: specs}
		if _, err := context.functionReturn(fn); err != nil {
			return nil, err
		}
		noteArrayType(arrays, fn.ret)
	}
	for _, fn := range fns {
		if fn.generic {
			continue
		}
		method, err := emitFunction(filename, pool, fn, byName, &spawns, structs, arrays, ifaces, generics, specs)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	if err := emitQueuedImpls(filename, pool, byName, &spawns, structs, arrays, ifaces, generics, specs, &methods); err != nil {
		return nil, err
	}
	context := &gen{file: filename, a: newAssembler(pool), fns: byName, spawns: &spawns, structs: structs, arrays: arrays, ifaces: ifaces, generics: generics, specs: specs}
	if err := context.prepareForeignDefaults(); err != nil {
		return nil, err
	}
	if err := context.dynamicFutureResults(fns); err != nil {
		return nil, err
	}
	resultMetadata, err := context.dynamicResultMetadata(fns, filename)
	if err != nil {
		return nil, err
	}
	argumentMetadata, err := context.dynamicArgumentMetadata(fns, filename)
	if err != nil {
		return nil, err
	}
	if err := context.drainFormattingEntries(&methods); err != nil {
		return nil, err
	}
	lambdaCount, unionCount, structCount := len(lambdaInfos), len(unionMethodInfos), len(structMethodInfos)
	methods = append(methods, unionMethodInfos...)
	methods = append(methods, structMethodInfos...)
	methods = append(methods, lambdaInfos...)
	generatorMethods, generatorClasses, err := emitGeneratorHelpers(pool, structs, ifaces)
	if err != nil {
		return nil, err
	}
	methods = append(methods, generatorMethods...)
	lambdaClasses = append(lambdaClasses, generatorClasses...)
	if err := context.drainFormattingEntries(&methods); err != nil {
		return nil, err
	}
	methods = append(methods, lambdaInfos[lambdaCount:]...)
	methods = append(methods, unionMethodInfos[unionCount:]...)
	methods = append(methods, structMethodInfos[structCount:]...)
	if err := emitGenericLambdaClasses(); err != nil {
		return nil, err
	}
	if len(genericLambdaFamilyOrder) != 0 {
		owner, err := polymorphicOwnerMethod(pool)
		if err != nil {
			return nil, err
		}
		methods = append(methods, owner)
	}
	if kernelUTF8EncodeNeeded {
		method, err := emitKernelUTF8Encode(pool)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	if kernelUTF8DecodeNeeded {
		method, err := emitKernelUTF8Decode(pool)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	entry, err := emitEntry(pool)
	if err != nil {
		return nil, err
	}
	methods = append(methods, entry)
	initMethods, globalClassFields, err := emitModuleInitialization(pool)
	if err != nil {
		return nil, err
	}
	methods = append(methods, initMethods...)
	for _, fallback := range awaitFallbacks {
		methods = append(methods, fallback.method)
	}
	fallback, err := emitAwaitFallback(pool)
	if err != nil {
		return nil, err
	}
	methods = append(methods, fallback)
	methods, err = profileStaticMethods(pool, methods)
	if err != nil {
		return nil, err
	}
	program := &classImage{
		name:    programClass,
		super:   "java/lang/Object",
		methods: methods,
		fields:  globalClassFields,
		pool:    pool,
	}
	classes := map[string][]byte{
		programClass + ".class": program.bytes(),
	}
	// Future declaration tags register canonical payload classes before the
	// union/class emission pass, even when a public function never reads them.
	classes[dynamicABIPath] = dynamicABIMetadata(fns, filename)
	classes[dynamicLocalABIPath] = dynamicLocalABIMetadata(fns, filename)
	classes[dynamicGenericExportsPath] = dynamicGenericExportMetadata(fns, filename)
	classes[dynamicResultsPath] = resultMetadata
	classes[dynamicArgumentsPath] = argumentMetadata
	var mainSig *fnSig
	for _, sig := range fns {
		if sig.jvm == "able_main" {
			mainSig = sig
		}
	}
	entryTask, err := emitEntryTaskClass(mainSig)
	if err != nil {
		return nil, err
	}
	classes[entryTaskClass+".class"] = entryTask
	classes["META-INF/able-entry-executor"] = []byte("virtual\n")
	globalError, err := emitStructClass(&structLayout{name: "$UninitializedBindingError", className: globalErrorClass,
		implementsError: true, fields: []structField{{name: "message", typ: stringType()}}})
	if err != nil {
		return nil, err
	}
	classes[globalErrorClass+".class"] = globalError
	futureError, err := emitStructClass(&structLayout{name: "FutureError", className: futureErrorClass, implementsError: true,
		fields: []structField{{name: "details", typ: stringType()}}})
	if err != nil {
		return nil, err
	}
	classes[futureErrorClass+".class"] = futureError
	if len(sourceSites) > 65535 {
		return nil, fmt.Errorf("%s: program exceeds JVM source site limit", filename)
	}
	classes["META-INF/able-source-sites"] = sourceMetadata()
	for _, site := range spawns {
		body, err := context.emitSpawnClass(site)
		if err != nil {
			return nil, err
		}
		classes[site.className+".class"] = body
	}
	raised, err := emitRaisedClass()
	if err != nil {
		return nil, err
	}
	classes[raisedClass+".class"] = raised
	if err := addCellClasses(classes); err != nil {
		return nil, err
	}
	outcome, err := emitOutcomeClass()
	if err != nil {
		return nil, err
	}
	classes[outcomeClass+".class"] = outcome
	errFace, err := emitErrorInterface()
	if err != nil {
		return nil, err
	}
	classes[errorClass+".class"] = errFace
	chanBody, err := emitChanClass()
	if err != nil {
		return nil, err
	}
	classes[chanClass+".class"] = chanBody
	mutexBody, err := emitMutexClass()
	if err != nil {
		return nil, err
	}
	classes[mutexClass+".class"] = mutexBody
	awaitBody, err := emitAwaitClass()
	if err != nil {
		return nil, err
	}
	classes[awaitClass+".class"] = awaitBody
	armBody, err := emitArmClass()
	if err != nil {
		return nil, err
	}
	classes[armClass+".class"] = armBody
	rangeBody, err := emitRangeClass()
	if err != nil {
		return nil, err
	}
	classes[rangeClass+".class"] = rangeBody
	stringBody, err := emitStringClass()
	if err != nil {
		return nil, err
	}
	classes[stringClass+".class"] = stringBody
	charsBody, err := emitStrCharsClass()
	if err != nil {
		return nil, err
	}
	classes[charsClass+".class"] = charsBody
	bytesBody, err := emitStrBytesClass()
	if err != nil {
		return nil, err
	}
	classes[bytesClass+".class"] = bytesBody
	graphemeBody, err := emitGraphemeClass()
	if err != nil {
		return nil, err
	}
	classes[graphemeClass+".class"] = graphemeBody
	graphemesBody, err := emitStrGraphemesClass()
	if err != nil {
		return nil, err
	}
	classes[graphemesClass+".class"] = graphemesBody
	for _, union := range allUnions {
		body, err := emitUnionClass(union)
		if err != nil {
			return nil, err
		}
		classes[union.className+".class"] = body
	}
	for class, typ := range funcIfaces {
		body, err := emitFuncIface(typ)
		if err != nil {
			return nil, err
		}
		classes[class+".class"] = body
	}
	for _, lambda := range lambdaClasses {
		classes[lambda.name+".class"] = lambda.body
	}
	classes[interfaceProofsPath] = foreignInterfaceProofMetadata(classes, structs)
	classes[foreignDefaultsPath] = foreignDefaultMetadata()
	classes[foreignGenericSlotsPath] = foreignGenericSlotMetadata()
	classes[interfaceDemandsPath] = interfaceDemandMetadata()
	for class, spec := range foreignInterfaceBridges {
		body, err := emitForeignInterfaceBridge(class, spec)
		if err != nil {
			return nil, err
		}
		classes[class+".class"] = body
	}
	for name, view := range interfaceViews {
		body, err := emitInterfaceViewClass(name, view)
		if err != nil {
			return nil, err
		}
		classes[name+".class"] = body
	}
	exitStatusTable, err := emitExitStatusTable(interfaceViews)
	if err != nil {
		return nil, err
	}
	classes[exitStatusTableClass+".class"] = exitStatusTable
	viewMarker, err := emitInterfaceViewMarker()
	if err != nil {
		return nil, err
	}
	classes[interfaceViewClass+".class"] = viewMarker
	dynClasses, err := ensureDynClasses()
	if err != nil {
		return nil, err
	}
	for name, body := range dynClasses {
		classes[name] = body
	}
	for _, iface := range allIfaces {
		if iface.className == "" || iface.className == errorClass {
			continue
		}
		body, err := emitIfaceClass(iface)
		if err != nil {
			return nil, err
		}
		classes[iface.className+".class"] = body
	}
	for className, elem := range arrays {
		body, err := emitArrayClass(className, elem)
		if err != nil {
			return nil, err
		}
		classes[className+".class"] = body
	}
	for _, layout := range structOrder {
		if layout.primitiveType != nil {
			continue
		}
		body, err := emitStructClass(layout)
		if err != nil {
			return nil, err
		}
		classes[layout.className+".class"] = body
	}
	for _, layout := range pendingStructs {
		body, err := emitStructClass(layout)
		if err != nil {
			return nil, err
		}
		classes[layout.className+".class"] = body
	}
	unit, err := emitUnitClass()
	if err != nil {
		return nil, err
	}
	classes[unitClass+".class"] = unit
	truth, err := emitTruthClass()
	if err != nil {
		return nil, err
	}
	classes[truthClass+".class"] = truth
	for class := range definitionValues {
		body, err := emitDefinitionClass(class)
		if err != nil {
			return nil, err
		}
		classes[class+".class"] = body
	}
	if err := addJavaExternClasses(classes, fns); err != nil {
		return nil, err
	}
	if err := drainSupportClasses(classes, arrays, structOrder); err != nil {
		return nil, err
	}
	appendLargeStrings(classes)
	appendForeignNominalMetadata(classes, arrays)
	if err := scopedNominalMetadata(classes); err != nil {
		return nil, err
	}
	classes[runtimeABIPath] = runtimeABIMetadata(classes, structs)
	classes[dynamicGenericRequestsPath] = dynamicGenericRequestMetadata(classes)
	classes[dynamicSemanticTypesPath] = dynamicSemanticTypeMetadata(classes)
	classes[polymorphicMetadataPath] = polymorphicMetadata(classes)
	if body, err := scopedProgramMetadata(); err != nil {
		return nil, err
	} else if len(body) != 0 {
		classes[scopedProgramPath] = body
	}
	return jarBytes(classes)
}
