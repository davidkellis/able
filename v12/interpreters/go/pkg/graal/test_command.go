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

func runTestCommand(args []string) int {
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
		return testCommandError(err)
	}
	artifact := filepath.Join(dir, "tests.jar")
	if err = os.WriteFile(artifact, jar, 0600); err != nil {
		return testCommandError(err)
	}
	java := os.Getenv("ABLEGRAAL_JAVA")
	if java == "" {
		java = filepath.Join(filepath.Dir(findJavac()), "java")
	}
	status := filepath.Join(dir, "completion")
	command := exec.Command(java, "-jar", artifact)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Env = append(os.Environ(), "ABLEGRAAL_TEST_STATUS="+status, "ABLE_PATH="+strings.Join(paths, string(os.PathListSeparator)))
	if os.Getenv("ABLEGRAAL") == "" {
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
	if parseErr != nil || code < 0 || code > 2 || code != exit {
		return testCommandError(fmt.Errorf("invalid test runner completion status"))
	}
	return code
}

func testCommandError(err error) int { fmt.Fprintln(os.Stderr, "ablegraal test:", err); return 2 }
