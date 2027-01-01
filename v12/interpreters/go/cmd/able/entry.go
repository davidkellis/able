package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/interpreter"
	"able/interpreter-go/pkg/typechecker"
)

// runRepl starts the REPL of a development build: the program `repl.able` of
// the standard library, as releases have it compiled (repl_jvm.go).
func runRepl(args []string, execMode interpreterMode) int {
	if len(args) > 0 {
		fmt.Fprintf(os.Stderr, "able repl does not take arguments (received %s)\n", strings.Join(args, " "))
		return 1
	}
	manifest, err := loadManifestFrom(".")
	if err != nil {
		if !errors.Is(err, errManifestNotFound) {
			fmt.Fprintf(os.Stderr, "failed to load manifest: %v\n", err)
			return 1
		}
		manifest = nil
	}
	lock, err := readyLockfile(manifest, false)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 1
	}
	base := "."
	if manifest != nil && manifest.Path != "" {
		base = filepath.Dir(manifest.Path)
	}
	entryPath, err := resolveReplEntryPath(base, manifest, lock)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able repl: %v\n", err)
		return 1
	}
	return executeEntry(entryPath, manifest, lock, execMode, nil, entryRunOptions{})
}

type entryRunOptions struct {
	withTests     bool
	locked        bool // package.lock must not change
	skipTypecheck bool
	showExports   bool
}

// runEntry runs a source file, a manifest target, or the program of a package
// of the project (spec 15.1), passing it the remaining arguments.
func runEntry(args []string, execMode interpreterMode) int {
	runOptions, args, err := parseEntryRunOptions(args, modeRun)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	candidate := ""
	programArgs := []string{}
	if len(args) > 0 {
		candidate, programArgs = strings.TrimSpace(args[0]), append(programArgs, args[1:]...)
	}
	var unread error // of the manifest here; the entry may have its own
	manifest, err := loadManifestFrom(".")
	if err != nil {
		manifest = nil
		if !errors.Is(err, errManifestNotFound) {
			if !looksLikePathCandidate(candidate) {
				fmt.Fprintf(os.Stderr, "failed to load manifest: %v\n", err)
				return 1
			}
			unread = err
		}
	}
	entry, err := resolveRunEntry(manifest, candidate)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able run: %v\n", err)
		return 1
	}
	entryManifest, err := loadManifestFrom(filepath.Dir(entry))
	if err != nil {
		entryManifest = nil
		if !errors.Is(err, errManifestNotFound) {
			fmt.Fprintf(os.Stderr, "failed to read manifest for %s: %v\n", entry, err)
			return 1
		}
	}
	if unread != nil {
		fmt.Fprintf(os.Stderr, "warning: the manifest here is not used: %v\n", unread)
	}
	lock, err := readyLockfile(entryManifest, runOptions.locked)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 1
	}
	return executeEntry(entry, entryManifest, lock, execMode, programArgs, runOptions)
}

func resolveRunEntry(manifest *driver.Manifest, candidate string) (string, error) {
	if manifest == nil && candidate == "" {
		return "", errors.New("requires a manifest target or source file (package.yml not found)")
	}
	if manifest != nil {
		if target := manifestTarget(manifest, candidate); target != nil {
			return resolveTargetMain(manifest, target)
		}
	}
	directory := existingDirectory(candidate)
	if directory != "" {
		// A directory may belong to another project than the current one.
		if own, err := loadManifestFrom(directory); err == nil {
			manifest = own
		}
	}
	if candidate == "" || directory != "" || !looksLikePathCandidate(candidate) && !isRegularFile(candidate) {
		programs, err := findExecutables(manifest, candidate)
		if err != nil {
			return "", err
		}
		if len(programs) > 0 {
			program, err := singleExecutable(programs)
			return program.file, err
		}
		if directory != "" {
			return "", fmt.Errorf("no package in %s defines a public fn main", candidate)
		}
		if manifest != nil {
			return "", fmt.Errorf("%q is not a target or file, or a package of project %s with a public fn main", candidate, manifest.Name)
		}
	}
	return filepath.Abs(candidate)
}

