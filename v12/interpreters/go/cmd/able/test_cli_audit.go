package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/interpreter"
	"able/interpreter-go/pkg/runtime"
)

// partitionTestModules splits the merged modules into the packages whose
// test files register tests and everything else, keeping the load order on
// each side. A package with test files that some library package imports
// stays on the library side, so evaluating the library side first still
// respects every dependency, and each test package then loads with the
// harness ready to audit it.
func partitionTestModules(modules []*driver.Module) (library []*driver.Module, tests []*driver.Module) {
	isTest := make([]bool, len(modules))
	needed := make(map[string]struct{})
	for idx := len(modules) - 1; idx >= 0; idx-- { // importers follow what they import
		mod := modules[idx]
		if mod == nil {
			continue
		}
		if _, imported := needed[mod.Package]; !imported && moduleHasTestFile(mod) {
			isTest[idx] = true
			continue
		}
		for _, dep := range mod.Imports {
			needed[dep] = struct{}{}
		}
		for _, dep := range mod.DynImports {
			needed[dep] = struct{}{}
		}
	}
	for idx, mod := range modules {
		if mod == nil {
			continue
		}
		if isTest[idx] {
			tests = append(tests, mod)
		} else {
			library = append(library, mod)
		}
	}
	return library, tests
}

func moduleHasTestFile(mod *driver.Module) bool {
	for _, file := range mod.Files {
		if isTestFile(file) {
			return true
		}
	}
	return false
}

func moduleTestFiles(mod *driver.Module) string {
	var names []string
	for _, file := range mod.Files {
		if isTestFile(file) {
			names = append(names, filepath.Base(file))
		}
	}
	if len(names) == 0 {
		return mod.Package
	}
	return strings.Join(names, ", ")
}

// evaluateAuditedTestModules evaluates the test packages one at a time and
// takes the registered tests after each. Every package runs in one
// interpreter, so a test file that resets the shared registry while it loads
// would silently drop the tests of the files loaded before it. Every test
// registered so far must still be discoverable after each package loads; a
// lost test is a framework error (exit 2).
func evaluateAuditedTestModules(interp *interpreter.Interpreter, cli *testCliModule, modules []*driver.Module) (bool, int) {
	if len(modules) == 0 {
		return true, 0
	}
	request, err := buildDiscoveryRequest(interp, cli, TestCliConfig{ListOnly: true})
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return false, 2
	}
	registered, ok := registeredTestCounts(interp, cli, request)
	if !ok {
		return false, 2
	}
	for _, mod := range modules {
		if ok, code := evaluateTestModules(interp, []*driver.Module{mod}); !ok {
			return false, code
		}
		now, ok := registeredTestCounts(interp, cli, request)
		if !ok {
			return false, 2
		}
		lost, example := 0, ""
		for key, count := range registered {
			if missing := count - now[key]; missing > 0 {
				lost += missing
				if example == "" || key < example {
					example = key
				}
			}
		}
		if lost > 0 {
			fmt.Fprintf(os.Stderr,
				"able test: loading %s (package %s) dropped %d tests registered by earlier test files (e.g. %s); a test file must not reset the test registry while it loads\n",
				moduleTestFiles(mod), mod.Package, lost, example)
			return false, 2
		}
		registered = now
	}
	return true, 0
}

// registeredTestCounts discovers every registered test (no filters) and
// counts them by framework and test id.
func registeredTestCounts(interp *interpreter.Interpreter, cli *testCliModule, request runtime.Value) (map[string]int, bool) {
	descriptors, ok := callHarnessDiscover(interp, cli, request)
	if !ok {
		return nil, false
	}
	decoded, err := decodeDescriptorArray(interp, descriptors)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return nil, false
	}
	counts := make(map[string]int, len(decoded))
	for _, descriptor := range decoded {
		counts[descriptor.FrameworkID+" "+descriptor.TestID]++
	}
	return counts, true
}
