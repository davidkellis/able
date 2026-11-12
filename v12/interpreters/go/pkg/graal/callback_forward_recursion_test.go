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

func TestCallbackForwardRecursiveInferenceFinishes(t *testing.T) {
	source := `fn choose(make:fn()->i64,cb:fn(i64)->i64)->i64{cb(make())}
fn choose(make:fn()->bool,cb:fn(bool)->i64)->i64{cb(make())}
fn relay(cb)->i64{choose(fn(){relay(fn(v){v})},cb)}
fn check(enabled:bool){if enabled{print(relay(fn(v){v}))}}
fn main(){check(false);print("ready")}`
	entry := filepath.Join(t.TempDir(), "recursive_forwarding.able")
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	compiler := buildAblegraal(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, compiler, "-o", filepath.Join(t.TempDir(), "recursive.jar"), entry)
	output, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("recursive callback inference did not finish: %v", ctx.Err())
	}
	// This safety check permits future acceptance of the currently unsupported
	// cycle; it does not make today's missing-context diagnostic normative.
	if err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || strings.Contains(string(output), "panic:") || strings.Contains(string(output), "fatal error:") || strings.Contains(string(output), "parser:") {
			t.Fatalf("recursive callback inference crashed: %v\n%s", err, output)
		}
	}
}
