package graal

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

// Code that a running program loads is compiled with all it imports: a line of
// three words together with the library. The server (compile_server.go) lowers
// the declarations of the imported packages once for many such units. They
// come before those of the unit, which nothing in them can refer to.
//
// What the compiler knows when they are done is its state: the variables of
// compilerState, and what those lead to. A unit changes that state in many
// places: a library type gets another implementation, a generic function
// another specialization. So a keptLibrary has an image of the state
// (state_image.go). Each unit begins with the state as the image has it.
//
// The declarations of imported packages are lowered without the inputs that
// belong to one unit (withoutUnitInputs), in a process that serves one unit
// too. So nothing about them can depend on the unit, and a server compiles what
// a process of its own compiles. All other variables must be the same as when
// the library was lowered, or it is lowered again.

// keepsLibraries makes the process keep them: that of a server does.
var keepsLibraries bool

// keptLibraryLimit bounds the memory. Packages loaded at run time mostly import
// the same few bundles.
const keptLibraryLimit = 3

// keptLibraries has the last used first.
var keptLibraries []*keptLibrary

type keptLibrary struct {
	imports string // of the unit it was lowered for
	program string // importedProgram
	process processState
	modules []keptModule
	inputs  []reflect.Value // of stateVariables, before the packages were lowered

	lowered *loweredPackages
	state   *stateImage
	calls   map[*ast.Module][]functionCalls // libraryCallGraph
	used    bool                            // a unit may have changed the objects of state

	// source has the modules before lowering, which the steps that look at the
	// whole program read.
	source      []*driver.Module
	sourceImage *stateImage
	sourceUsed  bool
}

// keptModule identifies the source of a package.
type keptModule struct {
	name    string
	files   []driver.SourceFileSnapshot
	library bool
}

// processState is what the compiler asks the system for.
type processState struct {
	directory   string
	environment []string
}

func currentProcessState() processState {
	directory, _ := os.Getwd()
	return processState{directory, os.Environ()}
}

func (p processState) same(other processState) bool {
	return p.directory == other.directory && slices.Equal(p.environment, other.environment)
}

// loweredPackages are the imported packages of a program.
type loweredPackages struct {
	units map[string]*pkgScope
	order []*pkgScope
	// origins names the files of sourceOrigins.
	origins []string
}

// unitInputs are the variables that belong to one unit. Lowering an imported
// package does not see them.
func unitInputs() []any {
	return []any{&dynamicDeclarationContext, &compilingDynamicGlobals, &incomingDynamicTypeImports, &incomingInterfaceDemands,
		&incomingDynamicGeneric, &incomingScopedProgram, &dynamicEvaluationFile, &dynamicEvaluationBindings, &evaluatedProgram, &plainEvaluation, &compilingUnit, &dynamicUnitPackage,
		&linkedLibraries, &linkingDisabled, &scopedProgram, &libraryHashes, &packageSources, &evaluationFailures, &openValues}
}

// stateVariables are those that an image of the state has: all except the
// inputs of a unit. checkedLaterUse stays out as well. It has answers of the
// checker, which for the files of an imported package do not depend on the unit
// (library_facts.go). libraryCallGraph is set with the image.
func stateVariables() []any {
	excluded := append(unitInputs(), &checkedLaterUse, &libraryCallGraph)
	variables := slices.DeleteFunc(slices.Clone(compilerState), func(variable any) bool { return slices.Contains(excluded, variable) })
	return append(append(variables, syntaxMemos()...), &implementationMemo, &receiverReuse)
}

// importedProgram is the package of the running program when it is one of
// modules. Its classes have the names that they have in that program.
func importedProgram(modules []*driver.Module) string {
	if context := compilingDynamicGlobals; context != nil {
		for _, module := range modules {
			if module.Package == context.program {
				return context.program
			}
		}
	}
	return ""
}

