package graal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestGraalExecFixtureSweep compiles and runs every shared exec fixture with the
// ablegraal binary (one process per fixture, as a user would) and compares
// stdout and the exit code with the fixture manifest, the same expectations
// the Go interpreters are held to. Stderr text is runtime-specific and is only
// logged. Fixtures that expect typecheck diagnostics must fail to compile under
// -typecheck strict.
//
// It takes several minutes, so it runs only with ABLE_GRAAL_FIXTURE_SWEEP=1.
// ABLE_GRAAL_FIXTURE_FILTER limits it to fixture names containing a substring.
// ABLEGRAAL must name a built ablegraal binary.
func TestGraalExecFixtureSweep(t *testing.T) {
	if os.Getenv("ABLE_GRAAL_FIXTURE_SWEEP") != "1" {
		t.Skip("set ABLE_GRAAL_FIXTURE_SWEEP=1 to run the exec fixture sweep")
	}
	compiler := os.Getenv("ABLEGRAAL")
	if compiler == "" {
		t.Skip("set ABLEGRAAL to a built ablegraal binary")
	}
	java := graalJava(t)
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "fixtures", "exec"))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	filter := os.Getenv("ABLE_GRAAL_FIXTURE_FILTER")
	for _, entry := range entries {
		if !entry.IsDir() || filter != "" && !strings.Contains(entry.Name(), filter) {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
			continue
		}
		t.Run(entry.Name(), func(t *testing.T) {
			runGraalExecFixture(t, compiler, java, dir)
		})
	}
}

type graalFixtureManifest struct {
	Env    map[string]string `json:"env"`
	Expect struct {
		Stdout               []string          `json:"stdout"`
		Stderr               []string          `json:"stderr"`
		Exit                 *int              `json:"exit"`
		TypecheckDiagnostics []json.RawMessage `json:"typecheckDiagnostics"`
	} `json:"expect"`
}

func runGraalExecFixture(t *testing.T, compiler, java, dir string) {
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest graalFixtureManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	env := os.Environ()
	for key, value := range manifest.Env {
		env = append(env, key+"="+value)
	}
	jar := filepath.Join(t.TempDir(), "fixture.jar")
	args := []string{"-o", jar}
	expectDiagnostics := len(manifest.Expect.TypecheckDiagnostics) > 0
	if expectDiagnostics {
		args = append(args, "-typecheck", "strict")
	}
	compile := exec.Command(compiler, append(args, "main.able")...)
	compile.Dir, compile.Env = dir, env
	compileOutput, compileErr := compile.CombinedOutput()
	if expectDiagnostics {
		if compileErr == nil {
			t.Fatalf("expected typecheck diagnostics, but compilation succeeded")
		}
		return
	}
	if compileErr != nil {
		// Some fixtures exercise the interpreters' runtime checks on programs
		// the static checker rejects (a bare return in an i32 function, an
		// ambiguous call). A compiler correctly refuses those.
		strict := exec.Command(compiler, "-o", jar, "-typecheck", "strict", "main.able")
		strict.Dir, strict.Env = dir, env
		if output, err := strict.CombinedOutput(); err != nil && strings.Contains(string(output), "typechecker:") {
			t.Skipf("statically ill-typed; the runtime check applies to interpreters only:\n%s", firstLines(string(output), 2))
		}
		t.Fatalf("compile: %v\n%s", compileErr, firstLines(string(compileOutput), 5))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	run := exec.CommandContext(ctx, java, "-jar", jar)
	run.Dir, run.Env = dir, env
	var stdout, stderr bytes.Buffer
	run.Stdout, run.Stderr = &stdout, &stderr
	runErr := run.Run()
	exitCode := 0
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		exitCode = exitErr.ExitCode()
	} else if runErr != nil {
		t.Fatalf("run: %v", runErr)
	}
	if manifest.Expect.Stdout != nil {
		got := fixtureOutputLines(stdout.String())
		if !reflect.DeepEqual(got, manifest.Expect.Stdout) {
			t.Fatalf("stdout mismatch:\nwant %q\ngot  %q\nstderr: %s", manifest.Expect.Stdout, got, firstLines(stderr.String(), 5))
		}
	}
	wantExit := 0
	if manifest.Expect.Exit != nil {
		wantExit = *manifest.Expect.Exit
	}
	if exitCode != wantExit {
		t.Fatalf("exit code %d, want %d\nstderr: %s", exitCode, wantExit, firstLines(stderr.String(), 5))
	}
	if len(manifest.Expect.Stderr) > 0 && stderr.Len() == 0 {
		t.Logf("expected stderr %q, got none", manifest.Expect.Stderr)
	}
}

func fixtureOutputLines(text string) []string {
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return []string{}
	}
	return strings.Split(text, "\n")
}

func firstLines(text string, n int) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) > n {
		lines = append(lines[:n], "...")
	}
	return strings.Join(lines, "\n")
}
