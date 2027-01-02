package graal

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/shadow"
)

type pkgScope struct {
	unavailableProducer  map[string]bool
	assignmentContracts  map[string]bool
	dynamicSource        bool
	types                typeScope
	full                 string
	ast                  *ast.Module
	structs              map[string]*structLayout
	ifaces               map[string]*ifaceLayout
	fns                  []*fnSig
	fnByName             map[string]*fnSig
	generics             map[string]*fnSig
	specs                map[string]*fnSig
	aliases              map[string]*pkgScope
	imports              []*pkgScope
	private              map[string]bool
	errorExports         map[string]bool
	exports              *pkgScope
	kernelNames          map[string]bool // bound by the kernel scope, not by an import
	implementations      map[*ast.ImplementationDefinition]visibleImplementation
	homeImplementations  map[*ast.ImplementationDefinition]bool
	blockImports         []*pkgScope // imports made only inside blocks
	providers            []string    // implementationPackages, for providerImports imports
	providerImports      int
	dynamicPackages      *[]string // see dynamicImports
	producer             string    // the package whose declarations this scope restores
	producerDeclarations []dynamicDeclaration
	producerMembers      map[string]bool // see producerServes
}

func compileLoadedProgram(path string, program *driver.Program, dynamicSource ...bool) (body []byte, err error) {
	defer func() {
		if err != nil {
			if text := err.Error(); shadow.SourceName(text) != text {
				err = errors.New(shadow.SourceName(text))
			}
		}
	}()
	if program.Entry == nil || program.Entry.AST == nil {
		return nil, fmt.Errorf("%s: package has no entry", path)
	}
	if err := driver.ExpandDerivedImplementations(program); err != nil {
		return nil, err
	}
	if err := captureScopedProgram(program, dynamicSource...); err != nil {
		return nil, err
	}
	if err := prepareReplacements(program, runtimeSourceFlag(dynamicSource)); err != nil {
		return nil, err
	}
	units := map[string]*pkgScope{}
	packages := driver.PackageModules(program)
	for _, mod := range program.Modules {
		if mod != nil {
			if err := derive.CheckRuleBounds(mod.AST, packages, mod.NodeOrigins); err != nil {
				return nil, err
			}
			derive.DropRules(mod.AST)
		}
	}
	setLibraryHashes(program)
	setPackageSources(program)
	sourcePlan := planProgramDeadCode(program, dynamicSource...)
	modules := slices.DeleteFunc(slices.Clone(driver.KernelFirst(program.Modules)), func(mod *driver.Module) bool { return mod == nil || mod.AST == nil })
	if context := compilingDynamicGlobals; context != nil && context.program != program.Entry.Package {
		for _, mod := range modules {
			if mod.Package == context.program {
				noteNominalPrefixes(mod, "")
			}
		}
	}
	var order []*pkgScope
	imported, ahead := importedModules(program)
	if ahead && runtimeSourceFlag(dynamicSource) && len(incomingScopedProgram) == 0 {
		lowered, err := lowerImportedPackages(imported)
		if err != nil {
			return nil, err
		}
		units, order, libraryOriginFiles = lowered.units, lowered.order, lowered.origins
		modules = modules[len(imported):]
	} else if len(sourceOrigins) == 0 {
		origins := 0
		for _, mod := range modules {
			origins += len(mod.NodeOrigins)
		}
		sourceOrigins = make(map[ast.Node]string, origins)
	}
	for _, mod := range modules {
		prefix := ""
		if mod.Package != program.Entry.Package {
			prefix = packageNominalPrefix(mod.Package)
		}
		scope, err := lowerModule(mod, prefix, units, runtimeSourceFlag(dynamicSource) && mod.Package == program.Entry.Package)
		if err != nil {
			return nil, err
		}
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
		// Sorted: struct classes emit in this order, and emitting one can
		// number generated support classes (reproducible jars).
		for _, name := range sortedKeys(scope.structs) {
			layout := preferredRuntimeErrorLayout(scope.structs[name])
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
	defer activateDeadCode(sourcePlan, order)()
	body, err = finishProgram(program.Entry.Package, fns, nil, structs, structOrder, ifaces)
	if err != nil || closedJar || runtimeSourceFlag(dynamicSource) {
		return body, err
	}
	return withJarMetadata(body, compiledPackagesPath, []byte(strings.Join(sortedKeys(units), "\n")))
}

// lowerModule lowers the declarations of a module that is not in units yet.
func lowerModule(mod *driver.Module, prefix string, units map[string]*pkgScope, dynamic bool) (*pkgScope, error) {
	for node, path := range mod.NodeOrigins {
		sourceOrigins[node] = path
	}
	desugarSyntax(mod.AST)
	if err := hoistBlockImports(mod.AST, units); err != nil {
		return nil, fmt.Errorf("%s: %w", mod.Package, err)
	}
	scope, err := compilePackage(mod.Package, mod.AST, prefix, units, dynamic)
	if err != nil {
		return nil, err
	}
	scope.dynamicSource = dynamic
	units[mod.Package] = scope
	setReplacementHomes(scope)
	return scope, nil
}

// compiledPackagesPath lists the packages of a program. They cannot be taken
// out of it at run time (spec 6.10).
const compiledPackagesPath = "META-INF/able-jvm-packages"

// compilePackage lowers the declarations of a package. dynamic says that its
// source was supplied at run time and not checked.
func compilePackage(full string, module *ast.Module, prefix string, units map[string]*pkgScope, dynamic bool) (*pkgScope, error) {
	if dynamic {
		if err := rejectUnusableFunctions(full, module); err != nil {
			return nil, err
		}
	}
	nameWildcardParameters(module)
	supplyKernelPrimitiveClone(full, module)
	supplyKernelPrimitiveDisplay(full, module)
	withholdKernelArrayEquality(full, module)
	kernelLoaded := full == kernelPackage || units[kernelPackage] != nil
	if err := supplyArrayEqualityHelper(module, kernelLoaded); err != nil {
		return nil, err
	}
	if err := supplyArrayHashHelper(module, kernelLoaded); err != nil {
		return nil, err
	}
	supplyKernelHostHandles(full, module)
	previous := currentTypes()
	defer previous.activate()
	resetImplementationCandidates()
	defer resetImplementationCandidates()
	emptyTypes().activate()
	if err := prepareModuleGlobals(full, module, units); err != nil {
		return nil, err
	}
	scope := &pkgScope{types: currentTypes(), full: full, ast: module,
		structs: map[string]*structLayout{}, ifaces: map[string]*ifaceLayout{},
		fnByName: map[string]*fnSig{}, generics: map[string]*fnSig{}, specs: map[string]*fnSig{},
		aliases: map[string]*pkgScope{}, private: privateNames(module), errorExports: map[string]bool{}, kernelNames: map[string]bool{}}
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
	nameClauseTypes(module, structs, ifaces)
	if dynamic {
		if err := rejectUndeclaredTypeNames(full, module, structs, ifaces); err != nil {
			return nil, err
		}
	}
	if err := defineInterfaceMethods(full, module, ifaces, structs); err != nil {
		return nil, err
	}
	fns, generics, err := collectFunctions(full, module, structs, ifaces, prefix)
	if err != nil {
		return nil, err
	}
	if err := checkDesignations(full, scope.aliases, structs, ifaces); err != nil {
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
		case *ast.AssignmentExpression:
			if n.IsPrivate {
				for _, name := range ast.PatternNames(n.Left) {
					priv[name.Name] = true
				}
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

// importedScope is where an import finds a name: what the package makes
// public, or for code of a derive rule all that the package declares.
func importedScope(imp *ast.ImportStatement, units map[string]*pkgScope, name string) *pkgScope {
	scope := units[joinPath(imp.PackagePath)]
	if imp.ForRule && scope != nil && derive.DeclaresName(scope.ast, name) {
		return scope
	}
	return publicPackageScope(scope)
}

// namesRuleImport reports a function name that a derive rule brought along: it
// may be private to the rule's package.
func namesRuleImport(callee ast.Expression) bool {
	id, ok := callee.(*ast.Identifier)
	return ok && strings.Contains(id.Name, "$rule")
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
		if region := blockImportRegions[imp]; region != nil {
			region.site, region.imports = scope.types.globals, append(region.imports, target)
			if !slices.Contains(scope.imports, target) {
				scope.blockImports = append(scope.blockImports, target)
			}
		} else if imp.ForRule && !slices.Contains(scope.imports, target) {
			scope.blockImports = append(scope.blockImports, target) // names only
		}
		if !slices.Contains(scope.imports, target) {
			scope.addImport(target)
		}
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
			if err := exportAll(scope, target, scope.types.globals.hiddenByWildcards); err != nil {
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
			export := exportOne
			if imp.ForRule {
				export = exportNamed
			}
			if err := export(scope, importedScope(imp, units, sel.Name.Name), sel.Name.Name, local); err != nil {
				return err
			}
		}
	}
	return linkKernelScope(scope, units)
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

func finishProgram(filename string, fns []*fnSig, generics map[string]*fnSig, structs map[string]*structLayout, structOrder []*structLayout, ifaces map[string]*ifaceLayout) ([]byte, error) {
	var err error
	fns, err = applyDynamicGenericRequest(filename, fns)
	if err != nil {
		return nil, err
	}
	reserveInitialFunctions(fns)
	noteRecursiveFunctions(fns, generics)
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
	noteTestAuditTarget(fns)
	unionMethodInfos = nil
	if err := applyInterfaceDemands(filename, structs, ifaces); err != nil {
		return nil, err
	}
	unionMethodSeen = map[string]unionMethodSpec{}
	structMethodInfos = nil
	structMethodSeen = map[string]unionMethodSpec{}
	lambdaInfos = nil
	lambdaClasses = nil
	openArraysNeeded, openArraysShared = false, false
	resetLargeStrings()
	lambdaSerial = 0
	splitSerial = 0
	arrayChunkSerial = 0
	funcValueClasses = map[string]string{}
	pool := activeDeadCode.programPool(newConstPool())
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
	var notes evaluationFailureNotes
	for _, fn := range fns {
		if fn.generic {
			continue
		}
		context := &gen{file: filename, fns: byName, spawns: &spawns, structs: structs,
			arrays: arrays, ifaces: ifaces, generics: generics, specs: specs}
		if _, err := context.functionReturn(fn); err != nil {
			if err := notes.pass(err); err != nil {
				return nil, err
			}
			continue
		}
		noteArrayType(arrays, fn.ret)
	}
	lowered := activeDeadCode.lowered(fns)
	for _, fn := range lowered {
		if fn.generic {
			continue
		}
		method, err := emitFunction(filename, pool, fn, byName, &spawns, structs, arrays, ifaces, generics, specs)
		if err := notes.pass(err); err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	if err := notes.finish(); err != nil {
		return nil, err
	}
	if err := emitQueuedImpls(filename, pool, byName, &spawns, structs, arrays, ifaces, generics, specs, &methods); err != nil {
		return nil, err
	}
	context := &gen{file: filename, a: newAssembler(pool), fns: byName, spawns: &spawns, structs: structs, arrays: arrays, ifaces: ifaces, generics: generics, specs: specs}
	build := &programBuild{gen: context, pool: pool, methods: methods, structOrder: structOrder}
	for _, sig := range fns {
		if sig.jvm == "able_main" {
			build.main = sig
		}
	}
	if jar, closed, err := closedProgram(build, fns); closed || err != nil {
		return jar, err
	}
	openArraysShared = true
	lowered = activeDeadCode.lowered(fns)
	emitRoutes := func() error {
		if err := specializeCaptureRoutes(context, build.lowerQueued); err != nil {
			return err
		}
		return build.emitCaptureRouteMethods()
	}
	if err := emitRoutes(); err != nil {
		return nil, err
	}
	if err := context.prepareForeignDefaults(); err != nil {
		return nil, err
	}
	resultMetadata, err := context.dynamicResultMetadata(lowered, filename)
	if err != nil {
		return nil, err
	}
	argumentMetadata, err := context.dynamicArgumentMetadata(lowered, filename)
	if err != nil {
		return nil, err
	}
	var unit *unitBuild
	if activeDeadCode.leavesOutLibrary() {
		unit = newUnitBuild(build, lowered, map[string][]byte{dynamicResultsPath: resultMetadata, dynamicArgumentsPath: argumentMetadata})
	}
	if err := build.collect(); err != nil {
		return nil, err
	}
	if unit == nil {
		if err := emitGenericLambdaClasses(); err != nil {
			return nil, err
		}
	}
	if err := emitRoutes(); err != nil {
		return nil, err
	}
	if err := build.collect(); err != nil {
		return nil, err
	}
	if err := build.start(); err != nil {
		return nil, err
	}
	if unit != nil {
		return unit.jar(filename)
	}
	if err := context.emitLateEntries(&build.methods); err != nil {
		return nil, err
	}
	program := &classImage{
		name:    programClass,
		super:   "java/lang/Object",
		methods: build.methods,
		fields:  build.fields,
		pool:    pool,
	}
	classes, err := programClassImages(program)
	if err != nil {
		return nil, err
	}
	// Future declaration tags register canonical payload classes before the
	// union/class emission pass, even when a public function never reads them.
	classes[dynamicABIPath] = dynamicABIMetadata(lowered, filename)
	classes[dynamicLocalABIPath] = dynamicLocalABIMetadata(lowered, filename)
	classes[dynamicGenericExportsPath] = dynamicGenericExportMetadata(lowered, filename)
	classes[dynamicResultsPath] = resultMetadata
	classes[dynamicArgumentsPath] = argumentMetadata
	classes["META-INF/able-entry-executor"] = []byte("virtual\n")
	for class, emit := range fixedClasses(build.main) {
		body, err := emit()
		if err != nil {
			return nil, err
		}
		classes[class+".class"] = body
	}
	classes[sourceSitesPath] = sourceMetadata()
	for _, site := range spawns {
		body, err := context.emitSpawnClass(site)
		if err != nil {
			return nil, err
		}
		classes[site.className+".class"] = body
	}
	if err := context.appendOpenArraysClass(arrays); err != nil {
		return nil, err
	}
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
	classes[interfaceProofsPath] = foreignInterfaceProofMetadata(classes, structs, nil)
	classes[foreignDefaultsPath] = foreignDefaultMetadata(nil)
	classes[foreignGenericSlotsPath] = foreignGenericSlotMetadata(nil)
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
	for class := range definitionValues {
		body, err := emitDefinitionClass(class)
		if err != nil {
			return nil, err
		}
		classes[class+".class"] = body
	}
	if err := addJavaExternClasses(classes, lowered); err != nil {
		return nil, err
	}
	if err := drainSupportClasses(classes, arrays, structOrder); err != nil {
		return nil, err
	}
	appendLargeStrings(classes)
	if err := unusedFailure(pool); err != nil {
		return nil, err
	}
	if err := activeDeadCode.check(pool); err != nil {
		return nil, err
	}
	return classTables(classes, arrays, structs, nil)
}

// classTables adds what the runtime reads about the classes of a program, and
// writes the jar. unit is nil for a program that has the library itself.
func classTables(classes map[string][]byte, arrays map[string]valType, structs map[string]*structLayout, unit *unitBuild) ([]byte, error) {
	appendForeignNominalMetadata(classes, arrays)
	if err := scopedNominalMetadata(classes); err != nil {
		return nil, err
	}
	if err := lateBodiesMetadata(classes); err != nil {
		return nil, err
	}
	if unit != nil {
		classes[runtimeABIPath] = unit.runtimeClasses()
	} else {
		classes[runtimeABIPath] = runtimeABIMetadata(classes, structs)
	}
	appendKernelArrayABI(classes, arrays)
	classes[dynamicGenericRequestsPath] = dynamicGenericRequestMetadata(classes)
	classes[dynamicSemanticTypesPath] = dynamicSemanticTypeMetadata(classes)
	classes[nominalViewsPath] = nominalViewMetadata()
	classes[polymorphicMetadataPath] = polymorphicMetadata(classes)
	if body, err := scopedProgramMetadata(); err != nil {
		return nil, err
	} else if len(body) != 0 {
		classes[scopedProgramPath] = body
	}
	if err := activeDeadCode.checkLinkedClasses(classes); err != nil {
		return nil, err
	}
	if err := linkedLibraryMetadata(classes); err != nil {
		return nil, err
	}
	if err := sharedCallersMetadata(classes); err != nil {
		return nil, err
	}
	return jarBytes(classes)
}
