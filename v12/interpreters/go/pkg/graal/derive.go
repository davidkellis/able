package graal

import (
	"errors"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// A derive has to prove its field obligations even in dynamic source or with
// the optional source checker disabled. Check a separate AST so the checker's
// type inference cannot change what the compiler lowers.
func checkSourceDerives(path string, searchPaths []driver.SearchPath, program *driver.Program) error {
	if !programHasDerives(program) {
		return nil
	}
	if checkedLaterUse.program != nil {
		return deriveFailure(*checkedLaterUse.program)
	}
	library := libraryDerives(program)
	if library != "" && (provenDerives[library] || provenByLinkedPrograms(program)) {
		return nil
	}
	if load := checkedLaterUse.loadBound; load != nil && checkedLaterUse.path == path {
		result, err := load() // the same check; the facts it finds are used later
		if err != nil {
			return err
		}
		return noteProvenDerives(library, deriveFailure(result))
	}
	loader, err := driver.NewLoader(searchPaths)
	if err != nil {
		return err
	}
	defer loader.Close()
	checkingProgram, err := loader.LoadWithOptions(path, compilerLoadOptions())
	if err != nil {
		return err
	}
	result, err := typechecker.NewProgramChecker().Check(checkingProgram)
	if err != nil {
		return err
	}
	return noteProvenDerives(library, deriveFailure(result))
}

// provenDerives has the libraries, by libraryDerives, whose derives a
// compilation of this process has proved.
var provenDerives = map[string]bool{}

// libraryDerives identifies the source of the library packages of a program
// when no other package has a derive. The proof of a derive reads only its
// package and those it depends on, so it then holds for every such program.
func libraryDerives(program *driver.Program) string {
	for _, module := range program.Modules {
		if module != nil && module.AST != nil && !libraryPackage(module.Package) && moduleHasDerives(module) {
			return ""
		}
	}
	return librarySources(program)
}

// provenByLinkedPrograms reports that programs that are loaded already have
// all library packages of this one. Their compilation has proved the derives.
func provenByLinkedPrograms(program *driver.Program) bool {
	if libraryHashes == nil {
		setLibraryHashes(program)
	}
	var modules []deadCodeModule
	for _, module := range program.Modules {
		if module != nil {
			modules = append(modules, deadCodeModule{full: module.Package})
		}
	}
	return inLinkedPrograms(activeLinkedLibraries(), modules)
}

func noteProvenDerives(library string, failure error) error {
	if library != "" && failure == nil {
		if len(provenDerives) >= 256 {
			clear(provenDerives)
		}
		provenDerives[library] = true
	}
	return failure
}

func deriveFailure(result typechecker.CheckResult) error {
	for _, diagnostic := range result.Diagnostics {
		if declaration, ok := diagnostic.Diagnostic.Node.(*ast.ImplementationDefinition); ok && declaration.Derived {
			return errors.New(typechecker.DescribeModuleDiagnostic(diagnostic))
		}
	}
	return nil
}

func programHasDerives(program *driver.Program) bool {
	for _, module := range program.Modules {
		if module != nil && module.AST != nil && moduleHasDerives(module) {
			return true
		}
	}
	return false
}

func moduleHasDerives(module *driver.Module) bool {
	return bodyHasDerives(module.AST.Body)
}

func bodyHasDerives(body []ast.Statement) bool {
	for _, statement := range body {
		if declaration, ok := statement.(*ast.ImplementationDefinition); ok && declaration.Derived {
			return true
		}
	}
	return false
}

// expandDerives fills the derives of a single source file, and the parameter
// types that its implementations leave out.
func expandDerives(filename string, module *ast.Module) error {
	derive.FillImplementationTypes(module, nil)
	origins := map[ast.Node]string{}
	for _, statement := range module.Body {
		origins[statement] = filename
	}
	return derive.Expand(module, nil, origins)
}
