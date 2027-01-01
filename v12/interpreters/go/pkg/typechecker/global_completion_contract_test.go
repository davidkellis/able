package typechecker

import (
	"os"
	"path/filepath"
	"testing"

	"able/interpreter-go/pkg/driver"
)

func TestGlobalBuiltinCompletionContracts(t *testing.T) {
	for _, row := range []struct {
		name, source string
		reject       bool
	}{
		{"print_is_not_nil", `fn emit()->nil {print("x")};fn main()->void {}`, true},
		{"flush_is_not_nil", `fn drain()->nil {future_flush()};fn main()->void {}`, true},
		{"yield_is_not_nil", `fn take(value:nil)->nil {value};fn main()->void {task:=spawn {take(future_yield())};task.cancel();void}`, true},
		{"print_cannot_fail", `fn emit()->void {print("x")!;print("after")};fn main()->void {emit()}`, true},
		{"flush_cannot_fail", `fn drain()->void {future_flush()!;print("after")};fn main()->void {drain()}`, true},
		{"yield_cannot_fail", `fn main()->void {task: (Future void) := spawn {future_yield()!;print("after")};task.value() or {err=>raise err}}`, true},
		{"void_alias", `type Done = void;fn emit()->Done {print("x")!;void};fn main()->void {emit()}`, true},
		{"local_flush_shadow", `fn get()->i64 {future_flush: (() -> i64) := fn()->i64 {17_i64};future_flush()};fn main()->void {}`, false},
		{"local_print_shadow", `fn get()->i64 {print: (i64 -> i64) := fn(n:i64)->i64 {n};print(17_i64)};fn main()->void {}`, false},
		{"wrong_flush_arity", `fn main()->void {future_flush(1_i64)}`, true},
	} {
		t.Run(row.name, func(t *testing.T) {
			entry := filepath.Join(t.TempDir(), "main.able")
			if err := os.WriteFile(entry, []byte(row.source), 0600); err != nil {
				t.Fatal(err)
			}
			loader, err := driver.NewLoader(nil)
			if err != nil {
				t.Fatal(err)
			}
			defer loader.Close()
			program, err := loader.Load(entry)
			if err != nil {
				t.Fatal(err)
			}
			result, err := NewProgramChecker().Check(program)
			if err != nil {
				t.Fatal(err)
			}
			if row.reject != (len(result.Diagnostics) > 0) {
				t.Fatalf("reject=%t; diagnostics=%v", row.reject, result.Diagnostics)
			}
		})
	}
}
