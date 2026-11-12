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

func TestCallbackForwardMemberRecursiveInferenceFinishes(t *testing.T) {
	source := `struct Box
methods Box {
 fn feed(self:Self,make:fn()->i64,cb:fn(i64)->i64)->i64{cb(make())}
 fn feed(self:Self,make:fn()->bool,cb:fn(bool)->i64)->i64{cb(make())}
}
fn relay(box:Box,cb)->i64{box.feed(fn(){relay(box,fn(v){v})},cb)}
fn check(enabled:bool){if enabled{print(relay(Box,fn(v){v}))}}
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
