package graal

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"able/interpreter-go/internal/reporoot"
)

// TestGraalExecFixtureSweep compiles and runs every shared exec fixture with the
// ablegraal binary (one process per fixture, as a user would) and compares
// stdout and the exit code with the fixture manifest, the same expectations
// the Go interpreters are held to. Stderr text is runtime-specific and is only
// logged. Programs are checked strictly, as `able run` does: a fixture either
// runs or declares the diagnostics it is rejected with.
//
// It takes several minutes, so it runs only with ABLE_GRAAL_FIXTURE_SWEEP=1.
// ABLE_GRAAL_FIXTURE_FILTER limits it to fixture names containing a substring.
// ABLE_GRAAL_FIXTURE_NATIVE=1 compiles for native-image and runs that jar on the
// JVM: it tests the code and the metadata made for native executables without
// building them (native_metadata_test.go), and skips programs that are refused.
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
	if reporoot.Path() == "" {
		t.Fatal("repository root not found")
	}
	root := filepath.Join(reporoot.Path(), "v12", "fixtures", "exec")
	dirs, err := graalSweepFixtures(root, os.Getenv("ABLE_GRAAL_FIXTURE_FILTER"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("running %d exec fixtures from %s", len(dirs), root)
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			runGraalExecFixture(t, compiler, java, dir)
		})
	}
}

