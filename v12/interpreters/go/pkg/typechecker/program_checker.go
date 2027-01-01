//go:build !(js && wasm)

package typechecker

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/shadow"
)

// ProgramChecker coordinates typechecking across dependency-ordered modules.
type ProgramChecker struct {
	// LibraryEntry says the program's entry is not run: it only names one of
	// the packages to check, so the rules for a program's main do not apply.
	LibraryEntry bool
	// HostTarget is the language extern functions need a body in; empty
	// leaves that rule and the host type mapping (spec 16.2, 16.6) unchecked.
	HostTarget ast.HostTarget

	exports map[string]*packageExports
	// notLoaded holds packages that are checked only so that messages can name
	// them: the program does not load them, so it does not see their methods.
	notLoaded map[string]bool
	// brokenRules has the notes of derive rules with a mistake in them.
	brokenRules []string
	// visibleImpls is the largest number of implementations a module saw.
	visibleImpls int
}

// NewProgramChecker constructs a session that can typecheck entire programs.
func NewProgramChecker() *ProgramChecker {
	return &ProgramChecker{
		exports: make(map[string]*packageExports),
	}
}

// Check walks every module in the supplied program, returning diagnostics and package summaries.
func (pc *ProgramChecker) Check(program *driver.Program) (CheckResult, error) {
	if program == nil {
		return CheckResult{}, fmt.Errorf("typechecker: program is nil")
	}
	if err := driver.ExpandDerivedImplementations(program); err != nil {
		return CheckResult{}, err
	}
	var diagnostics []ModuleDiagnostic
	inferred := make(map[string]InferenceMap)
	laterUse := make(map[string]InferenceMap)
	bound := make(map[string]BoundReceiverMap)
	var replacements []Replacement
	literals := make(map[string]LiteralTypeMap)
	returns := make(map[string]LiteralTypeMap)
	failures := map[string]map[ast.Node]DeclaredFailure{}
	dropped := map[string]map[*ast.AssignmentExpression]string{}
	methodSelections := make(map[string]MethodSelectionMap)
	callableSelections := make(map[string]CallableSelectionMap)
	patternCoverage := make(map[string]PatternCoverageMap)
	seenAliases := make(map[string]aliasDeclInfo)
	genericLiterals := newGenericLiteralRegistry()
	packages := driver.PackageModules(program)
	for _, mod := range driver.KernelFirst(program.Modules) {
		if mod == nil || mod.AST == nil {
			continue
		}
		env, impls, methods, importDiags := pc.buildPrelude(mod.AST.Imports, mod.Package, ast.OwnNames(mod.AST))
		localTypes := moduleNominalTypeNames(mod.AST)
		methods = excludeShadowedMethodSets(methods, mod.Package, localTypes)
		impls = excludeShadowedImplementations(impls, mod.Package, mod.AST)
		checker := New()
		checker.declaring = func(name string) []string { return pc.packagesDeclaring(name, mod.Package) }
		checker.declaration = func(pkg, name string) Type { return pc.exports[pkg].symbols[name] }
		checker.SetPrelude(env, impls, methods)
		checker.hiddenImplementations = pc.hiddenImplementations(impls)
		checker.hiddenMethodSets = pc.hiddenMethodSets(methods)
		checker.importBinder = pc.blockImportBinder(mod.Package, localTypes)
		checker.wildcardsDisagree = pc.wildcardsDisagree
		checker.SetNodeOrigins(mod.NodeOrigins)
		checker.kernelDefines = pc.kernelDefines
		checker.packageName = mod.Package
		checker.genericLiterals = genericLiterals
		checker.entryModule = mod == program.Entry && definesEntryMain(mod.AST)

		moduleDiags, err := checker.CheckModule(mod.AST)
		if err != nil {
			return CheckResult{Diagnostics: diagnostics}, err
		}
		if env != nil {
			explainAmbiguousImports(moduleDiags, env.ambiguousImports)
		}
		explainAmbiguousImports(moduleDiags, checker.ambiguousImports)
		if mod == program.Entry && !pc.LibraryEntry {
			moduleDiags = append(moduleDiags, checkPrivateMain(mod.AST)...)
		}
		moduleDiags = append(moduleDiags, pc.importConflictDiagnostics(mod.AST, mod.Package)...)
		moduleDiags = append(moduleDiags, checker.qualifiedTypeDiagnostics(mod.AST)...)
		if mod.Package != kernelPackageName { // the compiler supplies the kernel's own host functions
			moduleDiags = append(moduleDiags, checker.hostInteropDiagnostics(mod.AST, pc.HostTarget)...)
		}
		// An unnamed entry module's later-use facts are kept too (under "").
		laterUse[mod.Package] = checker.LaterUseTypes()
		bound[mod.Package] = checker.BoundReceivers()
		replacements = append(replacements, checker.replacements...)
		literals[mod.Package] = checker.LiteralTypes()
		returns[mod.Package] = checker.InferredReturns()
		failures[mod.Package] = checker.failures
		dropped[mod.Package] = checker.droppedAssignments
		if mod.Package != "" {
			inferred[mod.Package] = checker.Inference()
			methodSelections[mod.Package] = checker.MethodSelections()
			callableSelections[mod.Package] = checker.CallableSelections()
			patternCoverage[mod.Package] = checker.PatternCoverage()
		}

		for _, diag := range importDiags {
			diagnostics = append(diagnostics, ModuleDiagnostic{
				Package:    mod.Package,
				Files:      mod.Files,
				Diagnostic: diag,
				Source:     pc.hintForNode(mod, diag.Node),
			})
		}
		for _, diag := range moduleDiags {
			diagnostics = append(diagnostics, ModuleDiagnostic{
				Package:    mod.Package,
				Files:      mod.Files,
				Diagnostic: diag,
				Source:     pc.hintForNode(mod, diag.Node),
			})
		}
		for _, diag := range pc.collectAliasDuplicateDiagnostics(mod, seenAliases) {
			diagnostics = append(diagnostics, diag)
		}

		for _, diag := range append(pc.captureExports(mod, checker), pc.fieldMethodDiagnostics(mod, checker)...) {
			diagnostics = append(diagnostics, ModuleDiagnostic{
				Package:    mod.Package,
				Files:      mod.Files,
				Diagnostic: diag,
				Source:     pc.hintForNode(mod, diag.Node),
			})
		}
		diagnostics = append(diagnostics, pc.checkDeriveRules(mod, packages)...)
	}
	diagnostics = pc.withoutRuleEchoes(diagnostics)
	locateReplacements(program, replacements)
	for i := range diagnostics {
		diagnostics[i].Diagnostic.Message = shadow.SourceName(diagnostics[i].Diagnostic.Message)
	}
	return CheckResult{
		Diagnostics:        withoutRepeats(diagnostics),
		Packages:           shadow.SourceNames(pc.clonePackageSummaries()),
		Inferred:           inferred,
		LaterUse:           laterUse,
		Bound:              bound,
		Replacements:       replacements,
		Literals:           literals,
		Returns:            returns,
		Failures:           failures,
		DroppedAssignments: dropped,
		Methods:            methodSelections,
		Calls:              callableSelections,
		Coverage:           patternCoverage,
	}, nil
}

