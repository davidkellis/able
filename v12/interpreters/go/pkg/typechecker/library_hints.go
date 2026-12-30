//go:build !(js && wasm)

package typechecker

import (
	"slices"

	"able/interpreter-go/pkg/driver"
)

// CheckWithLibraryHints checks program. When that finds errors, it checks once
// more with the whole installed library loaded, so that a message about a
// missing method or implementation can name the import that provides it. A
// correct program never loads the library.
func CheckWithLibraryHints(newChecker func() *ProgramChecker, program *driver.Program, loadWithLibrary func() (*driver.Program, error)) (CheckResult, error) {
	result, err := newChecker().Check(program)
	if err != nil || !HasErrors(result.Diagnostics) {
		return result, err
	}
	whole, err := loadWithLibrary()
	if err != nil {
		return result, nil
	}
	own := make(map[string]bool, len(program.Modules))
	for _, mod := range program.Modules {
		own[mod.Package] = true
	}
	// Packages the program does not load come first: hints name packages that
	// are already checked.
	whole.Modules = slices.Concat(
		slices.DeleteFunc(slices.Clone(whole.Modules), func(mod *driver.Module) bool { return own[mod.Package] && !mod.Library }),
		slices.DeleteFunc(slices.Clone(whole.Modules), func(mod *driver.Module) bool { return !own[mod.Package] || mod.Library }))
	checker := newChecker()
	checker.notLoaded = make(map[string]bool)
	for _, mod := range whole.Modules {
		if !own[mod.Package] {
			checker.notLoaded[mod.Package] = true
		}
	}
	hinted, err := checker.Check(whole)
	if err != nil {
		return result, nil
	}
	diagnostics := slices.DeleteFunc(hinted.Diagnostics, func(diagnostic ModuleDiagnostic) bool { return !own[diagnostic.Package] })
	if len(diagnostics) == len(result.Diagnostics) {
		result.Diagnostics = diagnostics
	}
	return result, nil
}
