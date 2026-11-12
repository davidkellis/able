package graal

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

func TestKernelPrimitiveCloneCapabilities(t *testing.T) {
	source := `import able.kernel.{Clone}
fn copy<T:Clone>(value:T)->T {value.clone()}
fn main() {
 print(copy(127_i8));print(copy(65535_u16));print(copy(42_i32));print(copy(7_i64))
 print(copy(340282366920938463463374607431768211455_u128))
 print(copy(-170141183460469231731687303715884105728_i128))
 print(copy(true));print(copy('😀'));print(copy("é😀"));print(copy(nil))
 print(copy(1.5_f32));print(copy(-2.5_f64))
 view:Clone:=7_i64;again:Clone:=view.clone();print(again match {case n:i64=>n,case _=>0_i64})
}`
	want := "127\n65535\n42\n7\n340282366920938463463374607431768211455\n-170141183460469231731687303715884105728\ntrue\n😀\né😀\nnil\n1.5\n-2.5\n7\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("primitive Clone: %q", got)
	}
}

func TestUserCloneInterfaceDoesNotGainImplicitImplementations(t *testing.T) {
	source := `interface Clone for T {fn clone(self:Self)->Self}
fn copy<T:Clone>(value:T)->T {value.clone()};fn main() {print(copy(7_i64))}`
	if _, err := compileSource("user_clone.able", []byte(source)); err == nil {
		t.Fatal("a user interface acquired the canonical primitive capability")
	}
}

func TestCanonicalPrimitiveCloneCannotBeRedefined(t *testing.T) {
	for _, declaration := range []string{
		`impl Clone for i64 {fn clone(self:Self)->i64 {self}}`,
		`private impl Clone for nil {fn clone(self:Self)->nil {nil}}`,
	} {
		entry := writeReexportPackage(t, map[string]string{"main.able": "import able.kernel.{Clone}\n" + declaration + "\nfn main() {}"})
		if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "cannot redefine") {
			t.Fatalf("primitive Clone redefinition: %v", err)
		}
	}
}

func TestCanonicalOptionsCloneAliasUsesBuiltinProvider(t *testing.T) {
	source := `import able.core.options.{Option}
import able.kernel.{Clone}
fn copy<T:Clone>(value:T)->T {value.clone()}
fn main() {print(copy(nil));print(copy("value"))}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "nil\nvalue\n" {
		t.Fatalf("canonical Clone alias: %q", got)
	}
}

func TestCanonicalPrimitiveCloneProviderMustBeExactIdentity(t *testing.T) {
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, tc := range []struct {
		full, declaration string
		accepted          bool
	}{
		{"able.core.options", `impl Clone for nil {fn clone(self:Self)->nil {nil}}`, true},
		{"able.text.string", `impl Clone for String {fn clone(self:Self)->String {self}}`, true},
		{"consumer", `impl Clone for String {fn clone(self:Self)->String {self}}`, false},
		{"able.core.options", `impl Clone for nil {fn clone(self:Self)->nil {return nil}}`, true},
		{"consumer", `impl Clone for nil {fn clone(self:Self)->nil {nil}}`, false},
		{"able.core.options", `private impl Clone for nil {fn clone(self:Self)->nil {nil}}`, false},
		{"able.core.options", `impl Clone for nil {fn clone(self:Self)->nil {raise "bad"}}`, false},
	} {
		module, err := p.ParseModule([]byte(tc.declaration))
		if err != nil {
			t.Fatal(err)
		}
		if got := canonicalPrimitiveClone(tc.full, module.Body[0]); got != tc.accepted {
			t.Fatalf("provider %s: got %v", tc.declaration, got)
		}
	}
}
