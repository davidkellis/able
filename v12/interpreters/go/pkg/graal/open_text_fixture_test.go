package graal

import (
	"path/filepath"
	"testing"
)

func TestRuntimeCompositeFormattingSharedStrict(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "06_16_runtime_composite_formatting", "main.able")
	jar := filepath.Join(t.TempDir(), "runtime_composite_text.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("strict runtime composite source rejected: %d", code)
	}
	runSingleCarrierJar(t, "runtime_composite_text", jar, "[1, -2, 3]\n[[1], [2, 3]]\nNode { z: 7, next: Node { z: 9, next: nil } }\nPair { 11, second }\nMarker { }\n<function>\n[<function>]\n[void, void]\n[true, false]\n[nil, 7]\n")
}