// graalSweepFixtures lists the exec fixture directories under root whose
// names contain filter. Finding none is an error, so a misplaced root or a
// mistyped filter cannot make the sweep pass vacuously.
func graalSweepFixtures(root, filter string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, entry := range entries {
		if !entry.IsDir() || filter != "" && !strings.Contains(entry.Name(), filter) {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil {
			continue
		}
		dirs = append(dirs, dir)
	}
	if len(dirs) == 0 {
		if filter != "" {
			return nil, fmt.Errorf("no exec fixtures under %s match ABLE_GRAAL_FIXTURE_FILTER=%q", root, filter)
		}
		return nil, fmt.Errorf("no exec fixtures (manifest.json) found under %s", root)
	}
	return dirs, nil
}

func TestGraalSweepFixturesFailsWhenEmpty(t *testing.T) {
	empty := t.TempDir()
	if err := os.Mkdir(filepath.Join(empty, "no_manifest"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := graalSweepFixtures(empty, ""); err == nil {
		t.Fatal("empty fixture root: expected an error")
	}
	if _, err := graalSweepFixtures(filepath.Join(empty, "missing"), ""); err == nil {
		t.Fatal("missing fixture root: expected an error")
	}
	root := filepath.Join(reporoot.Path(), "v12", "fixtures", "exec")
	dirs, err := graalSweepFixtures(root, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("discovered %d exec fixtures", len(dirs))
	if _, err := graalSweepFixtures(root, "no-fixture-has-this-name"); err == nil {
		t.Fatal("unmatched filter: expected an error")
	}
}

type graalFixtureManifest struct {
	Entry  string            `json:"entry"`
	Env    map[string]string `json:"env"`
	Expect struct {
		Stdout               []string `json:"stdout"`
		Stderr               []string `json:"stderr"`
		Output               []string `json:"output"`
		Exit                 *int     `json:"exit"`
		TypecheckDiagnostics []string `json:"typecheckDiagnostics"`
		Warnings             []string `json:"warnings"` // of a program that compiles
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
	expectDiagnostics := len(manifest.Expect.TypecheckDiagnostics) > 0
	entry := cmp.Or(manifest.Entry, "main.able")
	arguments := []string{"-o", jar, "-typecheck", "strict", entry}
	native := os.Getenv("ABLE_GRAAL_FIXTURE_NATIVE") == "1"
	if native {
		arguments = append([]string{"-native"}, arguments...)
	}
	compile := exec.Command(compiler, arguments...)
	compile.Dir, compile.Env = dir, env
	compileOutput, compileErr := compile.CombinedOutput()
	if expectDiagnostics {
		if compileErr == nil {
			t.Fatalf("expected typecheck diagnostics, but compilation succeeded")
		}
		want := fixtureDiagnostics(manifest.Expect.TypecheckDiagnostics, filepath.Base(dir))
		got := fixtureDiagnostics(fixtureOutputLines(string(compileOutput)), filepath.Base(dir))
		if !slices.Equal(got, want) {
			t.Fatalf("diagnostics mismatch:\nwant %s\ngot  %s", strings.Join(want, "\n     "), strings.Join(got, "\n     "))
		}
		return
	}
	if native && compileErr != nil && strings.Contains(string(compileOutput), "A native executable cannot load code.") {
		t.Skipf("refused: %s", firstLines(string(compileOutput), 3))
	}
	if compileErr != nil {
		t.Fatalf("compile: %v\n%s", compileErr, firstLines(string(compileOutput), 5))
	}
	if got, want := fixtureWarnings(string(compileOutput), filepath.Base(dir)), fixtureDiagnostics(manifest.Expect.Warnings, filepath.Base(dir)); !slices.Equal(got, want) {
		t.Fatalf("warnings mismatch:\nwant %s\ngot  %s", strings.Join(want, "\n     "), strings.Join(got, "\n     "))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	runArguments := []string{"-jar", jar}
	if native {
		trace := nativeTrace(t, java)
		runArguments = append([]string{trace.option()}, runArguments...)
		defer trace.check(t, jar)
	}
	run := exec.CommandContext(ctx, java, runArguments...)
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
	// A failed task that nobody asks leaves the exit status as it is (spec 12.2.5).
	if got := fixtureOutputLines(stderr.String()); exitCode == 0 && (len(manifest.Expect.Stderr) > 0 || strings.Contains(stderr.String(), "Unhandled error in a task")) && !slices.Equal(got, manifest.Expect.Stderr) {
		t.Fatalf("stderr mismatch:\nwant %q\ngot  %q", manifest.Expect.Stderr, got)
	}
	if len(manifest.Expect.Stderr) > 0 && stderr.Len() == 0 {
		t.Logf("expected stderr %q, got none", manifest.Expect.Stderr)
	}
	if manifest.Expect.Output != nil {
		// Run again with stdout and stderr on one pipe, as `2>&1` does.
		merged := exec.CommandContext(ctx, java, "-jar", jar)
		merged.Dir, merged.Env = dir, env
		var output bytes.Buffer
		merged.Stdout, merged.Stderr = &output, &output
		if err := merged.Run(); err != nil && !errors.As(err, &exitErr) {
			t.Fatalf("run: %v", err)
		}
		got := fixtureOutputLines(output.String())
		if !mergedOutputMatches(manifest.Expect.Output, got, wantExit) {
			t.Fatalf("merged output mismatch:\nwant %q\ngot  %q", manifest.Expect.Output, got)
		}
	}
}

var fixtureDiagnosticPackage = regexp.MustCompile(`^(\S+:\d+:\d+ )\S+: (typechecker: )`)

// fixtureDiagnostics sorts diagnostics and reduces them to position and
// message: the path is relative to the fixture's directory, and the package
// name, which a manifest omits, and the closing count are dropped.
func fixtureDiagnostics(lines []string, fixture string) []string {
	var out []string
	for _, line := range lines {
		if strings.HasPrefix(line, "source checking failed with ") {
			continue
		}
		if prefix, rest, ok := strings.Cut(line, " "); ok && (prefix == "typechecker:" || prefix == "note:" || prefix == "warning:") {
			if _, inside, found := strings.Cut(rest, fixture+"/"); found && !strings.Contains(strings.TrimSuffix(rest, inside), ": ") {
				rest = inside
			}
			line = fixtureDiagnosticPackage.ReplaceAllString(rest, "$1$2")
			if prefix != "typechecker:" {
				line = prefix + " " + line
			}
		}
		out = append(out, line)
	}
	slices.Sort(out)
	return out
}

func TestFixtureDiagnosticsIgnoreOnlyPathAndPackage(t *testing.T) {
	want := fixtureDiagnostics([]string{"typechecker: v12/fixtures/exec/a_diag/b.able:2:1 typechecker: no", "typechecker: v12/fixtures/exec/a_diag/main.able:1:2 ambiguous: x"}, "a_diag")
	got := fixtureDiagnostics([]string{"typechecker: /tmp/a_diag/main.able:1:2 ambiguous: x", "typechecker: /tmp/a_diag/b.able:2:1 a_diag.main: typechecker: no", "source checking failed with 2 diagnostic(s)"}, "a_diag")
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for _, other := range []string{"typechecker: a_diag/b.able:2:2 typechecker: no", "typechecker: a_diag/b.able:2:1 typechecker: yes", "typechecker: a_diag/b.able:2:1 no"} {
		if got := fixtureDiagnostics([]string{other}, "a_diag"); slices.Contains(want, got[0]) {
			t.Fatalf("%q matches %q", other, want)
		}
	}
}

// mergedOutputMatches reports whether actual is the expected merged output.
// A program expected to exit nonzero may end with the runtime's diagnostic,
// whose text differs between runtimes, after the expected lines.
func mergedOutputMatches(expected, actual []string, exit int) bool {
	if len(actual) < len(expected) || (len(actual) > len(expected) && exit == 0) {
		return false
	}
	return reflect.DeepEqual(actual[:len(expected)], expected)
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

// fixtureWarnings gives the checker's warnings in the output of a compile, each
// as often as it was printed.
func fixtureWarnings(output, fixture string) []string {
	var warnings []string
	for _, line := range fixtureOutputLines(output) {
		if strings.HasPrefix(line, "warning: ") {
			warnings = append(warnings, line)
		}
	}
	return fixtureDiagnostics(warnings, fixture)
}
