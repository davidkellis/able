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
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=treewalker|bytecode|semantic-bytecode] run [--with-tests] [--skip-typecheck] [target]")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=treewalker|bytecode|semantic-bytecode] run [--with-tests] [--skip-typecheck] <file.able>")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=treewalker|bytecode|semantic-bytecode] <file.able>")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=treewalker|bytecode|semantic-bytecode] check [--with-tests] [target]")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=treewalker|bytecode|semantic-bytecode] check [--with-tests] <file.able>")
	fmt.Fprintln(os.Stderr, "  able build [--with-tests] [target]")
	fmt.Fprintln(os.Stderr, "  able build [--with-tests] <file.able>")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=treewalker|bytecode|semantic-bytecode] test [paths]")
	fmt.Fprintln(os.Stderr, "  able [--exec-mode=treewalker|bytecode|semantic-bytecode] repl")
	if releaseassets.Available() {
		fmt.Fprintln(os.Stderr, "  able repl starts the JVM REPL. Use --exec-mode to select a Go interpreter.")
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
