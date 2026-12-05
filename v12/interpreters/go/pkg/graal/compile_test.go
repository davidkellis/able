package graal

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCompileAndRun(t *testing.T) {
	java := graalJava(t)
	tests := compileRunCases()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			jar := compileJar(t, test.name+".able", test.src)
			got := runJar(t, java, jar)
			if got != test.want {
				t.Fatalf("output %q, want %q", got, test.want)
			}
		})
	}
}

// main may return void, i32, !void or !i32 (spec §15.2); other types are
// rejected.
func TestRejectsMainReturn(t *testing.T) {
	_, err := compileSource("bad.able", []byte(`
fn main() -> String {
  "x"
}
`))
	if err == nil || !strings.Contains(err.Error(), "main must take no parameters and return void, i32, !void or !i32") {
		t.Fatalf("expected a rejection, got %v", err)
	}
}

func TestRejectsInvalidEntrySignatures(t *testing.T) {
	for _, source := range []string{
		`private fn main() -> void {}`,
		`fn main(args:Array String) -> void {}`,
		`fn main<T>() -> void {}`,
	} {
		if _, err := compileSource("invalid_main.able", []byte(source)); err == nil {
			t.Fatalf("accepted invalid main: %s", source)
		}
	}
}

func compileJar(t *testing.T, name, src string) string {
	t.Helper()
	jarBytes, err := compileSource(name, []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), name+".jar")
	if err := os.WriteFile(path, jarBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func runJar(t *testing.T, java, jar string) string {
	t.Helper()
	return runJarWithTimeout(t, java, jar, 30*time.Second)
}

func runJarWithTimeout(t *testing.T, java, jar string, timeout time.Duration) string {
	t.Helper()
	env := testCompilerEnvironment(t)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, java, "-jar", jar)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		javap := filepath.Join(filepath.Dir(java), "javap")
		dump, _ := exec.Command(javap, "-c", "-p", "-v", "-classpath", jar, "able.prog.Program").CombinedOutput()
		t.Fatalf("java -jar failed: %v\nstderr:\n%s\njavap:\n%s", err, stderr.String(), dump)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr: %s", stderr.String())
	}
	return stdout.String()
}

func graalJava(t *testing.T) string {
	t.Helper()
	if configured := os.Getenv("ABLEGRAAL_JAVA"); configured != "" {
		path, err := exec.LookPath(configured)
		if err != nil {
			t.Fatal(err)
		}
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".sdkman", "candidates", "java", "current", "bin", "java")
	if _, err := os.Stat(path); err != nil {
		t.Fatal("GraalVM java not found at " + path)
	}
	return path
}
