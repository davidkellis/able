package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFutureAnnotationsAndVoidCompletionStrictSingleCarrier(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "12_35_future_annotation_completion", "main.able")
	jar := filepath.Join(t.TempDir(), "completion.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("strict Future completion rejected: %d", code)
	}
	runSingleCarrierJar(t, "future_completion", jar, "true\ntrue\n0\nafter\n17\ntrue\nfalse\ntrue\n")
}

func TestAnnotatedFutureNativeNameKeepsExistingFreeFunctionSelection(t *testing.T) {
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.able")
	source := `fn status(task:Future i64)->String {"shadow"}
fn use(task:Future i64)->String {task.status()}
fn main()->void {task: (Future i64) := spawn {1_i64};print(use(task))}`
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(dir, "selection.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("existing annotated Future helper selection rejected: %d", code)
	}
	runSingleCarrierJar(t, "future_native_name", jar, "shadow\n")
}
