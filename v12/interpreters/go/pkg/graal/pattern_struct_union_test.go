package graal

import (
	"strings"
	"testing"
)

func TestUnnamedUnionStructPatternSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/05_16_unnamed_union_struct_patterns/main.able",
		"7\ntext\nmissing\nmissing\nguarded\n8\nbox\n1/a\nb/2\nother\n")
}

func TestUnnamedStructPatternsAcrossClosedVariants(t *testing.T) {
	source := `struct Left {value:i32,extra:bool}
struct Right {value:String}
struct Other {code:i32}
union Choice = Left | Right | Other | nil
fn read(item:Choice)->String {item match {case {value}=>` + "`" + `${value}` + "`" + `,case _=>"missing"}}
fn guarded(item:Choice)->String {item match {case {value} if false=>"bad",case {value}=>` + "`" + `${value}` + "`" + `,case _=>"missing"}}
struct Box T {value:T}
union Boxes = Box i32 | Box String
fn generic(item:Boxes)->String {item match {case {value}=>` + "`" + `${value}` + "`" + `}}
struct Pair {i32,String}
struct Duo {String,i32}
union Pairs = Pair | Duo | i32
fn positional(item:Pairs)->String {item match {case {first,second}=>` + "`" + `${first}/${second}` + "`" + `,case _=>"other"}}
fn main(){
 print(read(Left {value:7,extra:true}));print(read(Right {value:"text"}));print(read(Other {code:2}));print(read(nil))
 print(guarded(Right {value:"guarded"}));print(generic(Box i32 {value:8}));print(generic(Box String {value:"box"}))
 print(positional(Pair {1,"a"}));print(positional(Duo {"b",2}));print(positional(3))
}`
	want := "7\ntext\nmissing\nmissing\nguarded\n8\nbox\n1/a\nb/2\nother\n"
	if got := runJar(t, graalJava(t), compileJar(t, "struct_union_patterns.able", source)); got != want {
		t.Fatalf("union struct patterns: %q, want %q", got, want)
	}
}

func TestUnnamedUnionPatternNestedTestsAndStackPrefix(t *testing.T) {
	source := `struct Left {value:Array i32}
struct Right {value:Array i32,extra:bool}
union Choice = Left | Right | nil
fn first(item:?Choice)->i32 {100+(item match {case {value:Array i32 [head,...]}=>head,case _=>0})}
struct One {value:i32}
struct Two {value:String}
union Values = One | Two
fn narrow(item:Values)->String {item match {case {value:i32}=>"number",case {value:String}=>"text",case _=>"bad"}}
fn main(){print(first(Left {value:[7]}));print(first(Right {value:[],extra:true}));print(first(nil))
 print(narrow(One {value:4}));print(narrow(Two {value:"text"}))}
`
	if got := runJar(t, graalJava(t), compileJar(t, "struct_union_nested.able", source)); got != "107\n100\n100\nnumber\ntext\n" {
		t.Fatalf("nested union struct patterns: %q", got)
	}
}

func TestUnnamedUnionPatternsPreserveGuardTypesAndCapturedBindings(t *testing.T) {
	source := `struct Small {value:i8}
struct Large {value:i64}
union Numbers = Small | Large
fn classify(item:Numbers)->String {item match {case {value:i8}=>"small",case {value:i64}=>"large",case _=>"bad"}}
struct First {value:Array i32}
struct Second {value:Array i32,extra:bool}
union Choices = First | Second
fn main(){print(classify(Small {value:7_i8}));print(classify(Large {value:8_i64}))
 first:()->i32:=fn()->i32 {-1};second:()->i32:=fn()->i32 {-1}
 items:Array Choices:=[First {value:[3]},Second {value:[4],extra:true}]
 for item in items {item match {case {value::all:Array i32 [head,...]}=>do {
  if head==3 {first=fn()->i32 {head+all[0]!!}} else {second=fn()->i32 {head+all[0]!!}}
 }}}
 print(first());print(second())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "struct_union_guard_capture.able", source)); got != "small\nlarge\n6\n8\n" {
		t.Fatalf("union guard/capture: %q", got)
	}
}

func TestUnnamedUnionPatternsRejectInvalidShapes(t *testing.T) {
	for _, source := range []string{
		`struct One {value:i32};struct Two {value:String};union Choice=One|Two;fn read(item:Choice){item match {case {value,value}=>print(value)}};fn main(){}`,
		`struct One {value:i32};struct Two {value:String};union Choice=One|Two;fn read(item:Choice){item match {case {missing}=>print(missing)}};fn main(){}`,
	} {
		if _, err := compileSource("struct_union_invalid.able", []byte(source)); err == nil || strings.Contains(err.Error(), "panic") {
			t.Fatalf("expected controlled unsupported/invalid shape diagnostic, got %v", err)
		}
	}
}
