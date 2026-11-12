package graal

import "testing"

func TestPrimitiveInterfaceViewsKeepNativePayloadAndSelf(t *testing.T) {
	source := `interface Duplicate for T {
  fn twice(self:Self)->Self
  fn label(self:Self)->String
  fn touch(self:Self)->void
}
impl Duplicate for i64 {
  fn twice(self:Self)->Self {self*2}
  fn label(self:Self)->String {"number"}
  fn touch(self:Self)->void {print(self)}
}
impl Duplicate for String {
  fn twice(self:Self)->Self {self+self}
  fn label(self:Self)->String {self}
  fn touch(self:Self)->void {print(self)}
}
impl Duplicate for bool {
  fn twice(self:Self)->Self {!self}
  fn label(self:Self)->String {if self {"yes"} else {"no"}}
  fn touch(self:Self)->void {print(self)}
}
fn render(value:Duplicate)->String {value.twice().label()}
fn duplicate<T:Duplicate>(value:T)->T {value.twice()}
fn main() {
  print(render(3_i64));print(render("ab"));print(render(true))
  print(duplicate(3_i64));print(duplicate("x"));print(duplicate(false))
  value:Duplicate:=7_i64
  value.touch()
  casted:=false as Duplicate
  print(casted.label())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "primitive_interfaces.able", source)); got != "number\nabab\nno\n6\nxx\ntrue\n7\nno\n" {
		t.Fatalf("primitive interface views: %q", got)
	}
}

func TestPrimitiveStaticInterfaceFactory(t *testing.T) {
	source := `interface Default for T {fn make()->Self}
impl Default for i64 {fn make()->i64 {7_i64}}
impl Default for bool {fn make()->bool {true}}
fn make<T:Default>()->T {T.make()}
fn main() {print(i64.make());print(make<bool>())}`
	if got := runJar(t, graalJava(t), compileJar(t, "primitive_static.able", source)); got != "7\ntrue\n" {
		t.Fatalf("primitive static methods: %q", got)
	}
}
