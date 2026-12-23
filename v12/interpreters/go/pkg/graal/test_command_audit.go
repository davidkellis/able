package graal

import (
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// The test command loads every selected test package into one program, so a
// test file that resets the shared registry while it loads would silently
// drop the tests of the files loaded before it. As `able test` does, the
// runner audits the registry after each test package's initializer: every
// test registered so far must still be discoverable, else the run fails with
// a framework error (exit 2) naming the package.

// testAuditEntry is the runner function each audited initializer calls with
// the package's test files and name; testFileEntry is the one an initializer
// calls before each test file's top-level statements.
const (
	testAuditEntry = "test_cli_audit"
	testFileEntry  = "test_cli_enter_file"
)

type testAuditPlan struct {
	runner   string
	packages map[string]string // test package -> its test files, as reported
	files    map[string]string // clean path of each test file -> how it is reported
	target   *fnSig
	enter    *fnSig
}

var testAudit *testAuditPlan

// useTestAudit arranges the audit and the reports of the file being loaded for
// one compilation of the test runner. A single test package has no earlier
// test files to drop, so it is not audited and user frameworks see no extra
// discovery.
func useTestAudit(runner string, packages, files map[string]string) func() {
	if len(packages) < 2 {
		packages = nil
	}
	testAudit = &testAuditPlan{runner: runner, packages: packages, files: files}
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

// noteTestAuditTarget finds the runner's functions among the program's.
func noteTestAuditTarget(fns []*fnSig) {
	if testAudit == nil {
		return
	}
	testAudit.target, testAudit.enter = nil, nil
	for _, fn := range fns {
		if fn.home == nil || fn.home.full != testAudit.runner || fn.generic {
			continue
		}
		switch fn.name {
		case testAuditEntry:
			testAudit.target = fn
		case testFileEntry:
			testAudit.enter = fn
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

// emitTestFileEntry reports the test file whose top-level code starts at
// statement index of a package initializer's body.
func (g *gen) emitTestFileEntry(stmts []ast.Statement, index int) {
	if testAudit == nil || testAudit.enter == nil || g.fn.home == nil || g.fn.home.types.globals == nil || g.fn.fn != g.fn.home.types.globals.init {
		return
	}
	file := testAudit.files[filepath.Clean(sourceOrigins[stmts[index]])]
	previous := ""
	if index > 0 {
		previous = testAudit.files[filepath.Clean(sourceOrigins[stmts[index-1]])]
	}
	if file == previous {
		return
	}
	g.a.ldcString(file)
	g.a.invoke(0xb8, programClass, testAudit.enter.jvm, testAudit.enter.desc, false)
}
