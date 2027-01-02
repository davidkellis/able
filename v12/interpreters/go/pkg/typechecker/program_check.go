//go:build !(js && wasm)

package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/shadow"
)

// programCheck is one run of a ProgramChecker over the modules of a program.
type programCheck struct {
	pc       *ProgramChecker
	program  *driver.Program
	packages map[string]*ast.Module

	diagnostics        []ModuleDiagnostic
	inferred           map[string]InferenceMap
	laterUse           map[string]InferenceMap
	bound              map[string]BoundReceiverMap
	replacements       []Replacement
	literals           map[string]LiteralTypeMap
	returns            map[string]LiteralTypeMap
	failures           map[string]map[ast.Node]DeclaredFailure
	dropped            map[string]map[*ast.AssignmentExpression]string
	methodSelections   map[string]MethodSelectionMap
	callableSelections map[string]CallableSelectionMap
	patternCoverage    map[string]PatternCoverageMap
	seenAliases        map[string]aliasDeclInfo
	genericLiterals    *genericLiteralRegistry
}

func (pc *ProgramChecker) begin() *programCheck {
	return &programCheck{
		pc:                 pc,
		inferred:           map[string]InferenceMap{},
		laterUse:           map[string]InferenceMap{},
		bound:              map[string]BoundReceiverMap{},
		literals:           map[string]LiteralTypeMap{},
		returns:            map[string]LiteralTypeMap{},
		failures:           map[string]map[ast.Node]DeclaredFailure{},
		dropped:            map[string]map[*ast.AssignmentExpression]string{},
		methodSelections:   map[string]MethodSelectionMap{},
		callableSelections: map[string]CallableSelectionMap{},
		patternCoverage:    map[string]PatternCoverageMap{},
		seenAliases:        map[string]aliasDeclInfo{},
		genericLiterals:    newGenericLiteralRegistry(),
	}
}

// expand prepares the modules of program, those that are not yet.
func (p *programCheck) expand(program *driver.Program) error {
	if program == nil {
		return fmt.Errorf("typechecker: program is nil")
	}
	p.program, p.packages = program, driver.PackageModules(program)
	return driver.ExpandDerivedImplementations(program)
}

// Check walks every module in the supplied program, returning diagnostics and package summaries.
func (pc *ProgramChecker) Check(program *driver.Program) (CheckResult, error) {
	p := pc.begin()
	if err := p.expand(program); err != nil {
		return CheckResult{}, err
	}
	for _, mod := range driver.KernelFirst(program.Modules) {
		if err := p.module(mod); err != nil {
			return CheckResult{Diagnostics: p.diagnostics}, err
		}
	}
	result := p.result()
	result.Packages = shadow.SourceNames(pc.clonePackageSummaries())
	return result, nil
}

// ImportedCheck has checked the packages before the entry of a program. The
// entry is checked from there, as Check would after the same packages.
type ImportedCheck struct{ check *programCheck }

// CheckImported checks all modules of program except its entry, which is the
// last of them.
func CheckImported(program *driver.Program) (*ImportedCheck, error) {
	p := NewProgramChecker().begin()
	if err := p.expand(program); err != nil {
		return nil, err
	}
	for _, mod := range driver.KernelFirst(program.Modules) {
		if mod == program.Entry {
			continue
		}
		if err := p.module(mod); err != nil {
			return nil, err
		}
	}
	p.program, p.packages = nil, nil
	return &ImportedCheck{p}, nil
}

// CheckEntry checks the entry of a program with the same modules before it. It
// changes what CheckImported has left. The result has no package summaries.
// evaluates is ProgramChecker.EvaluatesEntry.
func (i *ImportedCheck) CheckEntry(program *driver.Program, evaluates bool) (CheckResult, error) {
	i.check.pc.EvaluatesEntry = evaluates
	if err := i.check.expand(program); err != nil {
		return CheckResult{}, err
	}
	if err := i.check.module(program.Entry); err != nil {
		return CheckResult{Diagnostics: i.check.diagnostics}, err
	}
	return i.check.result(), nil
}

