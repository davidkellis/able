package graal

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
)

// The Go interpreter (`able run`) is the reference implementation that
// Graal output is compared with. (The legacy Go compiler that used to serve
// this purpose is archived in v12/archive/go-compiler.)

var referenceAble struct {
	once sync.Once
	path string
	err  error
	out  []byte
}

// TestMain removes the reference binary built for this test process. Java
// extern adapters compiled by tests are cached for this process only, so test
// programs in temporary directories do not accumulate in the user's cache.
func TestMain(m *testing.M) {
	var hostJavaCache string
	if os.Getenv("ABLEGRAAL_HOST_JAVA_CACHE") == "" {
		if dir, err := os.MkdirTemp("", "able-host-java-cache-"); err == nil {
			hostJavaCache = dir
			_ = os.Setenv("ABLEGRAAL_HOST_JAVA_CACHE", dir)
		}
	}
	code := m.Run()
	if referenceAble.path != "" {
		_ = os.RemoveAll(filepath.Dir(referenceAble.path))
	}
	if hostJavaCache != "" {
		_ = os.RemoveAll(hostJavaCache)
	}
	os.Exit(code)
}

// referenceAbleBinary builds cmd/able once per test process. ABLE_REFERENCE
// names a prebuilt binary instead.
func referenceAbleBinary(t *testing.T) string {
	t.Helper()
	if configured := os.Getenv("ABLE_REFERENCE"); configured != "" {
		return configured
	}
	referenceAble.once.Do(func() {
		dir, err := os.MkdirTemp("", "able-reference-")
		if err != nil {
			referenceAble.err = err
			return
		}
		referenceAble.path = filepath.Join(dir, "able")
		cmd := exec.Command("go", "build", "-o", referenceAble.path, "../../cmd/able")
		referenceAble.out, referenceAble.err = cmd.CombinedOutput()
	})
	if referenceAble.err != nil {
		t.Fatalf("build reference able: %v\n%s", referenceAble.err, referenceAble.out)
	}
	return referenceAble.path
}

// knownInterpreterDivergences lists the programs whose Graal and interpreter
// results differ, found when these comparisons moved from the archived Go
// compiler to the interpreter (PLAN.md tracks them). Each entry must keep
// differing; one that starts to match fails until it is removed.
var knownInterpreterDivergences = map[string]string{
	"choiceunwrap":       "interpreter prints an empty line and nil for missing ?T payloads",
	"resultok":           "interpreter: member access on an integer success value",
	"resultunwrap":       "interpreter prints the Missing struct instead of its message",
	"resultunwrapor":     "interpreter `or` keeps the failure value",
	"resultunwraporelse": "interpreter `or {}` keeps the failure value",
	"resultmap":          "interpreter: arithmetic on a mapped !T value",
	"structalias":        "interpreter: struct alias undefined at run time",
	"ifacealias":         "interpreter: interface alias unknown in constraints",
	"genericalias":       "interpreter: generic struct alias undefined at run time",
	"aliaswhere":         "interpreter: generic struct alias undefined at run time",
	"implinferred":       "checker: impl method where-clause count",
	"selfwhere":          "interpreter: Display through a where-bounded wrapper",
	"unionstatic":        "checker: static member on a union type",
	"arraybulk":          "checker requires import able.collections.array for push_all",
	"arrayset":           "checker requires import able.collections.array for set",
	"arraysetvalue":      "checker requires import able.collections.array for set",
	"discard":            "checker requires import able.collections.array for set",
	"arraynew":           "checker: Array not in scope without import",
	"arraylen":           "checker: Array not in scope without import",
	"strlen":             "checker requires import able.text.string for len_bytes",
	"genericiface":       "checker: ambiguous generic interface implementation",
	"await":              "checker: await on Future | Awaitable union",
	"error":              "checker: no message member on DivisionByZeroError",
}

// referenceInterpreterOutput runs source on the interpreter, returning its
// output or a description of its failure.
func referenceInterpreterOutput(t *testing.T, source string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	entry := filepath.Join(dir, "app.able")
	if err := os.WriteFile(entry, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(referenceAbleBinary(t), "run", entry)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Sprintf("reference interpreter failed: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	return stdout.String(), ""
}

// runReferenceInterpreter runs a single-file program on the Go interpreter
// and returns its standard output.
func runReferenceInterpreter(t *testing.T, source string) string {
	t.Helper()
	dir := t.TempDir()
	entry := filepath.Join(dir, "app.able")
	if err := os.WriteFile(entry, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	return runReferenceEntry(t, entry)
}

func runReferenceEntry(t *testing.T, entry string) string {
	t.Helper()
	cmd := exec.Command(referenceAbleBinary(t), "run", entry)
	cmd.Dir = filepath.Dir(entry)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("reference interpreter failed: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	return stdout.String()
}
