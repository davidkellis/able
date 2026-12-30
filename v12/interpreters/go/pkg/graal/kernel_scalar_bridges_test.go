package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestKernelScalarBridgesUseNativeValues(t *testing.T) {
	source := `fn main() {
 print(__able_char_to_codepoint('😀'))
 print(__able_f32_bits(1.5_f32));print(__able_f64_bits(-0.0_f64))
 print(__able_f64_sqrt(9.0));print(__able_u64_mul(18446744073709551615_u64,2_u64))
 bytes:=__able_String_from_builtin("aé😀")
 print(bytes.len());print(bytes[0]);print(bytes[1]);print(bytes[6])
}`
	if got := runJar(t, graalJava(t), compileJar(t, "scalar_bridges.able", source)); got != "128512\n1069547520\n9223372036854775808\n3.0\n18446744073709551614\n7\n97\n195\n128\n" {
		t.Fatalf("scalar bridges: %q", got)
	}
}

func TestRatioRuntimeAgainstIndependentOracle(t *testing.T) {
	openJars(t)
	java := graalJava(t)
	jar := compileJar(t, "ratio_oracle.able", "fn main() {}")
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, "testdata/RatioOracle.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile ratio oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, "able.prog.RatioOracle")
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.HasPrefix(string(output), "ratio oracle passed ") {
		t.Fatalf("ratio oracle: %v\n%s", err, output)
	}
	t.Log(strings.TrimSpace(string(output)))
}

func TestScalarKernelBridgeDoesNotReplaceSourceFunction(t *testing.T) {
	source := `fn __able_u64_mul()->String {"source"}
fn main() {print(__able_u64_mul())}`
	if got := runJar(t, graalJava(t), compileJar(t, "bridge_source_binding.able", source)); got != "source\n" {
		t.Fatalf("source bridge binding: %q", got)
	}
}

func TestQualifiedKernelBridgeIgnoresCallerFunctionSpelling(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "package.yml"), []byte("name: bridge_scope\n"), 0600); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(root, "main.able")
	source := `package main
import able.kernel::kernel
import able.kernel.{__able_u64_mul::multiply}
fn __able_u64_mul()->String {"source"}
fn main() {print(__able_u64_mul());print(kernel.__able_u64_mul(2_u64,3_u64));print(multiply(3_u64,4_u64))}`
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	jar, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "bridge.jar")
	if err := os.WriteFile(path, jar, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "source\n6\n12\n" {
		t.Fatalf("kernel provider binding: %q", got)
	}
}
