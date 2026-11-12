package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImplementationSpecificityExistingFixture(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "10_02_impl_specificity_named_overrides", "main.able")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "array<i32>\narray<T>\nalpha+beta\nalpha\nnarrow\nwide\npair<T,i32>\ncrate\narray\n42\n0\n7\n1\n10\n"
	if got := runJar(t, graalJava(t), compileJar(t, "implementation_specificity.able", string(source))); got != want {
		t.Fatalf("implementation specificity: %q", got)
	}
}

func TestImplementationSpecificityMembersViewsAndGenericDefaults(t *testing.T) {
	source := `interface Alpha {fn alpha(self:Self)->bool}
interface Beta for Self : Alpha {fn beta(self:Self)->bool}
interface Label {fn label(self:Self)->String;fn relay<U>(self:Self,value:U)->String {self.label()}}
struct Item {}
impl Alpha for Item {fn alpha(self:Self)->bool {true}}
impl Beta for Item {fn beta(self:Self)->bool {true}}
impl<T:Alpha> Label for T {fn label(self:Self)->String {"alpha"}}
impl<T:Beta> Label for T {fn label(self:Self)->String {"beta"}}
struct Box T {value:T}
impl<T> Label for Box T {fn label(self:Self)->String {"generic"}}
impl Label for Box i32 {fn label(self:Self)->String {"concrete"}}
fn constrained<T:Label>(value:T)->String {value.relay(false)}
fn main() {
 item:=Item {};print(item.label());print(item.relay(1));print(constrained(item))
 view:Label:=item;print(view.label());print(view.relay(false));print(constrained(view))
 box:=Box i32 {value:3};print(box.label());print(box.relay(false));print(constrained(box))
 boxed:Label:=box;print(boxed.label());print(boxed.relay(false))
 other:Label:=Box String {value:"text"};print(other.relay(false))
}`
	want := strings.Repeat("beta\n", 6) + strings.Repeat("concrete\n", 5) + "generic\n"
	if got := runJar(t, graalJava(t), compileJar(t, "implementation_views.able", source)); got != want {
		t.Fatalf("member and captured generic dictionary selection: %q", got)
	}
	source = strings.Replace(source, "impl<T:Beta> Label", "type View = Label\nimpl<T:Beta> View", 1)
	if got := runJar(t, graalJava(t), compileJar(t, "implementation_alias_views.able", source)); got != want {
		t.Fatalf("aliased implementation changed a captured dictionary: %q", got)
	}
}

