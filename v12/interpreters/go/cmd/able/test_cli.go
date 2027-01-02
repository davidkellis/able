package main

import (
	testclipkg "able/interpreter-go/pkg/testcli"
	"fmt"
	"os"
	"slices"
	"strings"
)

func runTest(args []string, execMode interpreterMode) int {
	if slices.Contains(args, "--help") || slices.Contains(args, "-h") {
		fmt.Print(testclipkg.Usage)
		return 0
	}
	args, locked := takeLocked(args)
	config, err := parseTestArguments(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}

	targets, err := resolveTestTargets(config.Targets)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}

	runs, err := testRuns(targets)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}
	if len(runs) != 0 {
		options := config.Options
		if locked {
			options = append([]string{"--locked"}, options...)
		}
		return runTestsByProject(runs, options, execMode)
	}

	testFiles, projects, err := testclipkg.CollectFiles(targets)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}

	if len(testFiles) == 0 {
		message, status := config.NoTests(false, projects...)
		fmt.Fprintln(os.Stderr, message)
		return status
	}

	if err := readyProjects(testFiles, locked); err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}

	if config.Compiled && !config.ListOnly && !config.DryRun {
		fmt.Fprintln(os.Stderr, "able test --compiled: the Go compiler is archived (v12/archive/go-compiler); plain `able test` runs on the JVM")
		return 2
	}

	if execMode == executionJVM {
		return runJVMTests(args)
	}

	loadResult, err := loadTestPrograms(testFiles)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}

	mode := resolveTestTypecheckMode()
	checked, ok, code := typecheckTestModules(loadResult.modules, mode)
	if !ok {
		return code
	}

	interp, err := newInterpreter(execMode)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}
	registerPrint(interp)
	if checked != nil {
		defer interp.UseCheckedProgram(checked.program, checked.result)()
	}

	setTestNodeOrigins(interp, loadResult.modules)
	libraryModules, testModules := partitionTestModules(loadResult.modules)
	if ok, code := evaluateTestModules(interp, libraryModules); !ok {
		return code
	}

	cliModule, err := loadTestCliModule(interp)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}
	if ok, code := evaluateAuditedTestModules(interp, cliModule, testModules); !ok {
		return code
	}

	discoveryRequest, err := buildDiscoveryRequest(interp, cliModule, config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}

	descriptors, ok := callHarnessDiscover(interp, cliModule, discoveryRequest)
	if !ok {
		return 2
	}

	if config.ListOnly || config.DryRun {
		emitTestPlanList(interp, descriptors, config)
		return 0
	}

	if arrayLength(interp, descriptors) == 0 {
		message, status := config.NoTests(true)
		fmt.Fprintln(os.Stderr, message)
		return status
	}

	state := &TestEventState{}
	reporter, err := createTestReporter(interp, cliModule, config.ReporterFormat, state)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}

	runOptions, err := buildRunOptions(interp, cliModule, config.Run)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}
	testPlan, err := buildTestPlan(cliModule, descriptors)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}

	if callHarnessRun(interp, cliModule, testPlan, runOptions, reporter.reporter) != nil {
		return 2
	}

	if reporter.finish != nil {
		reporter.finish()
	}

	if state.FrameworkErrors > 0 {
		return 2
	}
	if state.Failed > 0 {
		return 1
	}
	return 0
}

func parseTestArguments(args []string) (TestCliConfig, error) { return testclipkg.ParseArguments(args) }
func resolveTestTargets(targets []string) ([]string, error) {
	return testclipkg.ResolveTargets(targets)
}
func isTestFile(path string) bool { return testclipkg.IsTestFile(path) }
func nextArg(args []string, index *int) string {
	*index = *index + 1
	if *index >= len(args) {
		return ""
	}
	return args[*index]
}

func peekArg(args []string, index int) string {
	if index < 0 || index >= len(args) {
		return ""
	}
	return args[index]
}

func expectFlagValue(flag string, value string) (string, error) {
	if value == "" || strings.HasPrefix(value, "-") {
		return "", fmt.Errorf("%s expects a value", flag)
	}
	return value, nil
}
