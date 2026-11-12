package graal

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// main's result decides the exit code (spec §15.2, §15.3): a returned i32, a
// returned Error's ExitStatus, and an unrescued error's ExitStatus.
func TestMainExitCodesSharedFixtures(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	java := graalJava(t)
	for _, tc := range []struct {
		fixture, stdout, stderr string
		exit                    int
	}{
		{"15_03_main_exit_codes", "hello ada\n", "usage: greet NAME", 64},
		{"15_03_main_returns_code", "partial match\n", "", 3},
		{"15_03_raised_exit_status", "starting\n", "missing config app.toml", 78},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			compiled, err := compileFile(filepath.Join("..", "..", "..", "..", "fixtures", "exec", tc.fixture, "main.able"))
			if err != nil {
				t.Fatal(err)
			}
			jar := filepath.Join(t.TempDir(), "main.jar")
			if err := os.WriteFile(jar, compiled, 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(java, "-jar", jar)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			code := 0
			var exitErr *exec.ExitError
			if err := cmd.Run(); errors.As(err, &exitErr) {
				code = exitErr.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if code != tc.exit || stdout.String() != tc.stdout || !strings.Contains(stderr.String(), tc.stderr) {
				t.Fatalf("exit %d stdout %q stderr %q; want exit %d stdout %q stderr containing %q", code, stdout.String(), stderr.String(), tc.exit, tc.stdout, tc.stderr)
			}
		})
	}
}

func TestMainRejectsUnsupportedSignature(t *testing.T) {
	if _, err := compileSource("bad_main.able", []byte("fn main() -> String { \"x\" }\n")); err == nil || !strings.Contains(err.Error(), "main must take no parameters") {
		t.Fatalf("expected main signature error, got %v", err)
	}
}
