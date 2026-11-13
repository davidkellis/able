package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConcreteSelfMethodsParticipateInCallablePool(t *testing.T) {
	source := `interface Eq {fn eq(self:Self,other:Self)->bool}
struct Item {value:i32}
impl Eq for Item {fn eq(self:Self,other:Self)->bool {self.value==other.value}}
fn main() {
 a:=Item {value:7};b:=Item {value:9}
 print(a==a);print(a!=b);print(a.eq(b))
 compare:=a.eq;print(compare(a));print(compare(b))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "concrete_self_pool.able", source)); got != "true\ntrue\nfalse\ntrue\nfalse\n" {
		t.Fatalf("concrete static-only callable: %q", got)
	}
}

func TestConcreteDefaultReceiverFixtures(t *testing.T) {
	for name, want := range map[string]string{
		"10_09_interface_named_impl_inherent": "inherent-9\n",
		"10_01_interface_defaults_composites": "tag:core\ncore\ntag:core\ncore\nhello\nhello\n",
	} {
		t.Run(name, func(t *testing.T) {
			entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", name, "main.able")
			body, err := compileFile(entry)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "defaults.jar")
			if err := os.WriteFile(path, body, 0600); err != nil {
				t.Fatal(err)
			}
			if got := runJar(t, graalJava(t), path); got != want {
				t.Fatalf("concrete default: %q", got)
			}
		})
	}
}

func TestQualifiedInterfaceCallsDefaultsSelfAndCallables(t *testing.T) {
	source := `interface Left {
 fn name(self:Self)->String
 fn describe(self:Self)->String {"left:"+self.name()}
 fn copy(self:Self)->Self {self}
 fn label<T>(self:Self,value:T)->String {self.name()}
 fn choose<T>(self:Self,other:Self,value:T)->Self
}
interface Right {fn name(self:Self)->String;fn describe(self:Self)->String {"right:"+self.name()}}
struct Item {value:i32}
impl Left for Item {
 fn name(self:Self)->String {"L"}
 fn choose<T>(self:Self,other:Self,value:T)->Self {other}
}
impl Right for Item {fn name(self:Self)->String {"R"}}
fn concrete<T:Left>(value:T)->String {Left.describe(value)}
fn main() {
 item:=Item {value:7}
 print(Left.describe(item));print(Right.describe(item));print(Left.copy(item).value)
 print(Left.label(item,false));print(Left.choose(item,Item {value:9},false).value)
 describe:Item->String:=Right.describe;print(describe(item));print(item |> Left.describe)
 view:Left:=item;print(Left.describe(view));print(Left.copy(view).name());print(Left.label(view,1))
 label:(Left,bool)->String:=Left.label;print(label(view,false))
 copied:Left->Left:=Left.copy;print(copied(view).name());print(concrete(item))
}`
	want := "left:L\nright:R\n7\nL\n9\nright:R\nleft:L\nleft:L\nL\nL\nL\nL\nleft:L\n"
	if got := runJar(t, graalJava(t), compileJar(t, "qualified_interfaces.able", source)); got != want {
		t.Fatalf("qualified dispatch: %q", got)
	}
}

func TestQualifiedInterfaceCallsRejectErasedStaticSelf(t *testing.T) {
	for _, call := range []string{"Choice.choose(value,value)", "Choice.choose"} {
		source := `interface Choice {fn choose(self:Self,other:Self)->Self}
struct Item {}
impl Choice for Item {fn choose(self:Self,other:Self)->Self {other}}
fn erased(value:Choice) {target:(Choice,Choice)->Choice:=` + call + `}
fn main() {}`
		if _, err := compileSource("qualified_unsafe.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "requires a concrete receiver") {
			t.Fatalf("erased qualified Self: %v", err)
		}
	}
}

func TestQualifiedStaticSelfDefaultOnInterfaceCarrier(t *testing.T) {
	source := `interface Name {fn name(self:Self)->String}
interface Choice {fn pick(self:Self,other:Self)->Self {other}}
struct Item {text:String}
impl Name for Item {fn name(self:Self)->String {self.text}}
impl Choice for Name {}
fn main() {
 a:Name:=Item {text:"a"};b:Name:=Item {text:"b"}
 print(Choice.pick(a,b).name())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "interface_carrier_self.able", source)); got != "b\n" {
		t.Fatalf("concrete interface carrier default: %q", got)
	}
}

func TestPartialEqualityUsesCapturedSafeSlot(t *testing.T) {
	source := `interface PartialEq Rhs {fn eq(self:Self,other:Rhs)->bool}
struct Item {text:String}
impl PartialEq String for Item {fn eq(self:Self,other:String)->bool {self.text==other}}
fn main() {
 item:=Item {text:"kept"};print(item=="kept");print(item!="other")
 value:PartialEq String:=item;print(value=="kept");print(value=="other")
}`
	if got := runJar(t, graalJava(t), compileJar(t, "partial_equality.able", source)); got != "true\ntrue\ntrue\nfalse\n" {
		t.Fatalf("partial equality: %q", got)
	}
	// A singleton compares without an implementation (spec 14.1.5), so the
	// struct needs a field for a free function to be the only candidate.
	source = `struct Item {v:i64}
fn eq(left:Item,right:Item)->bool {true}
fn main() {print(Item {v:1}==Item {v:1})}`
	if _, err := compileSource("equality_free_function.able", []byte(source)); err == nil {
		t.Fatal("free function supplied an operator implementation")
	}
}

func TestInterfaceCallPathsFixture(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "10_25_interface_call_paths", "main.able")
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "calls.jar")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	want := "left:L\nR\n7\nL\n9\nR\nleft:L\nleft:L\nL\nL\nleft:L\ntrue\nfalse\ninherent\na\nb\na:tag\nb:tag\na\nb:tag\na\nb\na\na\n"
	if got := runJar(t, graalJava(t), path); got != want {
		t.Fatalf("interface call paths: %q", got)
	}
}
