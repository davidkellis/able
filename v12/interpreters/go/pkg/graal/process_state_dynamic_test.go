package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestDynamicCompilerSharesArgumentsEnvironmentAndDirectory(t *testing.T) {
	compiler := buildAblegraal(t)
	directory := t.TempDir()
	wrapper := filepath.Join(t.TempDir(), "compiler")
	// This executable observes the actual child process state, independently
	// of the runtime's environment and working-directory accessors.
	script := "#!/bin/sh\n[ \"$ABLE_OS_CHILD_TEST\" = shared ] || exit 81\n[ \"$PWD\" = '" + directory + "' ] || exit 82\nexec '" + compiler + "' \"$@\"\n"
	if err := os.WriteFile(wrapper, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	source := `extern java fn configure()->void {
 ProcessState.changeDirectory(` + strconv.Quote(directory) + `);
 ProcessState.setEnvironment("ABLE_OS_CHILD_TEST","shared");
 ProcessState.setEnvironment("ABLEGRAAL",` + strconv.Quote(wrapper) + `);
}
fn main() {
 configure()
 p:=dyn.def_package("arguments.shared")!
 p.def("fn count()->i64 {__able_os_args().len() as i64}")!
 dynimport arguments.shared.{count}
 print(count());print(dyn.eval("__able_os_args().len()")!)
}`
	jar := compileJar(t, "process_state_dynamic.able", source)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, graalJava(t), "-jar", jar, "first", "é😀", "").CombinedOutput()
	if err != nil || string(output) != "3\n3\n" {
		t.Fatalf("dynamic process state: %v: %s", err, output)
	}
}