// PackageExports returns a shallow copy of the exported symbol table for the specified package.
func (pc *ProgramChecker) PackageExports(pkg string) map[string]Type {
	if pc == nil {
		return nil
	}
	rec, ok := pc.exports[pkg]
	if !ok || rec == nil || len(rec.symbols) == 0 {
		return nil
	}
	out := make(map[string]Type, len(rec.symbols))
	for name, typ := range rec.symbols {
		out[name] = typ
	}
	return out
}

// PackageStructs returns named struct type metadata exported by the given package.
func (pc *ProgramChecker) PackageStructs(pkg string) map[string]StructType {
	if pc == nil {
		return nil
	}
	rec, ok := pc.exports[pkg]
	if !ok || rec == nil || len(rec.structs) == 0 {
		return nil
	}
	out := make(map[string]StructType, len(rec.structs))
	for name, typ := range rec.structs {
		out[name] = typ
	}
	return out
}

// PackageInterfaces returns interface metadata exported by the given package.
func (pc *ProgramChecker) PackageInterfaces(pkg string) map[string]InterfaceType {
	if pc == nil {
		return nil
	}
	rec, ok := pc.exports[pkg]
	if !ok || rec == nil || len(rec.interfaces) == 0 {
		return nil
	}
	out := make(map[string]InterfaceType, len(rec.interfaces))
	for name, typ := range rec.interfaces {
		out[name] = typ
	}
	return out
}

