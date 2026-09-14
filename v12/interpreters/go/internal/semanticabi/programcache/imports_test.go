package programcache

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestProductionDependenciesExcludeLegacyOwners(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate programcache package")
	}
	command := exec.Command("go", "list", "-deps", ".")
	command.Dir = filepath.Dir(sourceFile)
	output, err := command.Output()
	if err != nil {
		t.Fatalf("go list programcache dependencies: %v", err)
	}
	dependencies := make(map[string]bool)
	for _, dependency := range strings.Fields(string(output)) {
		dependencies[dependency] = true
	}
	for _, forbidden := range []string{
		"able/interpreter-go/pkg/runtime",
		"able/interpreter-go/pkg/interpreter",
		"able/interpreter-go/pkg/compiler",
		"able/interpreter-go/pkg/compiler/bridge",
		"able/interpreter-go/internal/semanticabi/gobinding",
		"able/interpreter-go/internal/semanticruntime",
	} {
		if dependencies[forbidden] {
			t.Fatalf("programcache production dependencies contain %s", forbidden)
		}
	}
}
