package graal

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// libraryFacts are the checker's facts (later_use_types.go) about the files of
// the library packages. They depend on no other package, so a process that
// compiles for a running program (compile_server.go) checks the library once,
// and not again for every definition that lowers a function of it.
type libraryFacts struct {
	files    map[string]bool
	bound    map[boundReceiverKey]typechecker.BoundReceiver
	failures map[boundReceiverKey]failureRule
	literals map[boundReceiverKey]ast.TypeExpression
}

// keptLibraryFacts has the facts of the library sources with the hash source.
var keptLibraryFacts struct {
	source string
	facts  *libraryFacts
}

// useLibraryFacts answers questions about library files from the facts kept
// for the same sources.
func useLibraryFacts(program *driver.Program) {
	if checkedLaterUse.loadBound == nil {
		return
	}
	if source := librarySources(program); source != "" && source == keptLibraryFacts.source {
		checkedLaterUse.library = keptLibraryFacts.facts
	}
}

func keepLibraryFacts(program *driver.Program, result typechecker.CheckResult) {
	source := librarySources(program)
	if source == "" || source == keptLibraryFacts.source {
		return
	}
	facts := &libraryFacts{files: map[string]bool{}}
	for _, module := range program.Modules {
		if module == nil || module.AST == nil || !libraryPackage(module.Package) {
			continue
		}
		for _, file := range module.SourceFiles {
			if absolute, err := filepath.Abs(file.Path); err == nil {
				facts.files[absolute] = true
			}
		}
	}
	facts.bound = factsOfFiles(boundReceiverTable(result), facts.files)
	facts.failures = factsOfFiles(declaredFailureTable(result), facts.files)
	facts.literals = factsOfFiles(checkedTypeTable(result.Literals), facts.files)
	keptLibraryFacts.source, keptLibraryFacts.facts = source, facts
}

func factsOfFiles[T any](table map[boundReceiverKey]T, files map[string]bool) map[boundReceiverKey]T {
	kept := map[boundReceiverKey]T{}
	for key, fact := range table {
		if files[key.file] {
			kept[key] = fact
		}
	}
	return kept
}

// librarySources identifies the sources of the library packages of a program.
func librarySources(program *driver.Program) string {
	hash := sha256.New()
	for _, module := range program.Modules {
		if module == nil || module.AST == nil || !libraryPackage(module.Package) {
			continue
		}
		if len(module.SourceFiles) == 0 {
			return ""
		}
		fmt.Fprintf(hash, "%s\n", module.Package)
		for _, file := range module.SourceFiles {
			fmt.Fprintf(hash, "%s\n%x\n", file.Path, file.SHA256)
		}
	}
	return string(hash.Sum(nil))
}

// partialFacts says which tables of checkedLaterUse are those of the library
// alone, standing in for the facts of the whole program.
type partialFacts struct{ bound, failures, literals bool }

// needFacts fills table before key is looked up. The kept table of the library
// serves until a question about another file needs the whole program. What the
// compiler does once a table is there is then the same as without kept facts.
func needFacts[T any](table *map[boundReceiverKey]T, partial *bool, key boundReceiverKey, kept func(*libraryFacts) map[boundReceiverKey]T,
	load func() (typechecker.CheckResult, error), read func(typechecker.CheckResult) map[boundReceiverKey]T) {
	library := checkedLaterUse.library
	covered := library != nil && library.files[key.file]
	switch {
	case *table != nil && (!*partial || covered) || *table == nil && load == nil:
	case covered:
		*table, *partial = kept(library), true
	default:
		*table, *partial = map[boundReceiverKey]T{}, false
		if result, err := load(); err == nil {
			*table = read(result)
		}
	}
}

func needLiteralFacts(key boundReceiverKey) {
	load := checkedLaterUse.loadLiterals
	if load == nil {
		load = checkedLaterUse.loadBound // source compiled at run time
	}
	needFacts(&checkedLaterUse.literals, &checkedLaterUse.partial.literals, key,
		func(library *libraryFacts) map[boundReceiverKey]ast.TypeExpression { return library.literals }, load,
		func(result typechecker.CheckResult) map[boundReceiverKey]ast.TypeExpression {
			return checkedTypeTable(result.Literals)
		})
}
