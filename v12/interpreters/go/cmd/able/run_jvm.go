package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	"able/interpreter-go/pkg/graal"
)

// runJVMEntry compiles the entry with the Graal compiler into a temporary jar
// and runs it. The program's exit code is the command's.
func runJVMEntry(entryAbs string, programArgs []string, options entryRunOptions) int {
	java, err := findRunJava()
	if err != nil {
		fmt.Fprintf(os.Stderr, "able run: %v\n", err)
		return 1
	}
	dir, err := os.MkdirTemp("", "able-run-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "able run: %v\n", err)
		return 1
	}
	defer os.RemoveAll(dir)
	jar := filepath.Join(dir, "program.jar")
	check := "strict"
	if options.skipTypecheck {
		check = "off"
	}
	args := []string{"-quiet", "-typecheck", check, "-o", jar}
	if options.withTests {
		args = append(args, "-with-tests")
	}
	if code := graal.Run(append(args, entryAbs)); code != 0 {
		return code
	}
	command := exec.Command(java, append([]string{"-jar", jar}, programArgs...)...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if command.Env, err = jvmProgramEnv(java); err != nil {
		fmt.Fprintf(os.Stderr, "able run: %v\n", err)
		return 1
	}
	code, err := runForwardingSignals(command)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able run: %v\n", err)
		return 1
	}
	return code
}

// runJVMTests runs `able test` on the JVM.
func runJVMTests(args []string) int {
	java, err := findRunJava()
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}
	env, err := jvmProgramEnv(java)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able test: %v\n", err)
		return 2
	}
	return graal.RunTests("able test", java, env, args)
}

func findRunJava() (string, error) {
	java, err := exec.LookPath(buildTimeJava())
	if err != nil {
		return "", fmt.Errorf("no Java found (%v); install GraalVM CE 25 and set ABLE_JAVA or JAVA_HOME to it", err)
	}
	return java, nil
}

// jvmProgramEnv lets the program compile runtime-defined code with this able,
// unless ABLEGRAAL already names a compiler.
func jvmProgramEnv(java string) ([]string, error) {
	env := append(os.Environ(), "ABLE_JAVA="+java)
	if os.Getenv("ABLEGRAAL") != "" {
		return env, nil
	}
	self, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("locate able binary: %w", err)
	}
	return append(env, "ABLEGRAAL="+self, "ABLEGRAAL_MODE=able"), nil
}

// runForwardingSignals keeps able alive until the program ends, so it can
// report the exit code and remove the jar. A terminal already sends an
// interrupt to the program itself; a termination request is passed on.
func runForwardingSignals(command *exec.Cmd) (int, error) {
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)
	if err := command.Start(); err != nil {
		return 0, err
	}
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case received := <-signals:
				if received != os.Interrupt {
					_ = command.Process.Signal(received)
				}
			case <-done:
				return
			}
		}
	}()
	err := command.Wait()
	var exited *exec.ExitError
	if err != nil && !errors.As(err, &exited) {
		return 0, err
	}
	if status, ok := command.ProcessState.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal()), nil
	}
	return command.ProcessState.ExitCode(), nil
}