func TestImplementationSpecificityProtocolAndExplicitGenericMethod(t *testing.T) {
	source := `interface Add Rhs Result {fn add(self:Self,other:Rhs)->Result}
interface Format {fn format<U>(self:Self,value:U)->String}
struct Box T {value:T}
impl<T> Add (Box T) (Box T) for Box T {fn add(self:Self,other:Self)->Self {self}}
impl Add (Box i32) (Box i32) for Box i32 {fn add(self:Self,other:Self)->Self {other}}
impl<T> Format for Box T {fn format<U>(self:Self,value:U)->String {"generic"}}
impl Format for Box i32 {fn format<U>(self:Self,value:U)->String {"concrete"}}
fn main() {
 left:=Box i32 {value:2};right:=Box i32 {value:7}
 print((left+right).value);print(left.format(false))
 view:Format:=left;print(view.format(false))
 print(Box String {value:"text"}.format(2))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "implementation_generic_methods.able", source)); got != "7\nconcrete\nconcrete\ngeneric\n" {
		t.Fatalf("generic method selection: %q", got)
	}
}

func TestImplementationSpecificityIncomparableConstraintsStayAmbiguous(t *testing.T) {
	prefix := `interface Alpha {fn alpha(self:Self)->bool}
interface Beta {fn beta(self:Self)->bool}
interface Label {fn label(self:Self)->String}
struct Item {}
impl Alpha for Item {fn alpha(self:Self)->bool {true}}
impl Beta for Item {fn beta(self:Self)->bool {true}}
impl<T:Alpha> Label for T {fn label(self:Self)->String {"alpha"}}
impl<T:Beta> Label for T {fn label(self:Self)->String {"beta"}}
`
	for name, body := range map[string]string{
		"member": "print(Item {}.label())",
		"view":   "view:Label:=Item {}",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := compileSource(name+".able", []byte(prefix+"fn main() {"+body+"}")); err == nil || !strings.Contains(err.Error(), "ambiguous") || !strings.Contains(err.Error(), "candidates:") || !strings.Contains(err.Error(), "named implementation") {
				t.Fatalf("incomparable implementations: %v", err)
			}
		})
	}
}

func TestImplementationSpecificityRepeatedVariables(t *testing.T) {
	source := `interface Label {fn label(self:Self)->String}
struct Pair A B {left:A,right:B}
impl<A,B> Label for Pair A B {fn label(self:Self)->String {"general"}}
impl<T> Label for Pair T T {fn label(self:Self)->String {"same"}}
fn main() {print(Pair {left:1,right:2}.label());print(Pair {left:1,right:false}.label())
view:Label:=Pair {left:1,right:2};print(view.label())}`
	if got := runJar(t, graalJava(t), compileJar(t, "implementation_repeated_parameters.able", source)); got != "same\ngeneral\nsame\n" {
		t.Fatalf("correlated implementation arguments: %q", got)
	}
}

func TestImplementationSpecificityPartiallyAppliedGenericMethods(t *testing.T) {
	source := `interface Format A for F _ {fn format<U>(self:F A,value:U)->String}
struct Pair A B {left:A,right:B}
impl<K,V> Format V for Pair K {fn format<U>(self:Self,value:U)->String {"general"}}
impl<V> Format V for Pair String {fn format<U>(self:Self,value:U)->String {"string"}}
fn main() {print(Pair {left:"text",right:2}.format(false));print(Pair {left:1,right:2}.format(false))}`
	if got := runJar(t, graalJava(t), compileJar(t, "implementation_partial_constructor.able", source)); got != "string\ngeneral\n" {
		t.Fatalf("partially applied constructor method: %q", got)
	}
	// Renaming impl parameters must not capture the interface's A binder.
	source = strings.Replace(source, "impl<K,V> Format V for Pair K {fn format<U>(self:Self", "impl<A,B> Format B for Pair A {fn format<U>(self:Pair A B", 1)
	if got := runJar(t, graalJava(t), compileJar(t, "implementation_constructor_shadow.able", source)); got != "string\ngeneral\n" {
		t.Fatalf("implementation parameter scope: %q", got)
	}
}

func TestImplementationSpecificityKeepsImportedCapturedDictionaries(t *testing.T) {
	entry := interfaceScopeProgram(t, false, `import views.a.{make::a}
import views.b.{make::b}
fn main() {x:=a();y:=b();print(x.render());print(y.render());print(x.label(false));print(y.label(false))}`)
	jar, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "captured_conflicts.jar")
	if err := os.WriteFile(path, jar, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "a:kept\nb:kept\na:kept\nb:kept\n" {
		t.Fatalf("imported implementations changed a captured dictionary: %q", got)
	}
}

func TestImplementationSpecificityMixedArgumentsAreIncomparable(t *testing.T) {
	source := `interface Label {fn label(self:Self)->String}
struct Pair A B {left:A,right:B}
impl<T> Label for Pair T i32 {fn label(self:Self)->String {"right"}}
impl<T> Label for Pair i32 T {fn label(self:Self)->String {"left"}}
fn main() {print(Pair {left:1,right:2}.label())}`
	if _, err := compileSource("incomparable_arguments.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("incomparable generic targets: %v", err)
	}
}

func TestImplementationSpecificityListsEveryAmbiguousDeclaration(t *testing.T) {
	source := `interface A {fn a(self:Self)->bool}
interface B {fn b(self:Self)->bool}
interface C {fn c(self:Self)->bool}
interface Label {fn label(self:Self)->String}
struct Item {}
impl A for Item {fn a(self:Self)->bool {true}}
impl B for Item {fn b(self:Self)->bool {true}}
impl C for Item {fn c(self:Self)->bool {true}}
impl<T:A> Label for T {fn label(self:Self)->String {"a"}}
impl<T:B> Label for T {fn label(self:Self)->String {"b"}}
impl<T:C> Label for T {fn label(self:Self)->String {"c"}}
fn main() {print(Item {}.label())}`
	if _, err := compileSource("three_candidates.able", []byte(source)); err == nil || strings.Count(err.Error(), "(impl Label") != 3 {
		t.Fatalf("incomplete ambiguity diagnostic: %v", err)
	}
}
