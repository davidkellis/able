package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/driver"
)

// writeRegistryTestCliStdlib is the minimal stdlib with a harness that
// discovers whatever test files registered while they loaded, and lets a
// file reset that registry.
func writeRegistryTestCliStdlib(t *testing.T, root string) string {
	t.Helper()
	stdlibSrc := writeMinimalTestCliStdlib(t, root)
	writeFile(t, filepath.Join(stdlibSrc, "test", "harness.able"), `
package harness

import able.kernel.{Array}
import able.test.protocol.{
  DiscoveryRequest,
  TestFailure,
  MetadataEntry,
  Reporter,
  RunOptions,
  TestDescriptor,
  TestPlan,
  case_passed
}

REGISTERED: Array String := Array.new()

fn register_test(name: String) -> void { REGISTERED.push(name) }

fn reset_tests() -> void { REGISTERED = Array.new() }

fn discover_all(_request: DiscoveryRequest) -> Array TestDescriptor | TestFailure {
  out: Array TestDescriptor := Array.new()
  idx := 0
  loop {
    if idx >= REGISTERED.len() { break }
    REGISTERED.get(idx) match {
      case nil => {},
      case name: String => {
        tags: Array String := Array.new()
        metadata: Array MetadataEntry := Array.new()
        out.push(TestDescriptor {
          framework_id: "demo.framework",
          module_path: "pkg",
          test_id: name,
          display_name: name,
          location: nil,
          tags,
          metadata
        })
      }
    }
    idx = idx + 1
  }
  out
}

fn run_plan(plan: TestPlan, _options: RunOptions, reporter: Reporter) -> ?TestFailure {
  idx := 0
  loop {
    if idx >= plan.descriptors.len() { break }
    plan.descriptors.get(idx) match {
      case nil => {},
      case descriptor: TestDescriptor => reporter.emit(case_passed { descriptor, duration_ms: 0 })
    }
    idx = idx + 1
  }
  nil
}
`)
	return stdlibSrc
}

func writeRegistryTestFiles(t *testing.T, root string, resetInSecond bool) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "tests", "nested"), 0o755); err != nil {
		t.Fatalf("mkdir tests: %v", err)
	}
	writeFile(t, filepath.Join(root, "tests", "alpha.test.able"), `
package alpha_specs

import able.test.harness.{register_test}

register_test("alpha works")
`)
	second := `
package beta_specs

import able.test.harness.{register_test, reset_tests}

`
	if resetInSecond {
		second += "reset_tests()\n"
	}
	second += `register_test("beta works")`
	writeFile(t, filepath.Join(root, "tests", "nested", "beta.test.able"), second)
}

// A directory run loads every test file into one interpreter; each file's
// tests must survive the files loaded after it.
func TestTestCommandDirectoryRunDiscoversEveryFile(t *testing.T) {
	dir := enterTempWorkingDir(t)
	writeRegistryTestFiles(t, dir, false)
	configureMinimalTestCliEnv(t, writeRegistryTestCliStdlib(t, dir), true)

	stdout := runCLIExpectSuccess(t, "--exec-mode=treewalker", "test", "--list", "tests")
	assertOutputContainsAll(t, stdout, "alpha works", "beta works")
}

// A test file that resets the registry while it loads drops the tests of the
// files loaded before it; the run must fail instead of passing on the rest.
func TestTestCommandFailsWhenATestFileDropsEarlierTests(t *testing.T) {
	dir := enterTempWorkingDir(t)
	writeRegistryTestFiles(t, dir, true)
	configureMinimalTestCliEnv(t, writeRegistryTestCliStdlib(t, dir), true)

	for _, args := range [][]string{
		{"--exec-mode=treewalker", "test", "--list", "tests"},
		{"--exec-mode=treewalker", "test", "tests"},
	} {
		stdout, stderr := runCLIExpectFailureCode(t, 2, args...)
		assertTextContainsAll(t, stderr, "beta.test.able", "dropped 1 tests", "alpha works")
		if strings.Contains(stdout, "beta works") {
			t.Fatalf("%q should stop before discovery, got stdout %q", strings.Join(args, " "), stdout)
		}
	}
}

// Test packages load after the library, except one that a library package
// imports, which must load before its importer.
func TestPartitionTestModulesKeepsImportedTestPackagesWithTheLibrary(t *testing.T) {
	kernel := &driver.Module{Package: "able.kernel", Files: []string{"kernel.able"}}
	shared := &driver.Module{Package: "app.shared", Files: []string{"shared.able", "shared.test.able"}, Imports: []string{"able.kernel"}}
	app := &driver.Module{Package: "app", Files: []string{"app.able"}, Imports: []string{"app.shared"}}
	alpha := &driver.Module{Package: "app.alpha_specs", Files: []string{"alpha.test.able"}, Imports: []string{"app"}}
	beta := &driver.Module{Package: "app.beta_specs", Files: []string{"beta.test.able"}, Imports: []string{"app.alpha_specs"}}
	library, tests := partitionTestModules([]*driver.Module{kernel, shared, app, alpha, beta})
	names := func(mods []*driver.Module) string {
		var out []string
		for _, mod := range mods {
			out = append(out, mod.Package)
		}
		return strings.Join(out, ",")
	}
	if got := names(library); got != "able.kernel,app.shared,app" {
		t.Fatalf("library modules: %s", got)
	}
	if got := names(tests); got != "app.alpha_specs,app.beta_specs" {
		t.Fatalf("test modules: %s", got)
	}
}