// PackageFunctions returns exported top-level function signatures for the package.
func (pc *ProgramChecker) PackageFunctions(pkg string) map[string]FunctionType {
	if pc == nil {
		return nil
	}
	rec, ok := pc.exports[pkg]
	if !ok || rec == nil || len(rec.functions) == 0 {
		return nil
	}
	out := make(map[string]FunctionType, len(rec.functions))
	for name, typ := range rec.functions {
		out[name] = typ
	}
	return out
}

// Exports returns a snapshot of all package export tables collected during the last Check run.
func (pc *ProgramChecker) Exports() map[string]map[string]Type {
	if pc == nil {
		return nil
	}
	if len(pc.exports) == 0 {
		return nil
	}
	out := make(map[string]map[string]Type, len(pc.exports))
	for pkg, rec := range pc.exports {
		if rec == nil || len(rec.symbols) == 0 {
			continue
		}
		dup := make(map[string]Type, len(rec.symbols))
		for name, typ := range rec.symbols {
			dup[name] = typ
		}
		out[pkg] = dup
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// PackageImplementations returns exported implementation specs for the given package.
func (pc *ProgramChecker) PackageImplementations(pkg string) []ImplementationSpec {
	if pc == nil {
		return nil
	}
	rec, ok := pc.exports[pkg]
	if !ok || rec == nil || len(rec.impls) == 0 {
		return nil
	}
	out := make([]ImplementationSpec, len(rec.impls))
	copy(out, rec.impls)
	return out
}

// PackageMethodSets returns exported method-set specs for the given package.
func (pc *ProgramChecker) PackageMethodSets(pkg string) []MethodSetSpec {
	if pc == nil {
		return nil
	}
	rec, ok := pc.exports[pkg]
	if !ok || rec == nil || len(rec.methodSets) == 0 {
		return nil
	}
	out := make([]MethodSetSpec, len(rec.methodSets))
	copy(out, rec.methodSets)
	return out
}

func (pc *ProgramChecker) clonePackageSummaries() map[string]PackageSummary {
	if len(pc.exports) == 0 {
		return map[string]PackageSummary{}
	}
	result := make(map[string]PackageSummary, len(pc.exports))
	for name, rec := range pc.exports {
		if rec == nil {
			continue
		}
		symbols := make(map[string]ExportedSymbolSummary, len(rec.symbols))
		for symName, typ := range rec.symbols {
			symbols[symName] = ExportedSymbolSummary{
				Type:       formatType(typ),
				Visibility: "public",
			}
		}

		privateSymbols := make(map[string]ExportedSymbolSummary, len(rec.private))
		for symName, typ := range rec.private {
			privateSymbols[symName] = ExportedSymbolSummary{
				Type:       formatType(typ),
				Visibility: "private",
			}
		}

		structs := make(map[string]ExportedStructSummary, len(rec.structs))
		for structName, structType := range rec.structs {
			structs[structName] = summarizeStructType(structType)
		}

		interfaces := make(map[string]ExportedInterfaceSummary, len(rec.interfaces))
		for interfaceName, ifaceType := range rec.interfaces {
			interfaces[interfaceName] = summarizeInterfaceType(ifaceType)
		}

		functions := make(map[string]ExportedFunctionSummary, len(rec.functions))
		for fnName, fnType := range rec.functions {
			functions[fnName] = summarizeFunctionType(fnType)
		}

		impls := make([]ExportedImplementationSummary, 0, len(rec.impls))
		for _, impl := range rec.impls {
			impls = append(impls, summarizeImplementation(impl))
		}

		methodSets := make([]ExportedMethodSetSummary, 0, len(rec.methodSets))
		for _, set := range rec.methodSets {
			methodSets = append(methodSets, summarizeMethodSet(set))
		}

		summary := PackageSummary{
			Name:            name,
			Visibility:      rec.visibility,
			Symbols:         symbols,
			PrivateSymbols:  privateSymbols,
			Structs:         structs,
			Interfaces:      interfaces,
			Functions:       functions,
			Implementations: impls,
			MethodSets:      methodSets,
		}
		if summary.Visibility == "" {
			summary.Visibility = "public"
		}
		if summary.Symbols == nil {
			summary.Symbols = map[string]ExportedSymbolSummary{}
		}
		if summary.PrivateSymbols == nil {
			summary.PrivateSymbols = map[string]ExportedSymbolSummary{}
		}
		if summary.Structs == nil {
			summary.Structs = map[string]ExportedStructSummary{}
		}
		if summary.Interfaces == nil {
			summary.Interfaces = map[string]ExportedInterfaceSummary{}
		}
		if summary.Functions == nil {
			summary.Functions = map[string]ExportedFunctionSummary{}
		}
		if summary.Implementations == nil {
			summary.Implementations = []ExportedImplementationSummary{}
		}
		if summary.MethodSets == nil {
			summary.MethodSets = []ExportedMethodSetSummary{}
		}
		result[name] = summary
	}
	return result
}

// buildPrelude binds what the imports bring. A wildcard import leaves out the
// names in own and those of wildcardNames.
func (pc *ProgramChecker) buildPrelude(imports []*ast.ImportStatement, currentPackage string, own map[string]bool) (*Environment, []ImplementationSpec, []MethodSetSpec, []Diagnostic) {
	env := NewEnvironment(nil)
	var (
		impls    []ImplementationSpec
		methods  []MethodSetSpec
		diags    []Diagnostic
		hasScope bool
	)
	impls = make([]ImplementationSpec, 0, pc.visibleImpls)
	defer func() { pc.visibleImpls = max(pc.visibleImpls, len(impls)) }()
	known := map[*ast.ImplementationDefinition]bool{}
	addImplementation := func(spec *ImplementationSpec) {
		if spec.Definition == nil || !known[spec.Definition] {
			known[spec.Definition] = true
			impls = append(impls, *spec)
		}
	}
	names := pc.wildcardNames(imports, own)
	env.ambiguousImports = names.ambiguous
	hasScope = len(names.ambiguous) != 0
	seen := make(map[string]struct{})
	methodFunctions := map[string]Type{} // bound by wildcard imports
	bindImport := func(name string, typ Type, node ast.Node, namespace bool) bool {
		if name == "" {
			return false
		}
		if existing, exists := env.Lookup(name); exists &&
			(isNamedImplementationNamespaceType(existing) || isNamedImplementationNamespaceType(typ)) &&
			!sameNamedImplementation(existing, typ) {
			diags = append(diags, namedImplementationBindingCollisionDiagnostic(name, "an existing import", node))
			return false
		}
		env.Define(name, typ)
		if namespace {
			env.typeNamespaces[name] = true
		}
		hasScope = true
		return true
	}
	// Spec 6.12.0: every public name of the kernel is in scope; an import or
	// a module's own declaration of the same name takes precedence.
	if currentPackage != kernelPackageName {
		if kernel, ok := pc.exports[kernelPackageName]; ok && kernel != nil {
			for _, name := range kernel.declared {
				if typ, ok := kernel.symbols[name]; ok && typ != nil && len(names.ambiguous[name]) == 0 {
					env.Define(name, typ)
					if pc.exportTypeNamespace(kernelPackageName, name) {
						env.typeNamespaces[name] = true
					}
					hasScope = true
				}
			}
		}
	}
	for _, imp := range imports {
		if imp == nil {
			continue
		}
		pkgName := joinImportPath(imp.PackagePath)
		export, ok := pc.exports[pkgName]
		if !ok {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: import references unknown package '%s'", pkgName),
				Node:    imp,
			})
			continue
		}
		if export == nil {
			continue
		}
		if export.visibility == "private" && !imp.ForRule && pkgName != currentPackage {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: package '%s' is private", pkgName),
				Node:    imp,
			})
			continue
		}
		if !imp.ForRule {
			exposed := pc.exposedImplementations(pkgName)
			for i := range exposed {
				addImplementation(&exposed[i])
			}
		}
		if _, already := seen[pkgName]; !already && !imp.ForRule {
			seen[pkgName] = struct{}{}
			methods = appendVisibleMethodSets(methods, export.methodSets, currentPackage)
			methods = appendVisibleMethodSets(methods, pc.reexportedMethodSets(pkgName), currentPackage)
		}

		if imp.IsWildcard {
			for name, typ := range export.symbols {
				if names.hidden[name] {
					continue
				}
				if typ == nil {
					typ = UnknownType{}
				}
				method := export.methodFunctions[name]
				if known := methodFunctions[name]; known != nil && method != nil {
					if combined, ok := combineMethodFunctions(known, method); ok {
						if existing, _ := env.Lookup(name); !sameType(existing, typ) {
							typ = combined
						}
						method = combined
					}
				}
				methodFunctions[name] = method
				bindImport(name, typ, imp, pc.exportTypeNamespace(pkgName, name))
			}
			pc.addReexportsToEnv(pkgName, env, names.hidden)
			continue
		}

		if len(imp.Selectors) > 0 {
			for _, sel := range imp.Selectors {
				if sel == nil || sel.Name == nil {
					continue
				}
				alias := sel.Name.Name
				if sel.Alias != nil && sel.Alias.Name != "" {
					alias = sel.Alias.Name
				}
				diags = append(diags, staticImportDiagnostics(export, pkgName, sel)...)
				if typ, exists := export.symbols[sel.Name.Name]; exists && typ != nil {
					bindImport(alias, typ, sel, pc.exportTypeNamespace(pkgName, sel.Name.Name))
					continue
				}
				if typ, ok := pc.resolveReexportedSymbol(pkgName, sel.Name.Name); ok && typ != nil {
					bindImport(alias, typ, sel, pc.exportTypeNamespace(pkgName, sel.Name.Name))
					continue
				}
				if export.private != nil {
					if typ, exists := export.private[sel.Name.Name]; exists && imp.ForRule {
						bindImport(alias, typ, sel, pc.exportTypeNamespace(pkgName, sel.Name.Name))
						continue
					} else if exists {
						diags = append(diags, Diagnostic{
							Message: fmt.Sprintf("typechecker: package '%s' symbol '%s' is private", pkgName, sel.Name.Name),
							Node:    sel,
						})
						env.Define(alias, UnknownType{})
						hasScope = true
						continue
					}
				}
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: package '%s' has no symbol '%s'", pkgName, sel.Name.Name),
					Node:    sel,
				})
				env.Define(alias, UnknownType{})
				hasScope = true
			}
			continue
		}

		alias := pkgName
		if imp.Alias != nil && imp.Alias.Name != "" {
			alias = imp.Alias.Name
		} else if tail := lastImportSegment(imp.PackagePath); tail != "" {
			alias = tail
		}
		pkgType := PackageType{
			Package:        pkgName,
			Symbols:        nil,
			TypeNamespaces: make(map[string]bool),
		}
		if export != nil {
			symbols := make(map[string]Type, len(export.symbols))
			for name, typ := range export.symbols {
				symbols[name] = typ
			}
			pc.addReexportsToSymbols(pkgName, symbols)
			for name := range symbols {
				if pc.exportTypeNamespace(pkgName, name) {
					pkgType.TypeNamespaces[name] = true
				}
			}
			pkgType.Symbols = symbols
			pkgType.PrivateSymbols = export.private
		} else {
			pkgType.Symbols = map[string]Type{}
			pkgType.PrivateSymbols = map[string]Type{}
		}
		bindImport(alias, pkgType, imp, false)
	}

	pc.eachHomeImplementation(imports, currentPackage, addImplementation)
	methods = append(methods, pc.homeMethodSets(currentPackage)...)
	methods = dedupeMethodSets(methods)
	impls, methods = pc.withoutNamesakes(imports, impls, methods)

	if !hasScope {
		env = nil
	}
	return env, impls, methods, diags
}

