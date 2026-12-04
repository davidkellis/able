package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"able/interpreter-go/internal/releaseassets"
)

func runJVMRepl(args []string) int {
	if len(args) != 0 {
		fmt.Fprintln(os.Stderr, "able repl takes no arguments")
		return 1
	}
	if err := launchJVMRepl(); err != nil {
		var exited *exec.ExitError
		if errors.As(err, &exited) && exited.ExitCode() > 0 {
			return exited.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "able repl: %v\n", err)
		return 1
	}
	return 0
}

func launchJVMRepl() error {
	home, err := resolveAbleHome()
	if err != nil {
		return err
	}
	root, err := releaseassets.Install(home)
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	java := buildTimeJava()
	java, err = exec.LookPath(java)
	if err != nil {
		return fmt.Errorf("find JVM: %w", err)
	}
	warnUnlessCommunityJava("able repl")
	entry := filepath.Join(root, "stdlib", "src", "repl.able")
	cmd := exec.Command(java, "-Dable.repl.entry="+entry, "-jar", filepath.Join(root, "repl.jar"))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), "ABLEGRAAL="+self, "ABLEGRAAL_MODE=able", "ABLE_JAVA="+java)
	return cmd.Run()
}
