package graal

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestOSArgumentsInstalledBeforeGlobalsAndCopied(t *testing.T) {
	source := `saved:=__able_os_args()
fn main() {
 print(saved.len());print(saved[0]);print(saved[1])
 saved[0]="changed"
 current:=__able_os_args();print(current[0]);current.push("extra")
 print(__able_os_args().len())
}`
	jar := compileJar(t, "os_arguments.able", source)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, graalJava(t), "-jar", jar, "é😀", "").CombinedOutput()
	if err != nil || string(output) != "2\né😀\n\né😀\n2\n" {
		t.Fatalf("args: %v: %s", err, output)
	}
}

func TestOSExitAndNegativeExit(t *testing.T) {
	jar := compileJar(t, "os_exit.able", `fn main() {print("before");__able_os_exit(12);print("after")}`)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, graalJava(t), "-jar", jar).CombinedOutput()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 12 || string(output) != "before\n" {
		t.Fatalf("exit: %v: %s", err, output)
	}
	source := `fn main() {
 do {__able_os_exit(-1)} rescue {case error=>print(error.message())}
 print("alive")
}`
	if got := runJar(t, graalJava(t), compileJar(t, "os_negative_exit.able", source)); got != "exit code must be non-negative\nalive\n" {
		t.Fatalf("negative: %q", got)
	}
	if _, err := compileSource("os_bad_exit.able", []byte(`fn main() {code:=12_i64;__able_os_exit(code)}`)); err == nil || strings.Contains(err.Error(), "parser:") {
		t.Fatalf("exit silently narrowed i64: %v", err)
	}
}

func TestOSKernelAliasesAndShadowing(t *testing.T) {
	source := `import able.kernel.{__able_os_args::arguments,__able_os_exit::exit_now}
fn __able_os_args()->String {"source"}
fn main() {
 print(__able_os_args());print(arguments().len())
 exit_now:=fn(value:i32)->String {"local"};print(exit_now(12))
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "source\n0\nlocal\n" {
		t.Fatalf("lookup: %q", got)
	}
}