func (pc *ProgramChecker) captureExports(mod *driver.Module, checker *Checker) []Diagnostic {
	if mod == nil {
		return nil
	}
	var methodQualifier func(Type) string
	methodQualifier = func(t Type) string {
		switch tv := t.(type) {
		case StructType:
			return tv.StructName
		case StructInstanceType:
			return tv.StructName
		case ArrayType:
			return "Array"
		case RangeType:
			return "Range"
		case IteratorType:
			return "Iterator"
		case FutureType:
			return "Future"
		case NullableType:
			return methodQualifier(tv.Inner)
		case AppliedType:
			return methodQualifier(tv.Base)
		case AliasType:
			return methodQualifier(tv.Target)
		default:
			return typeName(t)
		}
	}
	visibility := "public"
	if mod.AST != nil && mod.AST.Package != nil && mod.AST.Package.IsPrivate {
		visibility = "private"
	}
	export := &packageExports{
		nominals:        moduleNominalTypeNames(mod.AST),
		name:            mod.Package,
		module:          mod.AST,
		origins:         mod.NodeOrigins,
		dependencies:    moduleDependencies(mod.AST),
		visibility:      visibility,
		symbols:         make(map[string]Type),
		private:         make(map[string]Type),
		structs:         make(map[string]StructType),
		interfaces:      make(map[string]InterfaceType),
		functions:       make(map[string]FunctionType),
		typeNamespaces:  make(map[string]bool),
		methodFunctions: map[string]Type{},
	}
	if mod.AST != nil && len(mod.AST.Imports) > 0 {
		seen := make(map[string]struct{})
		for _, imp := range mod.AST.Imports {
			if imp == nil {
				continue
			}
			pkgName := joinImportPath(imp.PackagePath)
			if pkgName == "" {
				continue
			}
			if _, ok := seen[pkgName]; ok {
				continue
			}
			seen[pkgName] = struct{}{}
			export.imports = append(export.imports, pkgName)
		}
	}
	exportEnv := checker.moduleEnv
	if exportEnv == nil {
		exportEnv = checker.global
	}
	topLevel := map[ast.Node]bool{}
	if mod.AST != nil {
		for _, stmt := range mod.AST.Body {
			topLevel[stmt] = true
		}
	}
	for _, sym := range checker.ExportedSymbols() {
		export.symbols[sym.Name] = sym.Type
		if topLevel[sym.Node] {
			export.declared = append(export.declared, sym.Name)
		}
		if exportEnv.isTypeNamespace(sym.Name) {
			export.typeNamespaces[sym.Name] = true
		}
		switch t := sym.Type.(type) {
		case StructType:
			export.structs[sym.Name] = t
		case InterfaceType:
			export.interfaces[sym.Name] = t
		case FunctionType:
			export.functions[sym.Name] = t
		}
	}
	for _, impl := range checker.ModuleImplementations() {
		if impl.Definition != nil && impl.Definition.IsPrivate {
			continue
		}
		if impl.Package == "" {
			impl.Package = mod.Package
		}
		impl.HomePackage = mod.Package == kernelPackageName || driver.HomeImplementation(mod.AST, impl.Definition)
		impl.methodNames = implementationMethodNames(&impl)
		export.impls = append(export.impls, impl)
	}
	// Note: impl methods are not exported as standalone symbols. They are
	// resolved via interface/method lookup instead of importable names.
	homeTypes := export.nominals
	for _, methods := range checker.ModuleMethodSets() {
		methods.Package = mod.Package
		_, home := homeTypes[nominalBaseName(methods.Target)]
		methods.HomePackage = home || mod.Package == kernelPackageName
		export.methodSets = append(export.methodSets, methods)
	}

	methodPrivacy := func(def *ast.MethodsDefinition) map[string]bool {
		privacy := make(map[string]bool)
		if def == nil {
			return privacy
		}
		for _, fn := range def.Definitions {
			if fn == nil || fn.ID == nil {
				continue
			}
			privacy[fn.ID.Name] = fn.IsPrivate
		}
		return privacy
	}
	for _, spec := range export.methodSets {
		qualifier := methodQualifier(spec.Target)
		privacy := methodPrivacy(spec.Definition)
		for name, fn := range spec.Methods {
			key := name
			if spec.TypeQualified != nil && spec.TypeQualified[name] && qualifier != "" {
				key = fmt.Sprintf("%s.%s", qualifier, name)
			}
			export.functions[key] = fn
			if !privacy[name] && !slices.Contains(export.declared, key) {
				general := fn
				general.TypeParams = withBlockParams(spec.TypeParams, fn.TypeParams)
				if existing := export.methodFunctions[key]; existing == nil {
					export.methodFunctions[key] = general
				} else if combined, ok := combineMethodFunctions(existing, general); ok {
					export.methodFunctions[key] = combined
				}
			}
			if _, exists := export.symbols[key]; exists {
				continue
			}
			if privacy[name] {
				export.private[key] = fn
				delete(export.symbols, key)
			} else {
				export.symbols[key] = fn
				delete(export.private, key)
			}
		}
	}

	recordPrivate := func(name string) {
		if name == "" || export.private == nil || checker == nil || checker.global == nil {
			return
		}
		if _, exists := export.private[name]; exists {
			return
		}
		if typ, ok := checker.global.Lookup(name); ok && typ != nil {
			export.private[name] = typ
		}
	}
	if mod.AST != nil {
		for _, stmt := range mod.AST.Body {
			switch def := stmt.(type) {
			case *ast.StructDefinition:
				if def == nil || def.ID == nil || !def.IsPrivate {
					continue
				}
				recordPrivate(def.ID.Name)
			case *ast.InterfaceDefinition:
				if def == nil || def.ID == nil || !def.IsPrivate {
					continue
				}
				recordPrivate(def.ID.Name)
			case *ast.FunctionDefinition:
				if def == nil || def.ID == nil {
					continue
				}
				if def.IsPrivate {
					recordPrivate(def.ID.Name)
				}
			case *ast.ExternFunctionBody:
				if def != nil && def.Signature != nil && def.Signature.ID != nil && def.Signature.IsPrivate {
					recordPrivate(def.Signature.ID.Name)
				}
			case *ast.MethodsDefinition:
				for _, fn := range def.Definitions {
					if fn == nil || fn.ID == nil || !fn.IsPrivate {
						continue
					}
					recordPrivate(fn.ID.Name)
				}
			case *ast.TypeAliasDefinition:
				if def == nil || def.ID == nil || !def.IsPrivate {
					continue
				}
				recordPrivate(def.ID.Name)
			case *ast.ImplementationDefinition:
				if def == nil || def.ImplName == nil || !def.IsPrivate {
					continue
				}
				recordPrivate(def.ImplName.Name)
			}
		}
	}

	for _, name := range privateModuleBindingNames(mod.AST) {
		if _, exists := export.private[name]; exists || export.private == nil {
			continue
		}
		if typ, ok := exportEnv.Lookup(name); ok && typ != nil {
			export.private[name] = typ
		}
	}

	var exportDiags []Diagnostic
	origins := map[string]explicitImport{} // of re-exported names
	publishExport := func(name string, typ Type, node ast.Node, namespace bool, method Type, origin explicitImport) {
		if name == "" || typ == nil {
			return
		}
		if existing, exists := export.symbols[name]; exists {
			if known := export.methodFunctions[name]; method != nil && known != nil {
				if combined, ok := combineMethodFunctions(known, method); ok {
					if !sameType(existing, typ) {
						export.symbols[name] = combined
					}
					export.methodFunctions[name] = combined
					return
				}
			}
			first, reexported := origins[name]
			if !reexported {
				first = explicitImport{mod.Package, name}
			}
			if conflict := pc.exportConflict(mod.Package, first, origin, existing, typ, node); conflict != nil {
				exportDiags = append(exportDiags, *conflict)
			}
			return
		}
		export.symbols[name], origins[name] = typ, origin
		if method != nil {
			export.methodFunctions[name] = method
		}
		if namespace {
			export.typeNamespaces[name] = true
		}
		switch value := typ.(type) {
		case StructType:
			export.structs[name] = value
		case InterfaceType:
			export.interfaces[name] = value
		case FunctionType:
			export.functions[name] = value
		}
	}
	appendImport := func(pkgName string) {
		if pkgName == "" {
			return
		}
		for _, existing := range export.imports {
			if existing == pkgName {
				return
			}
		}
		export.imports = append(export.imports, pkgName)
	}
	importedPrivateSource := func(name string) bool {
		if mod == nil || mod.AST == nil || name == "" {
			return false
		}
		for _, imp := range mod.AST.Imports {
			if imp == nil || len(imp.Selectors) == 0 {
				continue
			}
			source, ok := pc.exports[joinImportPath(imp.PackagePath)]
			if !ok || source == nil || source.private == nil {
				continue
			}
			for _, selector := range imp.Selectors {
				if selector == nil || selector.Name == nil || selector.Name.Name == "" {
					continue
				}
				localName := selector.Name.Name
				if selector.Alias != nil && selector.Alias.Name != "" {
					localName = selector.Alias.Name
				}
				if localName == name && source.private[selector.Name.Name] != nil {
					return true
				}
			}
		}
		return false
	}
	if mod.AST != nil {
		for _, stmt := range mod.AST.Exports {
			if stmt == nil {
				continue
			}
			if !stmt.IsWildcard {
				if stmt.Name == nil || stmt.Name.Name == "" {
					exportDiags = append(exportDiags, Diagnostic{Message: "typechecker: named export requires a binding", Node: stmt})
					continue
				}
				name := stmt.Name.Name
				if _, private := export.private[name]; private {
					exportDiags = append(exportDiags, Diagnostic{
						Message: fmt.Sprintf("typechecker: cannot re-export private symbol '%s'", name),
						Node:    stmt,
					})
					continue
				}
				if importedPrivateSource(name) {
					exportDiags = append(exportDiags, Diagnostic{
						Message: fmt.Sprintf("typechecker: cannot re-export private symbol '%s'", name),
						Node:    stmt,
					})
					continue
				}
				if checker == nil || checker.global == nil {
					exportDiags = append(exportDiags, Diagnostic{Message: fmt.Sprintf("typechecker: export references unknown symbol '%s'", name), Node: stmt})
					continue
				}
				typ, ok := checker.global.Lookup(name)
				if !ok || typ == nil {
					exportDiags = append(exportDiags, Diagnostic{Message: fmt.Sprintf("typechecker: export references unknown symbol '%s'", name), Node: stmt})
					continue
				}
				publishExport(name, typ, stmt, exportEnv.isTypeNamespace(name), nil, pc.importedSource(mod.AST, explicitImport{mod.Package, name}))
				continue
			}

			pkgName := joinImportPath(stmt.PackagePath)
			source, ok := pc.exports[pkgName]
			if !ok || source == nil {
				exportDiags = append(exportDiags, Diagnostic{Message: fmt.Sprintf("typechecker: wildcard export references unknown package '%s'", pkgName), Node: stmt})
				continue
			}
			if source.visibility == "private" && pkgName != mod.Package {
				exportDiags = append(exportDiags, Diagnostic{Message: fmt.Sprintf("typechecker: package '%s' is private", pkgName), Node: stmt})
				continue
			}
			appendImport(pkgName)
			export.wildcards = append(export.wildcards, pkgName)
			for _, name := range slices.Sorted(maps.Keys(source.symbols)) {
				publishExport(name, source.symbols[name], stmt, pc.exportTypeNamespace(pkgName, name), source.methodFunctions[name], explicitImport{pkgName, name})
			}
		}
	}

	if _, declared := export.symbols["String"].(StructType); declared && mod.Package == stringPackageName {
		// The declaration only gives the primitive type its methods a home.
		export.symbols["String"] = PrimitiveType{Kind: PrimitiveString}
	}
	pc.exports[mod.Package] = export
	return exportDiags
}

