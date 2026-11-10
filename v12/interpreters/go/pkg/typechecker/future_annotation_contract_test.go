package typechecker

import (
	"os"
	"path/filepath"
	"testing"

	"able/interpreter-go/pkg/driver"
)

func TestCanonicalFutureAnnotationContracts(t *testing.T) {
	for _, row := range []struct {
		name, source string
		reject       bool
	}{
		{"inferred_missing", `fn main()->void {task:=spawn{7_i64};task.missing();void}`, true},
		{"annotated_missing", `fn use(task:Future i64)->void {task.missing();void};fn main()->void {}`, true},
		{"alias_missing", `type Job T = Future T;fn use(task:Job i64)->void {task.missing();void};fn main()->void {}`, true},
		{"status_arity", `fn use(task:Future i64)->void {task.status(1_i64);void};fn main()->void {}`, true},
		{"value_result", `fn use(task:Future i64)->String {task.value() or {0_i64}};fn main()->void {}`, true},
		{"inferred_cancel_is_not_nil", `fn use()->nil {task:=spawn{7_i64};task.cancel()};fn main()->void {}`, true},
		{"annotated_cancel_is_not_nil", `fn use(task:Future i64)->nil {task.cancel()};fn main()->void {}`, true},
		{"valid_payload", `type Job T = Future T;fn read(task:Job i64)->i64 {task.value() or {0_i64}};fn main()->void {task: (Job i64) := spawn {7_i64};print(read(task))}`, false},
		{"specific_free_native_name_direct", `fn status(task:Future i64)->String {"shadow"};fn use(task:Future i64)->String {task.status()};fn main()->void {}`, false},
		{"specific_free_native_name_capture", `fn status(task:Future i64)->String {"shadow"};fn use(task:Future i64)->String {bound:=task.status;bound()};fn main()->void {}`, false},
		{"shadow_fields", `struct Future T {payload:T};fn read(task:Future String)->String {task.payload};fn main()->void {print(read(Future {payload:"ordinary"}))}`, false},
		{"shadow_missing", `struct Future T {payload:T};fn read(task:Future String)->void {task.missing();void};fn main()->void {}`, true},
		{"generic_nominal_missing", `struct Box T {payload:T};fn read(task:Box String)->void {task.missing();void};fn main()->void {}`, true},
		{"empty_generic_nominal_missing", `struct Box T {};fn read(task:Box String)->void {task.missing();void};fn main()->void {}`, true},
		{"unresolved_native_array_callbacks", `fn main()->void {callbacks: Array (i32 -> i32) := [];fn read(n:i32)->i32 {n};callbacks.push(read);void}`, false},
		{"divmod_fields", `fn divide()->i32 {pair:=(-7_i32)/%3_i32;pair.quotient+pair.remainder};fn main()->void {}`, false},
		{"divmod_field_width", `fn divide()->String {(7_i32/%3_i32).quotient};fn main()->void {}`, true},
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
