package graal

import "testing"

func TestGenericInterfaceMethodsPreserveConcreteSelfAndParameterScopes(t *testing.T) {
	source := `struct Pair A B {left:A,right:B}
interface Extend <T> for Self {
  fn item(self:Self)->T
  fn pair<U>(self:Self,value:U)->Pair Self U
  fn pass<T>(self:Self,value:T)->T {value}
  fn labelled<U>(self:Self,value:U)->T {self.item()}
}

struct Item {n:i64}
impl Extend String for Item {
  fn item(self:Self)->String {"item"}
  fn pair<V>(self:Self,value:V)->Pair Item V {Pair {left:self,right:value}}
}
impl Extend String for i64 {
  fn item(self:Self)->String {"number"}
  fn pair<V>(self:Self,value:V)->Pair i64 V {Pair {left:self,right:value}}
}
fn through(value:Extend String)->String {value.labelled(3_i64)}
fn pass(value:Extend String)->bool {value.pass(true)}
fn main() {
  item:=Item {n:7}
  print(item.pair("right").left.n);print(item.pair("right").right)
  print(9_i64.pair(false).left);print(9_i64.pair(false).right)
  print(through(item));print(through(9_i64));print(pass(item));print(pass(9_i64))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_interface_self.able", source)); got != "7\nright\n9\nfalse\nitem\nnumber\ntrue\ntrue\n" {
		t.Fatalf("generic interface scopes and Self: %q", got)
	}
}

func TestGenericInterfaceMethodUsesExplicitArgumentsWithoutValueArguments(t *testing.T) {
	source := `interface Name for T {fn name(self:Self)->String}
struct Item {}
impl Name for Item {fn name(self:Self)->String {"item"}}
interface Inspect for T {fn inspect<U:Name>(self:Self)->String {"inspected"}}
impl Inspect for i64 {}
fn main() {
  concrete:=1_i64
  view:Inspect:=concrete
  print(concrete.inspect<Item>())
  print(view.inspect<Item>())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "explicit_generic_interface.able", source)); got != "inspected\ninspected\n" {
		t.Fatalf("explicit generic interface slot: %q", got)
	}
}
