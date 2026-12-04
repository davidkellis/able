package graal

import "testing"

func TestArrayForUsesSelectedSourceIterator(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/08_18_array_iteration_protocol/main.able", "1\n9\n3\n1\n1\n2\n3\n6\n1\n1\n4\n5\n1\n1\n4\n1\n1\n1\n2\n1\n1\n1\n2\nbody\n1\n1\n2\nnil\nvoid\nfalse\ntrue\nelement\n")
}
func TestArrayForRetainsNativeLiveIteratorFallback(t *testing.T) {
	source := `fn main()->void {a:=[1,2];for value in a {print(value);if value==1 {a.push(3)}}}`
	runScopedSource(t, source, "1\n2\n3\n", false)
}
func TestArrayForSourceIteratorClosesOnPatternMismatch(t *testing.T) {
	source := `import able.collections.array.*
 import able.core.iteration.{Iterator,Iterable,IteratorEnd}
 closed:=0
 struct Cursor {index:i32}
 impl Iterator (Array i64) for Cursor {
  fn next(self:Self)->(Array i64)|IteratorEnd {
   self.index+=1
   if self.index==1 {return [1_i64]}
   if self.index==2 {return [2_i64,3_i64]}
   IteratorEnd
  }
  fn close(self:Self)->void {closed+=1}
 }
 impl Iterable (Array i64) for Array (Array i64) {
  fn iterator(self:Self)->(Iterator (Array i64)) {Cursor {index:0}}
 }
 fn main()->void {
  values:Array(Array i64):=[[99_i64]];sum:=0_i64
  result:=do {for [only] in values {sum+=only}} rescue {case err:Error=>err}
  print(sum);print(result match {case _:Error=>true,case _=>false});print(closed)
 }`
	runScopedSource(t, source, "1\ntrue\n1\n", false)
}

func TestArrayForPreservesElementCarriers(t *testing.T) {
	for _, item := range []struct{ name, typ, values, want string }{
		{"integer", "i64", "1_i64,2_i64", "1\n2\n"},
		{"bool", "bool", "false,true", "false\ntrue\n"},
		{"nil", "nil", "nil", "nil\n"},
		{"void", "void", "void", "void\n"},
		{"option", "?bool", "nil,false,true", "nil\nfalse\ntrue\n"},
		{"union", "bool|Issue", `false,Issue{details:"element"}`, "false\nelement\n"},
		{"nullable_union", "nil|bool|Issue", `nil,false,Issue{details:"element"}`, "nil\nfalse\nelement\n"},
		{"void_union", "nil|void|bool|Issue", `nil,void,false,true,Issue{details:"element"}`, "nil\nvoid\nfalse\ntrue\nelement\n"},
	} {
		t.Run(item.name, func(t *testing.T) {
			source := `import able.collections.array.*
struct Issue{details:String}
impl Error for Issue{fn message(self:Self)->String{self.details};fn cause(self:Self)->?Error{nil}}
fn main()->void{values:Array(` + item.typ + `):=[` + item.values + `];for value in values{print(value)}}`
			runScopedSource(t, source, item.want, false)
		})
	}
}
