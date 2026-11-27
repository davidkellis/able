package graal

import "testing"

func TestCompoundAssignmentStorageFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_compound_storage_results/main.able", "mismatch\n7\n8\ni64\n20\nrhs\nreceiver\nfield\n7\n")
}

func TestCompoundAssignmentReturnsStorageResult(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"local", `fn run()->void{
 x:u8:=7_u8;read:=fn()->u8{x}
 do{x+=1_i64} rescue{case _:MatchError=>print("mismatch")}
 print(read());print(x+=1_u8);print(read())
}`, "mismatch\n7\n8\n8\n"},
		{"parameter", `fn update(x:u8)->void{
 do{x+=1_i64} rescue{case _:MatchError=>print("mismatch")};print(x)
}
fn run()->void{update(7_u8)}`, "mismatch\n7\n"},
		{"global", `x:u8:=7_u8
fn update()->void{x+=1_i64}
fn run()->void{do{update()} rescue{case _:MatchError=>print("mismatch")};print(x)}`, "mismatch\n7\n"},
		{"field", `struct Box{value:u8};box:=Box{value:7_u8}
fn address()->Box{print("address");box}
fn rhs()->i64{print("rhs");1_i64}
fn run()->void{
 do{address().value+=rhs()} rescue{case _:MatchError=>print("mismatch")}
 print(box.value);print(box.value+=1_u8)
}`, "rhs\naddress\nmismatch\n7\n8\n"},
		{"nominal", `interface Add Rhs Result{fn add(self:Self,rhs:Rhs)->Result}
struct Box{value:i64}
impl Add i32 i32 for Box{fn add(self:Self,rhs:i32)->i32{rhs}}
fn run()->void{
 box:Box:=Box{value:7_i64}
 do{box+=13_i32} rescue{case _:MatchError=>print("mismatch")};print(box.value)
}`, "mismatch\n7\n"},
		{"converted", `fn run()->void{value:i64:=7_i64;print((value+=13_i32) match{case _:i64=>"i64",case _=>"other"});print(value)}`, "i64\n20\n"},
		{"prefix", `fn event(n:i64)->i64{print(n);n}
fn add(a:i64,b:i64,c:i64)->i64{a+b+c}
fn run()->void{x:u8:=7_u8;print(add(event(1_i64),do{x+=1_i64} rescue{case _:MatchError=>event(2_i64)},event(3_i64)));print(x)}`, "1\n2\n3\n6\n7\n"},
		{"overflow", `fn run()->void{x:u8:=255_u8;do{(x+=1_u8) or{err=>print("bad handler")}}rescue{case _:Error=>print("overflow")};print(x)}`, "overflow\n255\n"},
		{"raised", `struct Fault{code:i64}
impl Error for Fault{fn message(self:Self)->String{"fault"};fn cause(self:Self)->?Error{nil}}
failure:=Fault{code:17_i64}
fn rhs()->i64{raise failure}
fn run()->void{
 x:i64:=7_i64
 do{(x+=rhs()) or{err=>print("bad handler")}}rescue{case e:Fault=>{e.code=19_i64;print(e.message())}}
 print(x);print(failure.code)
}`, "fault\n7\n19\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := checkedAssignmentProgram("compound_"+test.name, test.source)
			if got := runJar(t, graalJava(t), compileJar(t, "compound_result_"+test.name+".able", source)); got != test.want {
				t.Fatalf("compound assignment: %q, want %q", got, test.want)
			}
		})
	}
}
