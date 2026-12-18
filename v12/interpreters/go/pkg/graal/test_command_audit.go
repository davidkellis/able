package graal

import (
	"path/filepath"
	"strings"
)

// The test command loads every selected test package into one program, so a
// test file that resets the shared registry while it loads would silently
// drop the tests of the files loaded before it. As `able test` does, the
// runner audits the registry after each test package's initializer: every
// test registered so far must still be discoverable, else the run fails with
// a framework error (exit 2) naming the package.

// testAuditEntry is the runner function each audited initializer calls with
// the package's test files and name.
const testAuditEntry = "test_cli_audit"

type testAuditPlan struct {
	runner   string
	packages map[string]string // test package -> its test files, as reported
	target   *fnSig
}

var testAudit *testAuditPlan

// useTestAudit arranges the audit for one compilation of the test runner. A
// single test package has no earlier test files to drop, so it is not
// audited and user frameworks see no extra discovery.
func useTestAudit(runner string, packages map[string]string) func() {
	if len(packages) < 2 {
		return func() {}
	}
	testAudit = &testAuditPlan{runner: runner, packages: packages}
	return func() { testAudit = nil }
}

// testAuditFiles names a package's selected test files the way `able test`
// reports them.
func testAuditFiles(files []string, selected map[string]bool) string {
	var names []string
	for _, file := range files {
		if selected[filepath.Clean(file)] {
			names = append(names, filepath.Base(file))
		}
	}
	return strings.Join(names, ", ")
}

// noteTestAuditTarget finds the runner's audit function among the program's
// functions.
func noteTestAuditTarget(fns []*fnSig) {
	if testAudit == nil {
		return
	}
	testAudit.target = nil
	for _, fn := range fns {
		if fn.name == testAuditEntry && fn.home != nil && fn.home.full == testAudit.runner && !fn.generic {
			testAudit.target = fn
			return
		}
	}
}

// emitTestAudit calls the audit after an audited package's initializer.
func emitTestAudit(a *assembler, init *fnSig) {
	if testAudit == nil || testAudit.target == nil || init.home == nil {
		return
	}
	files, audited := testAudit.packages[init.home.full]
	if !audited {
		return
	}
	a.ldcString(files)
	a.ldcString(init.home.full)
	a.invoke(0xb8, programClass, testAudit.target.jvm, testAudit.target.desc, false)
}
