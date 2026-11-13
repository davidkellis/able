package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

// A nullable or union type satisfies a PartialEq bound only when its non-nil
// members do.
func TestOutcomeEqualityBoundNeedsComparableMembers(t *testing.T) {
	source := `struct Opaque { n: i32 }
fn same_as<T>(a: T, b: T) -> bool where T: PartialEq T { a == b }
fn main() -> void { x: ?Opaque := nil; print(same_as(x, x)) }
`
	_, err := compileHashKernelSource(t, source)
	if err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("?Opaque satisfied PartialEq: %v", err)
	}
}

// A kernel interface named early in a file still sends it through the
// loader when later type names follow (each visited node used to overwrite
// the result).
func TestKernelResidentReferenceSurvivesLaterTypeNames(t *testing.T) {
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte("fn f<T>(a: T) -> bool where T: PartialEq T { true }\nfn main() -> void { x: ?String := nil; print(x) }\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !referencesKernelResidentInterface(module) {
		t.Fatal("PartialEq reference was lost")
	}
}

func compileHashKernelSource(t *testing.T, source string) ([]byte, error) {
	t.Helper()
	entry := filepath.Join(t.TempDir(), "main.able")
	if err := os.WriteFile(entry, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	return compileFile(entry)
}
