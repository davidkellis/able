package graal

import (
	"os"
	"path/filepath"
	"testing"

	"able/interpreter-go/pkg/parser"
)

// Every public kernel name either forces the kernel to load or is one the
// single-file path supplies itself.
func TestKernelLoadNamesCoverKernel(t *testing.T) {
	supplied := nameSet(`Array Channel Mutex Error IteratorEnd DivisionByZeroError OverflowError
		ShiftOutOfRangeError RangeError Span ParseError UnwrapError MatchError IndexError`)
	files, err := filepath.Glob("../../../../kernel/src/*.able")
	if err != nil || len(files) == 0 {
		t.Fatalf("no kernel sources: %v", err)
	}
	modParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer modParser.Close()
	declared := map[string]bool{}
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		module, err := modParser.ParseModule(source)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for _, name := range kernelScopeNames(module) {
			declared[name] = true
			if !kernelLoadNames[name] && !supplied[name] && name[:2] != "__" {
				t.Errorf("kernel name %s is missing from kernelLoadNames", name)
			}
		}
	}
	for name := range kernelLoadNames {
		if !declared[name] {
			t.Errorf("kernelLoadNames has %s, which the kernel does not declare", name)
		}
	}
}