// manifestTarget finds the target a name means; "" is the first one.
func manifestTarget(manifest *driver.Manifest, name string) *driver.TargetSpec {
	if name == "" {
		target, _ := manifest.DefaultTarget()
		return target
	}
	target, _ := manifest.FindTarget(name)
	return target
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func executeEntry(entry string, manifest *driver.Manifest, lock *driver.Lockfile, execMode interpreterMode, programArgs []string, runOptions entryRunOptions) int {
	entry = strings.TrimSpace(entry)
	if entry == "" {
		fmt.Fprintf(os.Stderr, "%s requires a source file\n", "able run")
		return 1
	}

	entryAbs, err := filepath.Abs(entry)
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve entry path: %v\n", err)
		return 1
	}

	if execMode == executionJVM {
		return runJVMEntry(entryAbs, programArgs, runOptions)
	}

	extras, err := buildExecutionSearchPaths(manifest, lock)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to prepare execution environment: %v\n", err)
		return 1
	}
	opts := searchPathOptions{skipStdlibDiscovery: moduleenv.SelectsLibrary(extras)}
	searchPaths, err := collectSearchPaths(filepath.Dir(entryAbs), opts, extras...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able: %v\n", err)
		return 1
	}
	searchPaths, err = finalizeSearchPaths(searchPaths, manifest != nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to resolve canonical stdlib root: %v\n", err)
		return 1
	}

	loader, err := driver.NewLoader(searchPaths)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize loader: %v\n", err)
		return 1
	}
	defer loader.Close()

	program, err := loader.LoadWithOptions(entryAbs, driver.LoadOptions{IncludeTests: runOptions.withTests})
	if err != nil {
		reportLoadError(err)
		return 1
	}

	interp, err := newInterpreter(execMode)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize interpreter: %v\n", err)
		return 1
	}
	defer newBytecodeStatsOutput(interp)()
	interp.SetArgs(programArgs)
	// os.exit from a spawned task ends the process at once (spec 15.3).
	interp.SetExitHook(func(code int) { os.Exit(code) })
	registerPrint(interp)

	evaluationOptions := interpreter.ProgramEvaluationOptions{SkipTypecheck: runOptions.skipTypecheck}
	_, entryEnv, check, err := interp.EvaluateProgram(program, evaluationOptions)
	if err != nil {
		if code, ok := interpreter.ExitCodeFromError(err); ok {
			return code
		}
		fmt.Fprintln(os.Stderr, interpreter.DescribeRuntimeDiagnostic(interp.BuildRuntimeDiagnostic(err)))
		return 1
	}
	if !runOptions.skipTypecheck && reportTypecheckDiagnostics(check) {
		return 1
	}

	mainValue, err := entryEnv.Get("main")
	if err != nil {
		fmt.Fprintln(os.Stderr, "entry module does not define a main function")
		return 1
	}
	if bytecodeStatsMainOnlyEnabled() {
		interp.ResetBytecodeStats()
	}
	result, err := interp.CallFunction(mainValue, nil)
	code, message := interp.MainOutcome(interpreter.MainResult(mainValue, result), err)
	if message != "" {
		fmt.Fprintln(os.Stderr, message)
	}
	return code
}

func printPackageSummaries(w io.Writer, summaries map[string]interpreter.PackageSummary) {
	if len(summaries) == 0 {
		return
	}
	keys := make([]string, 0, len(summaries))
	for name := range summaries {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	fmt.Fprintln(w, "---- package export summary ----")
	for _, name := range keys {
		summary := summaries[name]
		label := name
		if summary.Visibility == "private" {
			label = fmt.Sprintf("%s (private)", name)
		}
		structs := formatSummaryList(summary.Structs)
		interfaces := formatSummaryList(summary.Interfaces)
		functions := formatSummaryList(summary.Functions)
		fmt.Fprintf(
			w,
			"package %s exports: structs=%s; interfaces=%s; functions=%s; impls=%d; method sets=%d\n",
			label,
			structs,
			interfaces,
			functions,
			len(summary.Implementations),
			len(summary.MethodSets),
		)
	}
}

func formatSummaryList[T any](items map[string]T) string {
	if len(items) == 0 {
		return "-"
	}
	names := make([]string, 0, len(items))
	for name := range items {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

func reportTypecheckDiagnostics(result interpreter.ProgramCheckResult) bool {
	if len(result.Diagnostics) == 0 {
		return false
	}
	for _, diag := range result.Diagnostics {
		fmt.Fprintln(os.Stderr, interpreter.DescribeModuleDiagnostic(diag))
	}
	if !typechecker.HasErrors(result.Diagnostics) {
		return false // warnings only
	}
	return true
}

func parseEntryRunOptions(args []string, mode executionMode) (entryRunOptions, []string, error) {
	options := entryRunOptions{}
	remaining := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			remaining = append(remaining, args[i+1:]...)
			break
		}
		if arg == "--with-tests" {
			options.withTests = true
			continue
		}
		if arg == "--locked" && (len(remaining) == 0 || mode == modeCheck) { // later ones are the program's
			options.locked = true
			continue
		}
		if arg == "--exports" && mode == modeCheck {
			options.showExports = true
			continue
		}
		if arg == "--skip-typecheck" {
			if mode != modeRun {
				return entryRunOptions{}, nil, errors.New("able --skip-typecheck is available only for run; use able check to validate source")
			}
			options.skipTypecheck = true
			continue
		}
		remaining = append(remaining, arg)
	}
	return options, remaining, nil
}
