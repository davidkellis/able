package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompilerExecutesParsedStructWhereBoundsWithoutFallbacks(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "04_01_struct_declared_bounds", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-struct-where", string(source), Options{
		PackageName: "main", EmitMain: true, RequireNoFallbacks: true,
	})
	if strings.TrimSpace(stdout) != "7\n9\n11\n13" {
		t.Fatalf("native nominal bound execution: %q", stdout)
	}
}
