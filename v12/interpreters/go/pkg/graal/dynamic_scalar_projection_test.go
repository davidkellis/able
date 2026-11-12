package graal

import "testing"

func TestDynamicNativeScalarArgumentsUseSemanticParameterTypes(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("arguments.scalar_projection")!
 p.def("fn text(value:?String)->String {value or {\"nil\"}};fn flag(value:?bool)->bool {value or {false}};fn integer(value:?i64)->i64 {value or {0_i64}};fn small(value:?u8)->u8 {value or {0_u8}};fn real(value:?f64)->f64 {value or {0.0_f64}};fn wide(value:?u128)->u128 {value or {0_u128}};fn character(value:?char)->char {value or {'x'}};fn unit(value:?void)->void {value};fn result(value:!String)->String {value or {err=>err.message()}}")!
 dynimport arguments.scalar_projection.{text,flag,integer,small,real,wide,character,unit,result}
 s:="text";b:=true;i:=7_i8;u:=255_u8;f:=1.5_f32;w:=18446744073709551616_u128;c:='q'
 print(text(s));print(flag(b));print(integer(i));print(small(u));print(real(f));print(wide(w));print(character(c))
 print(text(nil));print(unit(void));print(result(s))
 n:=7_i64;do {small(n)} rescue {case _:Error=>print("no narrowing")}
 do {integer(c)} rescue {case _:Error=>print("char distinct")}
}`
	want := "text\ntrue\n7\n255\n1.5\n18446744073709551616\nq\nnil\nvoid\ntext\nno narrowing\nchar distinct\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_scalar_projection.able", source)); got != want {
		t.Fatalf("native scalar projections: %q, want %q", got, want)
	}
}

func TestDynamicDirectOrHandlesReturnedOutcomesOnly(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("arguments.returned_outcomes")!
 p.def("struct Missing;impl Error for Missing {fn message(self:Self)->String{\"missing\"};fn cause(self:Self)->?Error{nil}};fn error()->!i64 {Missing};fn absent()->?i64 {nil};fn present()->?i64 {7_i64};fn fail()->i64 {raise Missing}")!
 dynimport arguments.returned_outcomes.{error,absent,present,fail}
 print(error() or {err=>err.message()});print(absent() or {11_i64});print(present() or {99_i64})
 do {print(fail() or {99_i64})} rescue {case err:Error=>print("raised:"+err.message())}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_direct_or.able", source)); got != "missing\n11\n7\nraised:missing\n" {
		t.Fatalf("direct returned outcomes: %q", got)
	}
}

func TestDynamicDirectOrPreservesRequiredFutureHandles(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.kernel.{Channel}
fn main(){
 gate:Channel i32:=Channel.new(0)
 p:=dyn.def_package("arguments.returned_handle")!
 p.def("fn same(task:Future i64)->?Future i64 {task}")!
 dynimport arguments.returned_handle.{same}
 task:Future i64:=spawn {gate.receive();7_i64}
 handle:Future i64:=same(task) or {err=>raise err}
 print(handle.status() match {case Pending=>"pending",case _=>"wrong"})
 gate.send(1);print(handle.value() or {err=>raise err})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_direct_handle_or.able", source)); got != "pending\n7\n" {
		t.Fatalf("direct outcome Future handle: %q", got)
	}
}
