package typechecker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/driver"
)

func TestFutureUFCSChecking(t *testing.T) {
	for _, row := range []struct {
		name, source string
		reject       bool
	}{
		{"direct", `fn keep(task:Future i64)->Future i64 {task};fn main()->void {task:=spawn{7_i64};task.keep();void}`, false},
		{"bound", `fn keep(task:Future i64)->Future i64 {task};fn main()->void {task:=spawn{7_i64};bound:=task.keep;bound();void}`, false},
		{"alias", `type Job=Future i64;fn keep(task:Job)->Job {task};fn main()->void {task:=spawn{7_i64};bound:=task.keep;bound();void}`, false},
		{"builtin", `fn main()->void {task:=spawn{7_i64};bound:=task.status;bound();void}`, false},
		{"incompatible", `fn keep(text:String)->String {text};fn main()->void {task:=spawn{7_i64};bound:=task.keep;bound();void}`, true},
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
			diagnostics := result.Diagnostics
			if row.reject {
				for _, d := range diagnostics {
					if strings.Contains(d.Diagnostic.Message, "future handle has no member 'keep'") {
						return
					}
				}
				t.Fatalf("expected incompatible receiver rejection, got %v", diagnostics)
			}
			if len(diagnostics) != 0 {
				t.Fatalf("unexpected diagnostics: %v", diagnostics)
			}
		})
	}
}
