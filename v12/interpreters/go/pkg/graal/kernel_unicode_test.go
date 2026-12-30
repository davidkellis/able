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

func TestKernelUnicodeBridgeRoundTripsAndFailures(t *testing.T) {
	source := `fn main() {
  print(__able_String_to_builtin(__able_String_from_builtin("aé😀")))
  print(__able_char_from_codepoint(128512))
  print(__able_char_simple_fold_next('k'));print(__able_char_simple_fold_next('K'))
  invalid:Array u8:=[255]
  print((__able_String_to_builtin(invalid) rescue {case _:Error=>"invalid"}))
  print((__able_char_from_codepoint(55296) rescue {case _:Error=>'?' }))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "unicode_bridges.able", source)); got != "aé😀\n😀\nK\nK\ninvalid\n?\n" {
		t.Fatalf("Unicode bridges: %q", got)
	}
}

func TestUnicodeBridgeMatchesReferenceAcrossAllCodepoints(t *testing.T) {
	openJars(t)
	java := graalJava(t)
	jar := compileJar(t, "unicode_oracle.able", "fn main() {}")
	classes := t.TempDir()
	pairs := filepath.Join(classes, "fold.txt")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", "./tools/unicode-fold", "-oracle", pairs)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("reference fold oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, "testdata/UnicodeBridgeOracle.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile Unicode oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, "able.prog.UnicodeBridgeOracle", pairs)
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.HasPrefix(string(output), "unicode bridge oracle passed all ") {
		// The JVM table is generated from Go's unicode package; a Go upgrade
		// with newer Unicode tables makes it stale.
		t.Fatalf("Unicode oracle: %v\n%s\n(after a Go upgrade, regenerate: go run ./tools/unicode-fold -output dynruntime/UnicodeFoldData.java)", err, output)
	}
	t.Log(strings.TrimSpace(string(output)))
}
