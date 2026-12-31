package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInheritedRequiredMethodsFixture(t *testing.T) {
	for name, want := range map[string]string{
		"10_10_interface_inheritance_defaults": "P:id-3\nC:P:id-3\n",
		"10_27_inherited_implementations":      "a:one\nb:two\na\nb\nchild:a\nchild:b\na:changed\nchild:a\na\na:changed\nb\n",
	} {
		t.Run(name, func(t *testing.T) {
			entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", name, "main.able")
			body, err := compileFile(entry)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "inheritance.jar")
			if err := os.WriteFile(path, body, 0600); err != nil {
				t.Fatal(err)
			}
			if got := runJar(t, graalJava(t), path); got != want {
				t.Fatalf("inheritance: %q", got)
			}
		})
	}
}

func TestInheritedDefaultsDoNotCreateFalseProofCycles(t *testing.T) {
	for _, definitions := range []string{
		`impl First for Box {fn read(self:Self)->i32 {3}};impl Child for Box {}`,
		`impl Child for Box {};impl First for Box {fn read(self:Self)->i32 {3}}`,
		`impl Child for Box {};impl Parent for Box {fn read(self:Self)->i32 {3};fn label(self:Self)->i32 {20}}`,
	} {
		source := `interface Parent {fn read(self:Self)->i32;fn label(self:Self)->i32 {self.read()+1}}
interface First for Self : Parent {}
interface Child for Self : Parent {}
struct Box {}
` + definitions + "\n" + `fn main() {view:Child:=Box {};print(view.read());print(view.label())}`
		want := "3\n4\n"
		if strings.Contains(definitions, "20") {
			want = "3\n20\n"
		}
		if got := runJar(t, graalJava(t), compileJar(t, "inherited_proof_cycle.able", source)); got != want {
			t.Fatalf("inherited defaults: %q", got)
		}
	}
}

func TestInheritedMethodsAreIndependentOfImplementationOrder(t *testing.T) {
	declarations := []string{
		`impl Child for Box {};impl Parent for Box {fn read(self:Self)->i32 {self.value}}`,
		`impl Parent for Box {fn read(self:Self)->i32 {self.value}};impl Child for Box {}`,
		`impl<T> Child for Box T {};impl<T> Parent for Box T {fn read(self:Self)->i32 {self.value}}`,
	}
	for i, definitions := range declarations {
		t.Run(string(rune('a'+i)), func(t *testing.T) {
			box, literal := `struct Box {value:i32}`, `Box {value:7}`
			if i == 2 {
				box, literal = `struct Box T {value:i32,other:T}`, `Box {value:7,other:true}`
			}
			source := `interface Parent {fn read(self:Self)->i32;fn label(self:Self)->i32 {self.read()+1}}
interface Child for Self : Parent {fn next(self:Self)->i32 {self.label()+1}}
` + box + "\n" + definitions + "\n" + `fn main() {view:Child:=` + literal + `;print(view.read());print(view.label());print(view.next());base:Parent:=view;print(base.read())}`
			if got := runJar(t, graalJava(t), compileJar(t, "inherited_order.able", source)); got != "7\n8\n9\n7\n" {
				t.Fatalf("inherited order: %q", got)
			}
		})
	}
}

func TestInheritedGenericMethodsAndSelfResults(t *testing.T) {
	source := `interface Parent {fn read(self:Self)->i32;fn echo<T>(self:Self,value:T)->T;fn copy(self:Self)->Self {self}}
interface Child for Self : Parent {fn twice<T>(self:Self,value:T)->T {self.echo(value)}}
struct Box {value:i32}
impl Child for Box {}
impl Parent for Box {fn read(self:Self)->i32 {self.value};fn echo<T>(self:Self,value:T)->T {value}}
fn main() {b:=Box {value:3};view:Child:=b;copy:=view.copy();b.value=9;print(copy.read());print(view.echo(4));print(view.twice("word"));print(Child.echo(b,true))}`
	if got := runJar(t, graalJava(t), compileJar(t, "inherited_generic.able", source)); got != "9\n4\nword\ntrue\n" {
		t.Fatalf("inherited generic: %q", got)
	}
}

func TestInheritedMethodsRejectMissingNamedAndAmbiguousEvidence(t *testing.T) {
	for _, definitions := range []string{
		`impl Child for Box {}`,
		`Named = impl Parent for Box {fn read(self:Self)->i32 {1}};impl Child for Box {}`,
		`impl First for Box {fn read(self:Self)->i32 {1}};impl Second for Box {fn read(self:Self)->i32 {2}};impl Child for Box {}`,
	} {
		source := `interface Parent {fn read(self:Self)->i32}
interface First for Self : Parent {}
interface Second for Self : Parent {}
interface Child for Self : Parent {}
struct Box {}
` + definitions + "\n" + `fn main() {}`
		if _, err := compileSource("invalid_parent.able", []byte(source)); err == nil || (!strings.Contains(err.Error(), "missing method") && !strings.Contains(err.Error(), "ambiguous")) {
			t.Fatalf("invalid inherited evidence: %v", err)
		}
	}
}