func (p *programCheck) module(mod *driver.Module) error {
	if mod == nil || mod.AST == nil {
		return nil
	}
	pc := p.pc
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
	checker.untyped = pc.untyped
	checker.genericLiterals = p.genericLiterals
	checker.entryModule = mod == p.program.Entry && definesEntryMain(mod.AST)

	if pc.EvaluatesEntry && mod == p.program.Entry {
		checker.EvaluatesExpressions(mod.AST, EvaluatedStatements(mod.AST.Body))
	}
	moduleDiags, err := checker.CheckModule(mod.AST)
	if err != nil {
		return err
	}
	if env != nil {
		explainAmbiguousImports(moduleDiags, env.ambiguousImports)
	}
	explainAmbiguousImports(moduleDiags, checker.ambiguousImports)
	if mod == p.program.Entry && !pc.LibraryEntry {
		moduleDiags = append(moduleDiags, checkPrivateMain(mod.AST)...)
	}
	moduleDiags = append(moduleDiags, pc.importConflictDiagnostics(mod.AST, mod.Package)...)
	moduleDiags = append(moduleDiags, checker.qualifiedTypeDiagnostics(mod.AST)...)
	if mod.Package != kernelPackageName { // the compiler supplies the kernel's own host functions
		moduleDiags = append(moduleDiags, checker.hostInteropDiagnostics(mod.AST, pc.HostTarget)...)
	}
	// An unnamed entry module's later-use facts are kept too (under "").
	p.laterUse[mod.Package] = checker.LaterUseTypes()
	p.bound[mod.Package] = checker.BoundReceivers()
	p.replacements = append(p.replacements, checker.replacements...)
	p.literals[mod.Package] = checker.LiteralTypes()
	p.returns[mod.Package] = checker.InferredReturns()
	p.failures[mod.Package] = checker.failures
	p.dropped[mod.Package] = checker.droppedAssignments
	if mod.Package != "" {
		p.inferred[mod.Package] = checker.Inference()
		p.methodSelections[mod.Package] = checker.MethodSelections()
		p.callableSelections[mod.Package] = checker.CallableSelections()
		p.patternCoverage[mod.Package] = checker.PatternCoverage()
	}

	for _, diag := range importDiags {
		p.diagnostics = append(p.diagnostics, ModuleDiagnostic{
			Package:    mod.Package,
			Files:      mod.Files,
			Diagnostic: diag,
			Source:     pc.hintForNode(mod, diag.Node),
			Notes:      pc.noteHints(mod, diag.Notes),
		})
	}
	for _, diag := range moduleDiags {
		p.diagnostics = append(p.diagnostics, ModuleDiagnostic{
			Package:    mod.Package,
			Files:      mod.Files,
			Diagnostic: diag,
			Source:     pc.hintForNode(mod, diag.Node),
			Notes:      pc.noteHints(mod, diag.Notes),
		})
	}
	for _, diag := range pc.collectAliasDuplicateDiagnostics(mod, p.seenAliases) {
		p.diagnostics = append(p.diagnostics, diag)
	}

	for _, diag := range append(pc.captureExports(mod, checker), pc.fieldMethodDiagnostics(mod, checker)...) {
		p.diagnostics = append(p.diagnostics, ModuleDiagnostic{
			Package:    mod.Package,
			Files:      mod.Files,
			Diagnostic: diag,
			Source:     pc.hintForNode(mod, diag.Node),
			Notes:      pc.noteHints(mod, diag.Notes),
		})
	}
	p.diagnostics = append(p.diagnostics, pc.checkDeriveRules(mod, p.packages)...)
	return nil
}

func (p *programCheck) result() CheckResult {
	diagnostics := p.pc.withoutRuleEchoes(p.diagnostics)
	locateReplacements(p.program, p.replacements)
	for i := range diagnostics {
		diagnostics[i].Diagnostic.Message = shadow.SourceName(diagnostics[i].Diagnostic.Message)
	}
	return CheckResult{
		Diagnostics:        withoutRepeats(diagnostics),
		Inferred:           p.inferred,
		LaterUse:           p.laterUse,
		Bound:              p.bound,
		Replacements:       p.replacements,
		Literals:           p.literals,
		Returns:            p.returns,
		Instances:          p.pc.untypedInstances(),
		Failures:           p.failures,
		DroppedAssignments: p.dropped,
		Methods:            p.methodSelections,
		Calls:              p.callableSelections,
		Coverage:           p.patternCoverage,
	}
}
