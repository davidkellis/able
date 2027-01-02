package graal

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/driver"
)

// Command is the ablegraal process: a server with ServeFlag, else one Run.
func Command(args []string) int {
	if len(args) == 1 && args[0] == ServeFlag {
		return Serve(os.Stdin, os.Stdout)
	}
	return Run(args)
}

// Run is the ablegraal command line: compile one Able program to a jar
// (`-o program.jar program.able`), or `test` to run Able tests on the JVM.
// The generated runtime also invokes it for dynamic compilation.
func Run(args []string) int {
	if len(args) > 0 && args[0] == "test" {
		return RunTests("ablegraal test", "", nil, args[1:])
	}
	fs := flag.NewFlagSet("ablegraal", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	out := fs.String("o", "", "output jar (default: input name with .jar)")
	checkMode := fs.String("typecheck", "off", "source checking: off, warn, or strict (runtime source remains dynamic)")
	withTests := fs.Bool("with-tests", false, "include test modules in the package build/check profile")
	quiet := fs.Bool("quiet", false, "do not report the written jar")
	native := fs.Bool("native", false, "write the jar for native-image; refuse a program that loads code at run time")
	contextEntry := fs.String("context-entry", "", "entry whose module resolution context is inherited")
	fs.BoolVar(&carrySources, "carry-sources", false, "put the sources that code loaded at run time can import into the jar")
	programSources := fs.String("program-sources", "", "directory with the sources that the running program carries")
	dynamicRoute := fs.String("dynamic-route", "", "parse the destination of a runtime package definition")
	dynamicPackage := fs.String("dynamic-package", "", "compile a source-backed dynamic package at runtime")
	dynamicSource := fs.Bool("dynamic-source", false, "compile runtime-defined Able source (host externs forbidden)")
	evaluated := fs.String("evaluated-program", "", "jar of the loaded package that -dynamic-eval is for")
	dynamicEval := fs.Bool("dynamic-eval", false, "return the last runtime-defined module value")
	fs.StringVar(&dynamicUnitPackage, "dynamic-name", "", "package that runtime-defined source belongs to")
	dynamicState := fs.String("dynamic-state", "", "prior parsed dynamic declaration snapshot")
	dynamicTypeImports := fs.String("dynamic-type-imports", "", "owner snapshots for runtime imported type declarations")
	dynamicDiagnostic := fs.String("dynamic-diagnostic", "", "structured dynamic parse failure output")
	dynamicGeneric := fs.String("dynamic-generic", "", "producer-owned dynamic generic specialization request")
	dynamicGenericArguments := fs.String("dynamic-generic-arguments", "", "reified dynamic generic argument types")
	scopedSource := fs.String("scoped-program", "", "retained program for an owner-scoped specialization")
	var demandPaths, libraryPaths []string
	fs.Func("linked-library", "jar of a loaded program whose library functions are linked, not compiled again (repeatable)", func(path string) error {
		libraryPaths = append(libraryPaths, path)
		return nil
	})
	fs.Func("interface-demands", "consumer native generic interface method requests (repeatable)", func(path string) error {
		demandPaths = append(demandPaths, path)
		return nil
	})
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: ablegraal -o program.jar program.able")
		return 2
	}
	if *checkMode != "off" && *checkMode != "warn" && *checkMode != "strict" {
		fmt.Fprintln(os.Stderr, "typecheck must be off, warn, or strict")
		return 2
	}
	if *checkMode != "off" && (*dynamicSource || *dynamicEval || *dynamicRoute != "" || *dynamicPackage != "" || *dynamicState != "" || *dynamicTypeImports != "" || *dynamicGeneric != "" || *scopedSource != "") {
		fmt.Fprintln(os.Stderr, "source checking is unavailable for runtime-defined source or specialization")
		return 2
	}
	if *dynamicTypeImports != "" && !*dynamicSource && !*dynamicEval {
		fmt.Fprintln(os.Stderr, "dynamic type imports require runtime-defined source")
		return 2
	}
	previousStored := storedJars
	storedJars = *dynamicSource || *dynamicEval || *dynamicPackage != "" || *scopedSource != ""
	defer func() { storedJars = previousStored }()
	previousProfile := compilerIncludeTests
	compilerIncludeTests = *withTests
	defer func() { compilerIncludeTests = previousProfile }()
	previousNative := nativeImage
	nativeImage = *native
	defer func() { nativeImage = previousNative }()
	previousGeneric := incomingDynamicGeneric
	defer func() { incomingDynamicGeneric = previousGeneric }()
	var genericErr error
	incomingDynamicGeneric, genericErr = readDynamicGenericRequest(*dynamicGeneric)
	if genericErr != nil {
		fmt.Fprintln(os.Stderr, genericErr)
		return 1
	}
	if err := applyDynamicGenericArguments(incomingDynamicGeneric, *dynamicGenericArguments); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	previousDemands := incomingInterfaceDemands
	defer func() { incomingInterfaceDemands = previousDemands }()
	incomingInterfaceDemands = nil
	for _, path := range demandPaths {
		demands, demandErr := readInterfaceDemands(path)
		if demandErr != nil {
			fmt.Fprintln(os.Stderr, demandErr)
			return 1
		}
		incomingInterfaceDemands = append(incomingInterfaceDemands, demands...)
	}
	previousLibraries := linkedLibraries
	defer func() { linkedLibraries = previousLibraries }()
	linkedLibraries, genericErr = readLinkedLibraries(libraryPaths)
	evaluatedProgram = nil
	if *evaluated != "" && genericErr == nil {
		evaluatedProgram, genericErr = readLinkedLibrary(*evaluated)
	}
	if genericErr != nil {
		fmt.Fprintln(os.Stderr, genericErr)
		return 1
	}
	previousCarried := carried
	defer func() { carried = previousCarried }()
	carried, genericErr = readCarriedProgram(*programSources)
	if genericErr != nil {
		fmt.Fprintln(os.Stderr, genericErr)
		return 1
	}
	path := fs.Arg(0)
	previousTypeImports := incomingDynamicTypeImports
	defer func() { incomingDynamicTypeImports = previousTypeImports }()
	incomingDynamicTypeImports, genericErr = readDynamicTypeImports(*dynamicTypeImports)
	if genericErr != nil {
		fmt.Fprintln(os.Stderr, genericErr)
		return 1
	}
	anchor := path
	if *contextEntry != "" {
		anchor = *contextEntry
	}
	checked, checkErr := checkCompilerProgram(path, anchor, *checkMode, os.Stderr)
	if checkErr != nil {
		fmt.Fprintln(os.Stderr, checkErr)
		return 1
	}
	if *checkMode != "off" {
		defer useCheckedLaterUse(checked)()
	}
	var jar []byte
	var err error
	previousScoped := incomingScopedProgram
	defer func() { incomingScopedProgram = previousScoped }()
	incomingScopedProgram = nil
	if *scopedSource != "" {
		incomingScopedProgram, err = os.ReadFile(*scopedSource)
		if err == nil {
			jar, err = withEvaluationFailures(func() ([]byte, error) {
				return withDeadCodeFallback(func() ([]byte, error) { return compileScopedProgram(incomingScopedProgram) })
			})
		}
		if err == nil && *contextEntry != "" {
			jar, err = withSourceContext(jar, anchor) // The helper can load packages too.
		}
	} else if *dynamicRoute != "" {
		var name string
		name, err = dynamicPackageRoute(path, *dynamicRoute)
		jar = []byte("ABLE-JVM-DYNAMIC-NAMESPACE-1\n" + name + "\n")
	} else if *dynamicPackage != "" {
		jar, err = compileSourcePackage(*dynamicPackage, anchor)
	} else if *dynamicSource || *dynamicEval {
		jar, err = compileDynamicDefinition(path, anchor, *dynamicState, *dynamicEval)
	} else {
		jar, err = compileFileWithContext(path, anchor, *dynamicSource)
	}
	if err != nil {
		if text := carried.hideStorage(err.Error()); text != err.Error() {
			err = hiddenStorageError{err, text}
		}
		if *dynamicSource || *dynamicEval || *dynamicRoute != "" {
			if diagnosticErr := writeDynamicParseDiagnostic(*dynamicDiagnostic, err, cmp.Or(dynamicUnitPackage, *dynamicRoute)); diagnosticErr != nil {
				fmt.Fprintln(os.Stderr, diagnosticErr)
			}
		}
		var refused *notNativeError
		if errors.As(err, &refused) {
			fmt.Fprintf(os.Stderr, "able build: %v\n", err)
		} else if incomingScopedProgram != nil || *dynamicSource || *dynamicEval || *dynamicRoute != "" || *dynamicPackage != "" {
			fmt.Fprintln(os.Stderr, err)
		} else {
			fmt.Fprintln(os.Stderr, describeCompileFailure(err))
		}
		var missing *driver.PackageNotFoundError
		if *dynamicPackage != "" && errors.As(err, &missing) && missing.Package == *dynamicPackage {
			return 3
		}
		return 1
	}
	dest := *out
	if dest == "" {
		dest = strings.TrimSuffix(path, filepath.Ext(path)) + ".jar"
	}
	if err := os.WriteFile(dest, jar, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if !*quiet {
		fmt.Fprintf(os.Stderr, "wrote %s\n", dest)
	}
	return 0
}
