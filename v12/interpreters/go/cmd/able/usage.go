package main

import (
	"fmt"
	"os"

	"able/interpreter-go/internal/releaseassets"
)

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=MODE] run [--with-tests] [--locked] [--skip-typecheck] [PROGRAM] [argument ...]")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=MODE] <file.able> [argument ...]")
	fmt.Fprintln(os.Stderr, "  able check [--with-tests] [--locked] [--exports] [PROGRAM | directory]")
	fmt.Fprintln(os.Stderr, "  able build [options] [PROGRAM]    (able build --help lists the options)")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=MODE] test [options] [path ...]    (able test --help lists the options)")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=MODE] repl")
	fmt.Fprintln(os.Stderr, "  PROGRAM is a source file, a target of package.yml, or a package of the project such as app.tools.")
	fmt.Fprintln(os.Stderr, "  Without it, run and build use the first target or, in a project without targets, the packages")
	fmt.Fprintln(os.Stderr, "  that define a public fn main, and check covers the first target or the whole project.")
	fmt.Fprintln(os.Stderr, "  run, check, build and test resolve the dependencies again when package.lock does not fit package.yml;")
	fmt.Fprintln(os.Stderr, "  with --locked they fail instead.")
	fmt.Fprintln(os.Stderr, "  check --exports also lists what each package exports.")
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
