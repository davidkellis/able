package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompilerExecutesGenericFieldEvidenceWithoutFallbacks(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "09_12_generic_field_evidence", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-field-evidence", string(source), Options{
		PackageName: "main", EmitMain: true, RequireNoFallbacks: true,
	})
	if strings.TrimSpace(stdout) != "29\n29" {
		t.Fatalf("native generic field execution: %q", stdout)
	}
}
