package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/internal/releaseassets"
	"able/interpreter-go/pkg/graal"
	"able/interpreter-go/pkg/profilehook"
)

const cliToolVersion = "able-cli 0.0.0-dev"

var errManifestNotFound = moduleenv.ErrManifestNotFound

type executionMode int

const (
	modeRun executionMode = iota
	modeCheck
)

func main() {
	// Allow 1 GiB goroutine stacks (Go's default stops short of that size), so
	// the interpreters reach their own call-depth limit, which reports a stack
	// overflow, before the Go runtime crashes.
	debug.SetMaxStack(1<<30 + 1<<20)
	stopProfile, err := profilehook.StartFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	exitCode := runAs(os.Args)
	if stopProfile != nil {
		if err := stopProfile(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			if exitCode == 0 {
				exitCode = 1
			}
		}
	}
	os.Exit(exitCode)
}

// runAs dispatches on the program name: installed or linked as `ablegraal`,
// this binary is the Graal compiler that built JVM programs call for dynamic
// compilation; otherwise it is the `able` command.
func runAs(argv []string) int {
	graal.StoreParsedLibraries()
	if len(argv) > 0 && strings.TrimSuffix(filepath.Base(argv[0]), ".exe") == "ablegraal" {
		graal.TradeMemoryForTime()
		return graal.Command(argv[1:])
	}
	if len(argv) >= 2 && argv[1] == "__jvm-compile" {
		graal.TradeMemoryForTime()
		return graal.Command(argv[2:])
	}
	if len(argv) == 2 && argv[1] == "__release-root" {
		root, err := moduleenv.ReleaseRoot()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println(root)
		return 0
	}
	if len(argv) == 2 && argv[1] == "__release-id" {
		identity := releaseassets.Identity()
		if identity == "" {
			fmt.Fprintln(os.Stderr, "not a release build")
			return 1
		}
		fmt.Println(identity)
		return 0
	}
	if len(argv) == 3 && argv[1] == "__release-runtime" {
		if err := graal.ExportReleaseRuntime(argv[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	return run(argv[1:])
}

func run(args []string) int {
	if len(args) == 0 {
		printUsage()
		return 1
	}

	execMode, remaining, err := parseExecMode(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(remaining) == 0 {
		printUsage()
		return 1
	}

	if remaining[0] == "repl" {
		// The JVM REPL ships only in release builds.
		if execMode == executionJVM || execMode == "" && releaseassets.Available() {
			return runJVMRepl(remaining[1:])
		}
		if execMode == "" {
			execMode = interpreterTreewalker
		}
	}
	if execMode == "" {
		execMode = executionJVM
	}
	switch remaining[0] {
	case "--help", "-h":
		printUsage()
		return 0
	case "--version", "-V", "version":
		fmt.Fprintln(os.Stdout, cliToolVersion)
		return 0
	case "run":
		return runEntry(remaining[1:], execMode)
	case "repl":
		return runRepl(remaining[1:], execMode)
	case "check":
		return runCheck(remaining[1:], execMode)
	case "build":
		return runBuild(remaining[1:])
	case "test":
		return runTest(remaining[1:], execMode)
	case "deps":
		return runDeps(remaining[1:])
	case "override":
		return runOverride(remaining[1:])
	case "setup":
		return runSetup(remaining[1:])
	case "cache":
		return runCache(remaining[1:])
	default:
		if unknownCommand(remaining[0]) {
			return 1
		}
		return runEntry(remaining, execMode)
	}
}