// withoutUnitInputs hides what belongs to the unit, until the returned function
// runs. modules are the packages that are lowered meanwhile.
func withoutUnitInputs(modules []*driver.Module) func() {
	own, inputs := importedProgram(modules), unitInputs()
	values := make([]reflect.Value, len(inputs))
	for i, variable := range inputs {
		value := reflect.ValueOf(variable).Elem()
		values[i] = reflect.New(value.Type()).Elem()
		values[i].Set(value)
		value.SetZero()
	}
	compilingDynamicGlobals = &dynamicGlobalContext{program: own}
	for _, module := range modules {
		if module.Package == own {
			noteNominalPrefixes(module, "")
		}
	}
	scopedProgram = &scopedProgramSource{Version: 1, Dynamic: true}
	for _, module := range modules {
		record := scopedModuleSource{Name: module.Package}
		for _, file := range module.SourceFiles {
			record.Files = append(record.Files, scopedSourceFile{Path: file.Path})
		}
		scopedProgram.Modules = append(scopedProgram.Modules, record)
	}
	return func() {
		for i, variable := range inputs {
			reflect.ValueOf(variable).Elem().Set(values[i])
		}
	}
}

// importedModules are the modules of a program when they can be lowered before
// its unit, which then is the last one.
func importedModules(program *driver.Program) ([]*driver.Module, bool) {
	modules := slices.DeleteFunc(slices.Clone(driver.KernelFirst(program.Modules)), func(module *driver.Module) bool { return module == nil || module.AST == nil })
	last := len(modules) - 1
	if last < 1 || modules[last] != program.Entry {
		return nil, false
	}
	for _, module := range modules[:last] {
		if module.Package == program.Entry.Package || len(module.SourceFiles) == 0 {
			return nil, false
		}
	}
	return modules[:last], true
}

func keptModulesOf(modules []*driver.Module) []keptModule {
	kept := make([]keptModule, len(modules))
	for i, module := range modules {
		kept[i] = keptModule{module.Package, slices.Clone(module.SourceFiles), module.Library}
	}
	return kept
}

func valuesOf(variables []any) []reflect.Value {
	values := make([]reflect.Value, len(variables))
	for i, variable := range variables {
		values[i] = copyOfState(reflect.ValueOf(variable).Elem())
	}
	return values
}

// lowerImportedPackages lowers the packages before the unit, or takes them from
// a program that had the same.
func lowerImportedPackages(modules []*driver.Module) (*loweredPackages, error) {
	if !keepsLibraries {
		return lowerPackagesAlone(modules)
	}
	identity, process, variables := keptModulesOf(modules), currentProcessState(), stateVariables()
	own := importedProgram(modules)
	for i, kept := range keptLibraries {
		if kept.program != own || !kept.process.same(process) || !reflect.DeepEqual(kept.modules, identity) {
			continue
		}
		if changed := kept.changedInput(variables); changed != "" {
			noteReuse("the library is lowered again: %s", changed)
			break
		}
		kept.restore()
		libraryCallGraph = kept.calls
		kept.used = true
		keptLibraries = slices.Insert(slices.Delete(keptLibraries, i, i+1), 0, kept)
		return kept.lowered.copy(), nil
	}
	kept := &keptLibrary{program: own, modules: identity, process: process, inputs: valuesOf(variables)}
	lowered, err := lowerPackagesAlone(modules)
	if err != nil {
		return nil, err
	}
	kept.lowered, kept.calls = lowered.copy(), libraryCallGraph
	if kept.state, err = takeImage(append(variables, &kept.lowered)...); err != nil {
		noteReuse("the library is not kept: %v", err)
		return lowered, nil
	}
	kept.used = true
	keptLibraries = slices.DeleteFunc(keptLibraries, func(other *keptLibrary) bool { return reflect.DeepEqual(other.modules, identity) })
	keptLibraries = slices.Insert(keptLibraries, 0, kept)
	if len(keptLibraries) > keptLibraryLimit {
		clear(keptLibraries[keptLibraryLimit:])
		keptLibraries = keptLibraries[:keptLibraryLimit]
	}
	return lowered, nil
}

func lowerPackagesAlone(modules []*driver.Module) (*loweredPackages, error) {
	defer withoutUnitInputs(modules)()
	lowered := &loweredPackages{units: map[string]*pkgScope{}}
	for _, module := range modules {
		scope, err := lowerModule(module, packageNominalPrefix(module.Package), lowered.units, false)
		if err != nil {
			return nil, err
		}
		lowered.order = append(lowered.order, scope)
	}
	libraryCallGraph = map[*ast.Module][]functionCalls{}
	for _, scope := range lowered.order {
		libraryCallGraph[scope.ast] = callsOfFunctions(scope.ast)
	}
	libraryOrigins, sourceOrigins = sourceOrigins, map[ast.Node]string{}
	seen := map[string]bool{}
	for _, path := range libraryOrigins {
		seen[path] = true
	}
	lowered.origins = sortedKeys(seen)
	return lowered, nil
}

