package graal

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestOpenStructPatternExistingRescueFixtures(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/06_01_compiler_rescue/main.able", "rescued boom\n")
	runImplementationEntry(t, "../../../../fixtures/exec/06_01_compiler_ensure_rethrow/main.able",
		"try;rescue;ensure;outer:boom;success;success-ensure;\n")
}

func TestOpenStructPatternSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/05_17_open_interface_struct_patterns/main.able",
		"field\n7\nno field\npayload\n8\nfalse\nchanged\nchanged\nafter\n")
}

func TestOpenStructPatternsUseRuntimeFields(t *testing.T) {
	source := `struct Text {message:String}
struct Number {message:i64}
struct Missing {code:i32}
impl Error for Text {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
impl Error for Number {fn message(self:Self)->String {"number method"};fn cause(self:Self)->?Error {nil}}
impl Error for Missing {fn message(self:Self)->String {"missing"};fn cause(self:Self)->?Error {nil}}
fn read(error:Error)->String {error match {case {message}=>` + "`" + `${message}` + "`" + `,case _=>"no field"}}
fn classify(error:Error)->String {error match {case {message:i32}=>"i32",case {message:i64}=>"i64",case {message:String}=>"text",case _=>"none"}}
fn main(){print(read(Text {message:"field"}));print(read(Number {message:7_i64}));print(read(Missing {code:2}))
 print(classify(Number {message:8_i64}));print(classify(Text {message:"text"}))
 print(do {raise("boom");"bad"} rescue {case {message}=>` + "`" + `${message}` + "`" + `})
}`
	want := "field\n7\nno field\ni64\ntext\nboom\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_struct_fields.able", source)); got != want {
		t.Fatalf("open fields: %q, want %q", got, want)
	}
}

func TestOpenStructPatternsSnapshotGuardAndCapture(t *testing.T) {
	source := `struct Problem {message:String}
impl Error for Problem {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
fn change(problem:Problem)->bool {problem.message="changed";false}
fn read(error:Error,problem:Problem)->String {error match {
 case {message} if change(problem)=>"bad",
 case {message}=>` + "`" + `${message}` + "`" + `,
}}
fn main(){problem:=Problem {message:"before"};print(read(problem,problem))
 callback:()->String:=fn()->String {"missing"}
 (problem as Error) match {case {message}=>callback=fn()->String {` + "`" + `${message}` + "`" + `}}
 problem.message="after";print(callback());print(problem.message)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "open_struct_snapshot.able", source)); got != "changed\nchanged\nafter\n" {
		t.Fatalf("open field snapshot/capture: %q", got)
	}
}

func TestOpenStructPatternsNestedLeavesAndMixedUnion(t *testing.T) {
	source := `struct Packet {value:?(i8|u64)}
struct Alternative {value:String}
impl Error for Packet {fn message(self:Self)->String {"packet"};fn cause(self:Self)->?Error {nil}}
union Choice = Packet | Alternative | Error | bool
fn classify(item:Choice)->String {item match {case {value}=>value match {
 case nil=>"nil",case _:i8=>"small",case _:u64=>"unsigned",case _:String=>"text",case _=>"bad"},case _=>"other"}}
struct Inner {count:i32}
struct Outer {inner:Inner,values:Array i32}
impl Error for Outer {fn message(self:Self)->String {"outer"};fn cause(self:Self)->?Error {nil}}
fn nested(item:Error)->i32 {100+(item match {case {inner:Inner {count},values:Array i32 [head,...]}=>count+head,case _=>0})}
fn main(){print(classify(Packet {value:7_i8}));print(classify(Packet {value:18446744073709551615_u64}));print(classify(Packet {value:nil}))
 print(classify(Alternative {value:"text"}));print(classify(false));print(nested(Outer {inner:Inner {count:2},values:[5]}))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "open_struct_nested.able", source)); got != "small\nunsigned\nnil\ntext\nother\n107\n" {
		t.Fatalf("open nested/mixed patterns: %q", got)
	}
}

func TestOpenStructPatternPrimitiveFormattingAndLiterals(t *testing.T) {
	source := `struct Data {small:i8,big:u64,wide:u128,letter:char,low:f32,high:f64,flag:bool,empty:nil}
impl Error for Data {fn message(self:Self)->String {"data"};fn cause(self:Self)->?Error {nil}}
fn inspect(item:Error)->void {item match {case {small,big,wide,letter,low,high,flag,empty}=>do {
 print(small);print(big);print(wide);print(letter);print(low);print(high);print(flag);print(empty)
 print(if flag {"bad"} else {"false"});print(if empty {"bad"} else {"nil"})
 print(big match {case 18446744073709551615=>"literal",case _=>"bad"})
 print(wide match {case 340282366920938463463374607431768211455=>"wide literal",case _=>"bad"})
 print(letter match {case 'x'=>"char",case _=>"bad"})
}}}
fn main(){inspect(Data {small:-7_i8,big:18446744073709551615_u64,wide:340282366920938463463374607431768211455_u128,letter:'x',low:2.5_f32,high:3.5_f64,flag:false,empty:nil})}`
	want := "-7\n18446744073709551615\n340282366920938463463374607431768211455\nx\n2.5\n3.5\nfalse\nnil\nfalse\nnil\nliteral\nwide literal\nchar\n"
	if got := runJar(t, graalJava(t), compileJar(t, "open_struct_primitives.able", source)); got != want {
		t.Fatalf("open primitive fields: %q", got)
	}
}

func TestOpenStructPatternRetainsCapturedFieldFormatting(t *testing.T) {
	source := `interface Words {fn to_string(self:Self)->String}
impl Words for i64 {fn to_string(self:Self)->String {"custom integer"}}
struct Named {name:String}
impl Words for Named {fn to_string(self:Self)->String {self.name}}
struct Problem {value:Words}
impl Error for Problem {fn message(self:Self)->String {"problem"};fn cause(self:Self)->?Error {nil}}
fn inspect(item:Error)->void {item match {case {value}=>do {
 print(value);print(value match {case 7=>"integer literal",case _=>"other"})
}}}
fn main(){inspect(Problem {value:7_i64});inspect(Problem {value:Named {name:"captured nominal"}})}`
	if got := runJar(t, graalJava(t), compileJar(t, "open_struct_format_dictionary.able", source)); got != "custom integer\ninteger literal\ncaptured nominal\nother\n" {
		t.Fatalf("captured open field formatting: %q", got)
	}
}

func TestOpenStructPatternErrorFromSeparateDynamicCompilation(t *testing.T) {
	compiler := filepath.Join(t.TempDir(), "ablegraal")
	command := exec.Command("go", "build", "-o", compiler, "../../cmd/ablegraal")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	t.Setenv("ABLEGRAAL", compiler)
	source := `fn install()->!i64 {pkg:=dyn.def_package("open.errors")!
 pkg.def("struct Foreign {message:String}\nimpl Error for Foreign {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}\nfn fail(n:i64)->i64 {raise Foreign {message:\"foreign\"};n}")!;0_i64}
fn invoke()->i64 {dynimport open.errors.{fail};fail(1_i64)}
fn main(){print(install() or {-1_i64});print(do {invoke()} rescue {case {message}=>` + "`" + `${message}` + "`" + `})}`
	jar := compileJar(t, "open_struct_foreign.able", source)
	if _, err := os.Stat(jar); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "0\nforeign\n" {
		t.Fatalf("foreign open error: %q", got)
	}
}
