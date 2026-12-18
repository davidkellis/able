package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnionImplementationCapturesCarrierAndConcreteIdentity(t *testing.T) {
	source := `
interface Tag {
 fn tag(self:Self)->String
 fn flip(self:Self)->Self
 fn again(self:Self)->Self {self.flip()}
 fn echo<T>(self:Self,value:T)->T {value}
}
struct Alpha {}
struct Beta {}
impl Tag for Alpha | Beta {
 fn tag(self:Self)->String {self match {case Alpha=>"alpha",case Beta=>"beta"}}
 fn flip(self:Self)->Self {self match {case Alpha=>Beta {},case Beta=>Alpha {}}}
}
fn inspect(value:Tag)->String {value match {case _:Alpha=>"A",case _:Beta=>"B",case _=>"bad"}}
fn main() {
 first:Tag:=Alpha {};second:Tag:=Beta {}
 print(first.tag());print(second.tag());print(inspect(first));print(inspect(second))
 changed:=first.flip();print(changed.tag());print(inspect(changed))
 print(first.again().tag());print(Alpha {}.flip().tag());print(Alpha {}.again().tag())
 bound:=Alpha {}.flip;print(bound().tag())
 print(first.echo("captured"));print(Alpha {}.echo(17))
}`
	want := "alpha\nbeta\nA\nB\nbeta\nB\nbeta\nbeta\nbeta\nbeta\ncaptured\n17\n"
	if got := runJar(t, graalJava(t), compileJar(t, "union_interface_identity.able", source)); got != want {
		t.Fatalf("union interface payload and carrier: %q", got)
	}
}

func TestUnionImplementationSpecificity(t *testing.T) {
	source := `
interface Tag {fn tag(self:Self)->String}
struct Alpha {}
struct Beta {}
struct Gamma {}
impl Tag for Alpha | Beta | Gamma {fn tag(self:Self)->String {"wide"}}
impl Tag for Alpha | Beta {fn tag(self:Self)->String {"subset"}}
impl Tag for Alpha {fn tag(self:Self)->String {"exact"}}
fn main() {
 a:Tag:=Alpha {};b:Tag:=Beta {};c:Tag:=Gamma {}
 print(a.tag());print(b.tag());print(c.tag())
 print(Alpha {}.tag());print(Beta {}.tag());print(Gamma {}.tag())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "union_interface_specificity.able", source)); got != "exact\nsubset\nwide\nexact\nsubset\nwide\n" {
		t.Fatalf("union specificity: %q", got)
	}
}

func TestUnionImplementationIncomparableTargetsAreAmbiguous(t *testing.T) {
	source := `interface Tag {fn tag(self:Self)->String}
struct Alpha {}
struct Beta {}
struct Gamma {}
impl Tag for Alpha | Beta {fn tag(self:Self)->String {"left"}}
impl Tag for Alpha | Gamma {fn tag(self:Self)->String {"right"}}
fn consume(value:Tag) {}
fn main() {consume(Alpha {})}`
	if _, err := compileSource("union_interface_ambiguous.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatal("accepted an ambiguous union implementation")
	}
}

func TestUnionImplementationInterfaceMembersAndPrimitiveIdentity(t *testing.T) {
	source := `
interface Label {fn label(self:Self)->String}
interface Name {fn name(self:Self)->String}
struct Item {value:String}
impl Name for Item {fn name(self:Self)->String {self.value}}
impl Label for Name | i32 {fn label(self:Self)->String {self match {case named:Name=>named.name(),case _:i32=>"number"}}}
struct Problem {code:i32}
impl Error for Problem {fn message(self:Self)->String {"problem"};fn cause(self:Self)->?Error {nil}}
interface Detail {fn detail(self:Self)->String}
impl Detail for Error | String {fn detail(self:Self)->String {self match {case err:Error=>err.message(),case s:String=>s}}}
fn main() {
 named:Name:=Item {value:"item"};value:Label:=named;number:Label:=9
 print(value.label());print(number.label())
 value match {case item:Item=>print(item.value),case _=>print("bad")}
 number match {case n:i32=>print(n),case _=>print("bad")}
 error:Error:=Problem {code:17};failed:Detail:=error;text:Detail:="text"
 print(failed.detail());print(text.detail())
 failed match {case problem:Problem=>print(problem.code),case _=>print("bad")}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "union_interface_members.able", source)); got != "item\nnumber\nitem\n9\nproblem\ntext\n17\n" {
		t.Fatalf("union interface members: %q", got)
	}
}

