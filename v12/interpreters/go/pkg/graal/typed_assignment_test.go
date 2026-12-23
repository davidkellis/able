package graal

import "testing"

func TestTypedAssignmentRuntimeAssertions(t *testing.T) {
	source := `
union Value = i32 | String
struct Record { value:i32 }
interface Readable { fn read(self:Self)->i32 }
impl Readable for Record {fn read(self:Self)->i32 {self.value}}
fn event(value:Value)->Value {print("rhs");value}
fn main() {
  value:Value:=7
  number:i32:=value
  read:=fn()->i32 {number}
  print(read())
  value="wrong"
  result:=(do {number:i32 = event(value);"matched"} rescue {case _:Error=>"mismatch"})
  print(read())
  value=9
  if number:i32 = event(value) {print(read())} else {print("bad")}
  print(result)
  optional:?i32:=11
  from_optional:i32:=optional
  print(from_optional)
  optional=nil
  if from_optional:i32=optional {print("bad")} else {print("absent")}
  print(from_optional)
  outcome:!i32:=13
  from_outcome:i32:=outcome
  print(from_outcome)
  view:Readable:=Record {value:17}
  record:Record:=view
  print(record.value)
  value=19
  returned:=(fresh:i32:=value)
  print(fresh)
  returned match {case n:i32=>print(n),case _=>print("bad")}
}`
	want := "7\nrhs\n7\nrhs\n9\nmismatch\n11\nabsent\n11\n13\n17\n19\n19\n"
	if got := runJar(t, graalJava(t), compileJar(t, "typed_assignment.able", source)); got != want {
		t.Fatalf("typed assignment output %q, want %q", got, want)
	}
}

func TestFailedTypedDeclarationRemainsUndefinedAcrossCapture(t *testing.T) {
	source := `
union Value = i32 | String
union Mixed = String | bool | u128 | f64 | f32 | i64 | char
fn main() {
  value:Value:="wrong"
  other:Mixed:="wrong"
  print(!(number:i32:=value))
  read:=fn()->i32 {number}
  print(read() rescue {case _:Error=>-1})
  value=23
  number:i32=value
  print(read())
  print(!(fresh:bool:=other))
  print(fresh rescue {case _:Error=>false})
  fresh:bool=true
  print(fresh)
  print(!(wide:u128:=other))
  print(wide rescue {case _:Error=>29_u128})
  wide:u128=31_u128
  print(wide)
  print(!(decimal:f64:=other))
  print(decimal rescue {case _:Error=>37.0})
  decimal:f64=41.0
  print(decimal)
  print(!(single:f32:=other))
  print(single rescue {case _:Error=>43.0_f32})
  single:f32=47.0_f32
  print(single)
  wrong:Mixed:='a'
  print(!(byte:i64:=wrong))
  print(!(code:f64:=wrong))
  wrong=1_i64
  print(!(character:char:=wrong))
}`
	want := "true\n-1\n23\ntrue\nfalse\ntrue\ntrue\n29\n31\ntrue\n37.0\n41.0\ntrue\n43.0\n47.0\ntrue\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "typed_assignment_undefined.able", source)); got != want {
		t.Fatalf("undefined typed binding output %q, want %q", got, want)
	}
}

func TestTypedAssertionRetainsBindingAndArgumentChecks(t *testing.T) {
	for _, source := range []string{
		`fn main() {number:i32:=1;number:String="wrong"}`,
		`fn main() {number:i32:=1;number:i32:=2}`,
		`union Value=i32|String
fn take(value:i32) {} 
fn main() {value:Value:=1;take(value)}`,
	} {
		if _, err := compileSource("typed_assertion_invalid.able", []byte(source)); err == nil {
			t.Fatalf("accepted invalid typed binding or argument: %s", source)
		}
	}
}

func TestTypedDeclarationsCreateFreshCellsOnLoopEntry(t *testing.T) {
	source := `
union Value=i32|String
fn main() {
  callbacks:Array (i32->i32):=[]
  index:=0
  while index < 3 {
    value:Value:=if index==1 {"wrong"} else {index}
    (number:i32:=value) rescue {case _:Error=>0}
    callbacks.push(fn(unused:i32)->i32 {number})
    index=index+1
  }
  print((callbacks[0] or {err=>raise err})(0))
  print((callbacks[1] or {err=>raise err})(0) rescue {case _:Error=>-1})
  print((callbacks[2] or {err=>raise err})(0))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "typed_assignment_loop.able", source)); got != "0\n-1\n2\n" {
		t.Fatalf("typed declaration loop cells: %q", got)
	}
}
