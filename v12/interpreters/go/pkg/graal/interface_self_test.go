package graal

import (
	"strings"
	"testing"
)

func TestInterfaceSelfVariableAndStaticFactory(t *testing.T) {
	source := `interface Show for T {fn text(self:T)->String}
interface Default for T {fn make()->Self}
struct Item {n:i64}
impl Show for Item {fn text(self:Self)->String {"item"}}
impl Default for Item {fn make()->Item {Item {n:7}}}
fn create<T:Default>()->T {T.make()}
fn show(x:Show)->String {x.text()}
fn main() {item:=Item.make(); print(item.n); print(show(item)); print(create<Item>().n)}`
	if got := runJar(t, graalJava(t), compileJar(t, "interface_self_variable.able", source)); got != "7\nitem\n7\n" {
		t.Fatalf("interface binder/static call: %q", got)
	}
}

func TestInterfaceRecursiveSelfInConcreteMethods(t *testing.T) {
	source := `struct Pair T {value:T}
interface Copy for T {fn copy(self:Self,other:?Self)->Pair Self}
struct Item {n:i64}
impl Copy for Item {fn copy(self:Self,other:?Item)->Pair Item {Pair Item {value:self}}}
fn main() {item:=Item {n:9}; print(item.copy(nil).value.n)}`
	if got := runJar(t, graalJava(t), compileJar(t, "interface_recursive_self.able", source)); got != "9\n" {
		t.Fatalf("recursive Self: %q", got)
	}
}

func TestInterfaceSelfDependentMethodRejectsErasedCall(t *testing.T) {
	source := `interface Same for T {fn same(self:Self,other:Self)->bool}
struct Item {}
impl Same for Item {fn same(self:Self,other:Item)->bool {true}}
fn erased(value:Same)->bool {value.same(value)}
fn main() {}`
	_, err := compileSource("interface_unsafe_call.able", []byte(source))
	if err == nil || !strings.Contains(err.Error(), "requires a concrete receiver") {
		t.Fatalf("unsafe interface call: %v", err)
	}
}
