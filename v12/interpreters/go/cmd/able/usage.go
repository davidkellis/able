package main

import (
	"fmt"
	"os"

	"able/interpreter-go/internal/releaseassets"
)

func modeCommandLabel(mode executionMode) string {
	switch mode {
	case modeCheck:
		return "able check"
	default:
		return "able run"
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=MODE] run [--with-tests] [--skip-typecheck] [target]")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=MODE] run [--with-tests] [--skip-typecheck] <file.able>")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=MODE] <file.able>")
	fmt.Fprintln(os.Stderr, "  able check [--with-tests] [target]")
	fmt.Fprintln(os.Stderr, "  able check [--with-tests] <file.able>")
	fmt.Fprintln(os.Stderr, "  able build [--with-tests] [target]")
	fmt.Fprintln(os.Stderr, "  able build [--with-tests] <file.able>")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=MODE] test [paths]")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=MODE] repl")
	fmt.Fprintln(os.Stderr, "  run and test compile the program and run it on the JVM (GraalVM CE 25; ABLE_JAVA or JAVA_HOME selects it).")
	fmt.Fprintln(os.Stderr, "  MODE is jvm (default), or treewalker or bytecode for the unmaintained Go interpreters.")
	if releaseassets.Available() {
		fmt.Fprintln(os.Stderr, "  able repl starts the JVM REPL.")
	}
	fmt.Fprintln(os.Stderr, "  able deps install")
	fmt.Fprintln(os.Stderr, "  --skip-typecheck runs trusted, already-validated source without diagnostics; it is unavailable for check.")
	fmt.Fprintln(os.Stderr, "  able deps update [dependency ...]")
	fmt.Fprintln(os.Stderr, "  able override add <git-url> <local-path>")
	fmt.Fprintln(os.Stderr, "  able override remove <git-url>")
	fmt.Fprintln(os.Stderr, "  able override list")
	fmt.Fprintln(os.Stderr, "  able setup")
	fmt.Fprintln(os.Stderr, "  able cache prewarm")
}