func joinImportPath(parts []*ast.Identifier) string {
	if len(parts) == 0 {
		return ""
	}
	names := make([]string, 0, len(parts))
	for _, id := range parts {
		if id == nil || id.Name == "" {
			continue
		}
		names = append(names, id.Name)
	}
	return strings.Join(names, ".")
}

func (pc *ProgramChecker) hintForNode(mod *driver.Module, node ast.Node) SourceHint {
	if mod == nil {
		return SourceHint{}
	}
	hint := SourceHint{}
	if node != nil {
		span := node.Span()
		if span.Start.Line > 0 && span.Start.Column > 0 {
			hint.Line = span.Start.Line
			hint.Column = span.Start.Column
		}
		if span.End.Line > 0 && span.End.Column > 0 {
			hint.EndLine = span.End.Line
			hint.EndColumn = span.End.Column
		}
	}
	if node != nil && mod.NodeOrigins != nil {
		if path, ok := mod.NodeOrigins[node]; ok && path != "" {
			hint.Path = path
			return hint
		}
	}
	if node != nil && hint.Line == 0 && hint.Column == 0 && hint.EndLine == 0 && hint.EndColumn == 0 {
		return hint
	}
	if len(mod.Files) > 0 {
		hint.Path = mod.Files[0]
	}
	return hint
}
