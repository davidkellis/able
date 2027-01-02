package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// The compiler asks the checker about code that is loaded at run time where it
// finds no type itself (later_use_types.go): any product of a method's result
// is such a place. The answer needs the types of all that the unit imports. So
// a server keeps the checker as it is after the imported packages, with an
// image of it (state_image.go), and checks the unit alone from there.
//
// The checker changes the syntax trees that it reads. It has modules of its
// own, not those that the compiler lowers.

type keptCheck struct {
	imports string // of the unit it was made for
	process processState
	modules []*driver.Module
	check   *typechecker.ImportedCheck
	image   *stateImage
	used    bool // a unit may have changed it
}

const keptCheckLimit = 3

// keptChecks has the last used first.
var keptChecks []*keptCheck

// checkUnit checks the program of a unit that is loaded at run time.
func checkUnit(load func(kept []*driver.Module) (*driver.Program, error), unit *ast.Module) (*driver.Program, typechecker.CheckResult, error) {
	if !keepsLibraries {
		return checkWhole(load)
	}
	imports, process := importsOf(unit), currentProcessState()
	for i, kept := range keptChecks {
		if kept.imports != imports || !kept.process.same(process) {
			continue
		}
		kept.restore()
		kept.used = true
		keptChecks = slices.Insert(slices.Delete(keptChecks, i, i+1), 0, kept)
		program, err := load(kept.modules)
		if err != nil {
			return nil, typechecker.CheckResult{}, err
		}
		if before, ok := modulesBeforeUnit(program); ok && slices.Equal(before, kept.modules) {
			result, err := kept.check.CheckEntry(program, plainEvaluation)
			return program, result, err
		}
		noteReuse("the packages are checked again")
		keptChecks = slices.Delete(keptChecks, 0, 1)
		break
	}
	program, err := load(nil)
	if err != nil {
		return nil, typechecker.CheckResult{}, err
	}
	before, ok := modulesBeforeUnit(program)
	if !ok {
		return checkProgram(program)
	}
	kept := &keptCheck{imports: imports, process: process, modules: slices.Clone(before), used: true}
	if kept.check, err = typechecker.CheckImported(program); err != nil {
		return nil, typechecker.CheckResult{}, err
	}
	if kept.image, err = takeImage(&kept.modules, &kept.check); err != nil {
		noteReuse("the checked packages are not kept: %v", err)
	} else {
		keptChecks = slices.Insert(keptChecks, 0, kept)
		if len(keptChecks) > keptCheckLimit {
			clear(keptChecks[keptCheckLimit:])
			keptChecks = keptChecks[:keptCheckLimit]
		}
	}
	result, err := kept.check.CheckEntry(program, plainEvaluation)
	return program, result, err
}

func checkWhole(load func(kept []*driver.Module) (*driver.Program, error)) (*driver.Program, typechecker.CheckResult, error) {
	program, err := load(nil)
	if err != nil {
		return nil, typechecker.CheckResult{}, err
	}
	return checkProgram(program)
}

func checkProgram(program *driver.Program) (*driver.Program, typechecker.CheckResult, error) {
	checker := typechecker.NewProgramChecker()
	checker.EvaluatesEntry = plainEvaluation
	result, err := checker.Check(program)
	return program, result, err
}

// modulesBeforeUnit are the modules of a program when its entry is the last.
func modulesBeforeUnit(program *driver.Program) ([]*driver.Module, bool) {
	if _, ok := importedModules(program); !ok || program.Modules[len(program.Modules)-1] != program.Entry {
		return nil, false
	}
	return program.Modules[:len(program.Modules)-1], true
}

func (k *keptCheck) restore() {
	if k.used {
		k.image.restore()
		k.used = false
	}
}
