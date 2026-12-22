package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestTestCommandReportsEmptyWorkspaceInListMode(t *testing.T) {
	enterTempWorkingDir(t)

	stdout := runCLIExpectSuccess(t, "test", "--list")
	assertOutputContainsAll(t, stdout, "able test: no test modules found")
}

func TestTestCommandParsesFiltersAndTargets(t *testing.T) {
	dir := enterTempWorkingDir(t)
	writeMinimalTestCliWorkspace(t, dir)

	stdlibSrc := writeMinimalTestCliStdlib(t, dir)
	configureMinimalTestCliEnv(t, stdlibSrc, true)

	stdout := runCLIExpectSuccess(t,
		"--exec-mode=treewalker",
		"test",
		"--path", "pkg",
		"--exclude-path", "tmp",
		"--name", "example works",
		"--exclude-name", "skip",
		"--tag", "fast",
		"--exclude-tag", "flaky",
		"--format", "progress",
		"--fail-fast",
		"--repeat", "3",
		"--parallel", "2",
		"--shuffle", "123",
		"--dry-run",
		".",
	)
	assertOutputContainsAll(t, stdout, "demo.framework", "example", "tags=", "metadata=")
}

func TestTestCommandCompiledReportsArchivedCompiler(t *testing.T) {
	dir := enterTempWorkingDir(t)
	writeFile(t, filepath.Join(dir, "example.test.able"), "package sample_tests\n")
	_, stderr := runCLIExpectFailureCode(t, 2, "test", "--compiled", dir)
	assertTextContainsAll(t, stderr, "archived")
}

// The checker types an unsuffixed literal from its context (spec 6.1.1);
// `able test` evaluates with those types as `able run` does.
func TestTestCommandUsesCheckedLiteralTypes(t *testing.T) {
	dir := enterTempWorkingDir(t)
	writeMinimalTestCliWorkspace(t, dir)
	writeFile(t, filepath.Join(dir, "tests", "wide.test.able"), `
package tests

WIDE: i64 := 60_000_000_000
`)

	stdlibSrc := writeMinimalTestCliStdlib(t, dir)
	configureMinimalTestCliEnv(t, stdlibSrc, true)
	t.Setenv("ABLE_TYPECHECK_FIXTURES", "warn")

	stdout, stderr := runCLIExpectSuccessAllowingStderr(t, "--exec-mode=treewalker", "test", "--dry-run", ".")
	assertOutputContainsAll(t, stdout, "demo.framework")
	if strings.Contains(stderr, "overflow") {
		t.Fatalf("expected the i64 literal to evaluate, got stderr %q", stderr)
	}
}
