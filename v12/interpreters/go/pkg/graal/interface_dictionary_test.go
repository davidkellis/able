package graal

import "testing"

func TestInterfaceViewsCaptureSlotsAndPreserveNominalAliases(t *testing.T) {
	source := `interface Left for T {fn tag(self:Self)->String;fn answer(self:Self)->String {self.tag()}}
interface Right for T {fn tag(self:Self)->String;fn answer(self:Self)->String {self.tag()}}
struct Cell {text:String}
impl Left for Cell {fn tag(self:Self)->String {"left:"+self.text}}
impl Right for Cell {fn tag(self:Self)->String {"right:"+self.text}}
fn main() {
  cell:=Cell {text:"one"}
  left:Left:=cell
  right:Right:=cell
  print(left.answer());print(right.answer())
  cell.text="two"
  print(left.answer());print(right.answer())
  print(left match {case item:Cell=>item.text,case _=>"wrong"})
}`
	want := "left:one\nright:one\nleft:two\nright:two\ntwo\n"
	if got := runJar(t, graalJava(t), compileJar(t, "captured_slots.able", source)); got != want {
		t.Fatalf("captured dictionaries: %q", got)
	}
}

func TestInterfaceDependentBaseBelongsToConcreteDictionary(t *testing.T) {
	source := `interface Compare R for S {fn same(self:Self,other:R)->bool;fn different(self:Self,other:R)->bool {!self.same(other)}}
interface Complete for T : Compare T {fn label(self:Self)->String}
impl Complete for bool {
  fn same(self:Self,other:Self)->bool {self==other}
  fn label(self:Self)->String {"boolean"}
}
fn check(value:Compare bool)->bool {value.different(true)}
fn main() {print(check(false));label:Complete:=true;print(label.label())}`
	if got := runJar(t, graalJava(t), compileJar(t, "dependent_interface_base.able", source)); got != "true\nboolean\n" {
		t.Fatalf("dependent base dictionary: %q", got)
	}
}

func TestInterfaceTypedPatternDistinguishesPrimitiveWidthsAndChar(t *testing.T) {
	source := `interface Value for T {fn text(self:Self)->String}
impl Value for i32 {fn text(self:Self)->String {"integer"}}
impl Value for char {fn text(self:Self)->String {"char"}}
fn kind(value:Value)->String {value match {case c:char=>"char",case n:i32=>"i32",case _=>"wrong"}}
fn main() {print(kind('a'));print(kind(97))}`
	if got := runJar(t, graalJava(t), compileJar(t, "interface_type_identity.able", source)); got != "char\ni32\n" {
		t.Fatalf("view type identity: %q", got)
	}
}
