package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/parser"
	"errors"
	"fmt"
	"os"
)

func compileFile(path string) ([]byte, error) {
	return compileFileWithContext(path, path)
}

func compileFileWithContext(path, contextEntry string, dynamicSource ...bool) ([]byte, error) {
	if runtimeSourceFlag(dynamicSource) {
		return compileDynamicDefinition(path, contextEntry, "")
	}
	return compileFileUnit(path, contextEntry, dynamicSource...)
}

func compileFileUnit(path, contextEntry string, dynamicSource ...bool) ([]byte, error) {
	if compilerTestModule(path) && !compilerIncludeTests {
		return nil, fmt.Errorf("%s: test module requires -with-tests", path)
	}
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	modParser, err := parser.NewModuleParser()
	if err != nil {
		return nil, err
	}
	defer modParser.Close()
	module, err := modParser.ParseModule(source)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(dynamicSource) != 0 && dynamicSource[0] {
		if err := rejectDynamicModuleExterns(path, module); err != nil {
			return nil, err
		}
		defer compilingDynamicCode()()
	}
	searchPaths, err := runtimeSearchPaths(contextEntry)
	if err != nil {
		return nil, err
	}
	if compilingDynamicGlobals != nil && contextEntry != path {
		// A program started from an archive may have no source to name it.
		compilingDynamicGlobals.program, _ = programPackage(modParser, contextEntry)
	}
	compile := func() ([]byte, error) {
		return withDeadCodeFallback(func() ([]byte, error) {
			return compileFileBody(path, source, module, searchPaths, dynamicSource...)
		})
	}
	var body []byte
	if runtimeSourceFlag(dynamicSource) {
		body, err = withEvaluationFailures(compile)
	} else {
		body, err = compile()
	}
	if err != nil {
		return nil, err
	}
	if closedJar {
		return body, nil // it has no reader of the metadata below
	}
	body, err = withDynamicImports(body, module)
	if err != nil {
		return nil, err
	}
	if carrySources && !runtimeSourceFlag(dynamicSource) {
		if body, err = withCarriedSources(body, contextEntry); err != nil {
			return nil, err
		}
	}
	return withSourceContext(body, contextEntry)
}

func compileFileBody(path string, source []byte, module *ast.Module, searchPaths []driver.SearchPath, dynamicSource ...bool) ([]byte, error) {
	defer checkLaterUseOnDemand(path, searchPaths, runtimeSourceFlag(dynamicSource))()
	var body []byte
	var err error
	if module.Package == nil && len(module.Imports) == 0 && !bodyHasDerives(module.Body) && !referencesKernelScope(module) && (!compilerIncludeTests || runtimeSourceFlag(dynamicSource)) {
		again := rememberCompilation()
		compilingWithoutKernel = true
		body, err = compileSource(path, source, dynamicSource...)
		compilingWithoutKernel = false
		// The single-file path compiles without the kernel; a program that
		// needs it (for example `==` through the kernel's Array or Eq
		// implementations) compiles through the loader instead. Its error
		// is reported only when that also fails.
		required := kernelRequired // read before the loader resets it
		withKernel := func() ([]byte, error) {
			failures, arrays := evaluationFailures, openEmptyArrays
			again()
			evaluationFailures, openEmptyArrays = failures, arrays
			return compileLoaded(path, module, searchPaths, dynamicSource...)
		}
		if err != nil {
			if loaded, loadedErr := withKernel(); loadedErr == nil {
				body, err = loaded, nil
			} else if runtimeSourceFlag(dynamicSource) {
				err = kernelEvaluationFailure(err, loadedErr)
			} else if refused := (*notNativeError)(nil); errors.As(loadedErr, &refused) {
				err = loadedErr // the program compiles, but for a jar only
			} else if required {
				err = loadedErr
			}
		} else if required {
			body, err = withKernel()
		}
	} else {
		body, err = compileLoaded(path, module, searchPaths, dynamicSource...)
	}
	return body, err
}

func compileLoaded(path string, module *ast.Module, searchPaths []driver.SearchPath, dynamicSource ...bool) ([]byte, error) {
	resetCompileState()
	loader, err := driver.NewLoader(searchPaths)
	if err != nil {
		return nil, err
	}
	defer loader.Close()
	load := func(kept []*driver.Module) (*driver.Program, error) {
		options := compilerLoadOptions()
		options.Kept = kept
		return loadProgram(loader, path, options)
	}
	var program *driver.Program
	if runtimeSourceFlag(dynamicSource) {
		program, err = loadUnit(load, module)
	} else {
		program, err = load(nil)
	}
	if err != nil {
		return nil, err
	}
	if len(dynamicSource) != 0 && dynamicSource[0] && program.Entry != nil {
		if err := rejectDynamicPackageExterns(program, program.Entry.Package); err != nil {
			return nil, err
		}
	}
	useLibraryFacts(program)
	if err := checkSourceDerives(path, searchPaths, program); err != nil {
		return nil, err
	}
	return compileLoadedProgram(path, program, dynamicSource...)
}