func TestUnionImplementationGenericTargetAndCapturedScope(t *testing.T) {
	source := `interface Get T {fn get(self:Self)->T}
struct Box T {value:T}
struct Other T {value:T}
impl Get T for (Box T) | (Other T) {fn get(self:Self)->T {self match {case Box {value}=>value,case Other {value}=>value}}}
fn main() {first:Get i32:=Box i32 {value:7};second:Get i32:=Other i32 {value:9};print(first.get());print(second.get());print(Other String {value:"generic"}.get())}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_union_target.able", source)); got != "7\n9\ngeneric\n" {
		t.Fatalf("generic union target: %q", got)
	}
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: union_views\n",
		"defs.able": `package defs
interface View {fn name(self:Self)->String;fn copy(self:Self)->Self {self}}
struct Left {}
struct Right {}`,
		"main.able": `package main
import union_views.a.{make::a}
import union_views.b.{make::b}
fn main() {x:=a();y:=b();print(x.copy().name());print(y.copy().name())}`,
	}
	for _, name := range []string{"a", "b"} {
		files[name+".able"] = "package " + name + "\n" + `import union_views.defs.{View,Left,Right}
private impl View for Left | Right {fn name(self:Self)->String {"` + name + `"}}
fn make()->View {Left {}}`
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	jar, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "private_union_views.jar")
	if err := os.WriteFile(path, jar, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "a\nb\n" {
		t.Fatalf("private union dictionary capture: %q", got)
	}
	if err := os.WriteFile(filepath.Join(root, "main.able"), []byte(`package main
import union_views.a.{make}
import union_views.defs.{View,Left}
fn consume(value:View) {}
fn main() {consume(Left {})}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := compileFile(filepath.Join(root, "main.able")); err == nil {
		t.Fatal("private union implementation escaped its defining scope")
	}
}

func TestUnionImplementationStaticSelfArgumentsUseDeclaredCarrier(t *testing.T) {
	source := `interface Combine {fn choose(self:Self,other:Self)->Self}
struct Alpha {}
struct Beta {}
impl Combine for Alpha | Beta {fn choose(self:Self,other:Self)->Self {other}}
fn main() {value:=Alpha {}.choose(Beta {});print(value match {case Alpha=>"bad",case Beta=>"beta"})}`
	if got := runJar(t, graalJava(t), compileJar(t, "union_static_self.able", source)); got != "beta\n" {
		t.Fatalf("union Self argument: %q", got)
	}
	source = strings.Replace(source, "fn main()", "fn unsafe(value:Combine) {value.choose(value)}\nfn main()", 1)
	if _, err := compileSource("union_static_self_unsafe.able", []byte(source)); err == nil {
		t.Fatal("erased a static-only union Self argument")
	}
}

func TestUnionCarriersFollowCompilationAndMethodRegistration(t *testing.T) {
	resetCompileState()
	defer resetCompileState()
	value := stringType()
	direct := implementationCarrierLayout(value, nil)
	register := func(name string) *structLayout {
		union := &unionLayout{className: name, variants: []valType{value, boolType()}}
		allUnions[name] = union
		return implementationCarrierLayout(unionType(union), nil)
	}
	z, a := register("Z"), register("A")
	if got := implementationLayoutsWithCarrier(value, direct); len(got) != 1 || got[0] != direct {
		t.Fatalf("unexpected carriers before methods were attached: %v", got)
	}
	z.methodImpls = []boundMethod{{}}
	a.methodImpls = []boundMethod{{}}
	if again := implementationCarrierLayout(unionType(allUnions["Z"]), nil); again != z {
		t.Fatal("union carrier was recreated")
	}
	got := implementationLayoutsWithCarrier(value, direct)
	if len(got) != 3 || got[0] != direct || got[1] != a || got[2] != z {
		t.Fatalf("want direct carrier followed by A and Z, got %v", got)
	}
	resetCompileState()
	if len(unionImplLayouts) != 0 {
		t.Fatal("union carriers survived compilation reset")
	}
}