func (l *loweredPackages) copy() *loweredPackages {
	units := make(map[string]*pkgScope, len(l.units))
	for name, scope := range l.units {
		units[name] = scope
	}
	return &loweredPackages{units, slices.Clone(l.order), l.origins}
}

// changedInput names a variable that is not as it was before the packages were
// lowered.
func (k *keptLibrary) changedInput(variables []any) string {
	for i, variable := range variables {
		if value := reflect.ValueOf(variable).Elem(); !reflect.DeepEqual(value.Interface(), k.inputs[i].Interface()) {
			return fmt.Sprintf("variable %d, a %s", i, value.Type())
		}
	}
	return ""
}

func (k *keptLibrary) restore() {
	if k.used {
		k.state.restore()
		k.used = false
		return
	}
	k.state.restoreRoots()
}

// releaseUnit drops what the last unit has added to what is kept.
func releaseUnit() {
	for _, kept := range keptChecks {
		kept.restore()
	}
	for _, kept := range keptLibraries {
		if kept.used {
			kept.state.restore()
			kept.used = false
		}
		if kept.sourceUsed {
			kept.sourceImage.restore()
			kept.sourceUsed = false
		}
	}
}

// forgetSource drops modules that the next unit cannot use.
func (k *keptLibrary) forgetSource() { k.source, k.sourceImage, k.sourceUsed = nil, nil, false }

// importsOf writes what a module imports, in blocks too.
func importsOf(module *ast.Module) string {
	var imports []string
	ast.Walk(module, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.ImportStatement:
			imports = append(imports, joinPath(n.PackagePath))
		case *ast.ExportStatement:
			imports = append(imports, joinPath(n.PackagePath))
		}
		return true
	})
	slices.Sort(imports)
	return strings.Join(slices.Compact(imports), " ")
}

// loadUnit loads a program whose entry is loaded at run time. It takes the
// other modules from a kept library where it can.
func loadUnit(load func(kept []*driver.Module) (*driver.Program, error), unit *ast.Module) (*driver.Program, error) {
	if !keepsLibraries {
		return load(nil)
	}
	imports, process := importsOf(unit), currentProcessState()
	for _, kept := range keptLibraries {
		if kept.imports != imports || !kept.process.same(process) || kept.source == nil {
			continue
		}
		if kept.sourceUsed {
			kept.sourceImage.restore()
		}
		kept.sourceUsed = true
		program, err := load(kept.source)
		if err != nil || slices.Equal(program.Modules[:max(0, len(program.Modules)-1)], kept.source) {
			return program, err
		}
		for i, module := range program.Modules {
			if i >= len(kept.source) || module != kept.source[i] {
				noteReuse("package %s has changed", module.Package)
			}
		}
		kept.forgetSource()
		break
	}
	program, err := load(nil)
	if err != nil {
		return nil, err
	}
	modules, ok := importedModules(program)
	if !ok {
		return program, nil
	}
	identity := keptModulesOf(modules)
	for _, kept := range keptLibraries {
		if kept.process.same(process) && reflect.DeepEqual(kept.modules, identity) {
			// These modules are used again, those that were lowered are not.
			kept.imports, kept.source = imports, slices.Clone(program.Modules[:len(program.Modules)-1])
			noteWithoutReplace(kept.source)
			if kept.sourceImage, err = takeImage(&kept.source); err != nil {
				noteReuse("the modules are not kept: %v", err)
				kept.forgetSource()
			} else {
				kept.sourceUsed = true
			}
			break
		}
	}
	return program, nil
}

var debugOutput = os.Stderr // of the process, not the one that an answer contains

func noteReuse(format string, arguments ...any) {
	if os.Getenv("ABLE_GRAAL_REUSE_DEBUG") != "" {
		fmt.Fprintf(debugOutput, "ablegraal: "+format+"\n", arguments...)
	}
}
