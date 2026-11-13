package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompilerExecutesGenericUnionEvidenceWithoutFallbacks(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "09_13_generic_union_evidence", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-union-evidence", string(source), Options{
		PackageName: "main", EmitMain: true, RequireNoFallbacks: true,
	})
	if strings.TrimSpace(stdout) != "7\n7\n9\n11" {
		t.Fatalf("native generic union execution: %q", stdout)
	}
}
