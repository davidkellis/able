package graal

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"able/interpreter-go/pkg/testcli"
)

// RunTests compiles the selected test modules and runs them on the JVM. name
// prefixes its error messages. An empty java selects ABLEGRAAL_JAVA or the
// java beside the compiler's javac; a nil env is the current environment.
func RunTests(name, java string, env, args []string) int {
	testCommandError := func(err error) int {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
		return 2
	}
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			fmt.Print(testcli.Usage)
			return 0
		}
	}
	config, err := testcli.ParseArguments(args)
	if err != nil {
		return testCommandError(err)
	}
	targets, err := testcli.ResolveTargets(config.Targets)
	if err != nil {
		return testCommandError(err)
	}
	files, err := testcli.CollectFiles(targets)
	if err != nil {
		return testCommandError(err)
	}
	if len(files) == 0 {
		fmt.Fprintln(os.Stdout, "able test: no test modules found")
		return 0
	}
	files, config.Filters, err = testcli.SelectFiles(files, config.Filters)
	if err != nil {
		return testCommandError(err)
	}
	if len(files) == 0 {
		return reportEmptySelection(config)
	}
	dir, err := os.MkdirTemp("", "able-graal-tests-")
	if err != nil {
		return testCommandError(err)
	}
	defer os.RemoveAll(dir)
	previous := compilerIncludeTests
	compilerIncludeTests = true
	defer func() { compilerIncludeTests = previous }()
	jar, paths, err := compileTestCommand(config, files, dir)
	if err != nil {
		var tooLarge *programTooLargeError
		if len(files) > 1 && errors.As(err, &tooLarge) {
			err = fmt.Errorf("%w; the %d selected test files compile into one program, so run fewer at a time", err, len(files))
		}
		return testCommandError(err)
	}
	artifact := filepath.Join(dir, "tests.jar")
	if err = os.WriteFile(artifact, jar, 0600); err != nil {
		return testCommandError(err)
	}
	if java == "" {
		java = os.Getenv("ABLEGRAAL_JAVA")
	}
	if java == "" {
		java = filepath.Join(filepath.Dir(findJavac()), "java")
	}
	status := filepath.Join(dir, "completion")
	command := exec.Command(java, "-jar", artifact)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	compilerSet := env != nil || os.Getenv("ABLEGRAAL") != ""
	if env == nil {
		env = os.Environ()
	}
	command.Env = append(env, "ABLEGRAAL_TEST_STATUS="+status, "ABLE_PATH="+strings.Join(paths, string(os.PathListSeparator)))
	if !compilerSet {
		if compiler, e := os.Executable(); e == nil {
			command.Env = append(command.Env, "ABLEGRAAL="+compiler)
		}
	}
	err = command.Run()
	exit := 0
	if err != nil {
		var failure *exec.ExitError
		if !errors.As(err, &failure) {
			return testCommandError(err)
		}
		exit = failure.ExitCode()
	}
	// A JVM/initializer crash is a runtime error, not a failed test case.
	body, readErr := os.ReadFile(status)
	if readErr != nil {
		return testCommandError(fmt.Errorf("test runner terminated without a completion status (exit %d)", exit))
	}
	code, parseErr := strconv.Atoi(string(body))
	if parseErr != nil || code < 0 || code > testcli.ExitEmptySelection || code != exit {
		return testCommandError(fmt.Errorf("invalid test runner completion status"))
	}
	return code
}

// reportEmptySelection answers a run whose path filters leave no test file, as
// the runner does when the other filters leave no test.
func reportEmptySelection(config testcli.Config) int {
	switch {
	case config.ListOnly && config.ReporterFormat == testcli.ReporterJSON:
		fmt.Println("[]")
	case !config.ListOnly && config.ReporterFormat == testcli.ReporterTap:
		fmt.Println("TAP version 13\n1..0 # SKIP no tests match the filters")
	}
	fmt.Fprintln(os.Stderr, testcli.EmptySelectionMessage)
	return testcli.ExitEmptySelection
}
