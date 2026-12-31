package graal

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestNominalFallbackRecursiveFields(t *testing.T) {
	source := `struct Node {value:i64,next:?Node,children:Array Node}
struct Box T {value:T}
struct Empty;
struct Pair {i64,String}
fn main()->void {
 leaf:=Node{value:7_i64,next:nil,children:[]}
 root:=Node{value:9_i64,next:leaf,children:[leaf]}
 print(root);print(Box{value:[root]});print(Empty{});print(Pair{13_i64,"hi"})
 print(` + "`" + `prefix ${Box{value:leaf}} suffix` + "`" + `)
}`
	leaf := "Node { value: 7, next: nil, children: [] }"
	root := "Node { value: 9, next: " + leaf + ", children: [" + leaf + "] }"
	want := root + "\nBox { value: [" + root + "] }\nEmpty { }\nPair { 13, hi }\nprefix Box { value: " + leaf + " } suffix\n"
	if got := runJar(t, graalJava(t), compileJar(t, "nominal_recursive.able", source)); got != want {
		t.Fatalf("nominal formatting: got %q, want %q", got, want)
	}
}

func TestNominalFallbackEffectsAndFailures(t *testing.T) {
	source := `interface Display {fn to_string(self:Self)->String}
struct Pair {z:i64,a:Change}
struct Change {owner:Array Pair}
impl Display for Change {fn to_string(self:Self)->String {owner:=self.owner[0] or {err=>raise err};owner.z=9_i64;"first"}}
struct Failed {code:i64}
impl Error for Failed {fn message(self:Self)->String {"format failed"} fn cause(self:Self)->?Error {nil}}
struct Bad;
impl Display for Bad {fn to_string(self:Self)->String {raise Failed{code:17_i64}}}
struct Wrapper {z:i64,a:Bad}
struct Counter {value:i64}
fn make(counter:Counter)->Pair {counter.value+=1_i64;p:=Pair{z:2_i64,a:Change{owner:[]}};p.a.owner.push(p);p}
fn main()->void {
 counter:=Counter{value:0_i64};print(make(counter));print(counter.value)
 do {print(Wrapper{z:3_i64,a:Bad{}})} rescue {case err:Failed=>print(err.code)}
 print("after")
}`
	want := "Pair { z: 2, a: first }\n1\n17\nafter\n"
	if got := runJar(t, graalJava(t), compileJar(t, "nominal_effects.able", source)); got != want {
		t.Fatalf("nominal formatting effects: got %q, want %q", got, want)
	}
}

func TestNominalFallbackCarriersAndSingleThread(t *testing.T) {
	source := `struct Values {z:void,n:nil,c:char,b:bool,f:(i64)->i64,task:Future i64}
struct Box T {value:T}
fn main()->void {
 task:=spawn {7_i64}
 item:=Values{z:void,n:nil,c:'😀',b:false,f:fn(n:i64)->i64{n},task:task}
 print(item)
 boxed:Box i64|Box String:=Box{value:"text"};print(boxed)
 maybe:?Values:=item;print(maybe)
 job:=spawn {print(Box{value:[Box{value:255_u8}]})}
 job.value() or {err=>raise err}
 print(task.value() or {err=>raise err})
}`
	want := "Values { z: void, n: nil, c: 😀, b: false, f: <function>, task: [future] }\nBox { value: text }\nValues { z: void, n: nil, c: 😀, b: false, f: <function>, task: [future] }\nBox { value: [Box { value: 255 }] }\n7\n"
	jar := compileJar(t, "nominal_carriers.able", source)
	runSingleCarrierJar(t, "nominal_carriers", jar, want)
}

func TestCompositeFormattingDeepArrayGraph(t *testing.T) {
	// The old inline emitter rejected this finite type after 64 expansions.
	value := "7_i64"
	for i := 0; i < 80; i++ {
		value = "[" + value + "]"
	}
	source := "fn main()->void {print(" + value + ")}"
	want := strings.Repeat("[", 80) + "7" + strings.Repeat("]", 80) + "\n"
	if got := runJar(t, graalJava(t), compileJar(t, "deep_array_text.able", source)); got != want {
		t.Fatalf("deep composite formatting: %q", got)
	}
}

func TestCompositeFormattingScopes(t *testing.T) {
	// A function in scope takes no part in formatting (spec 9.4).
	source := `struct Plain {value:i64}
struct Box T {value:T}
fn to_string(value:Plain)->String {"chosen"}
fn main()->void {print(Box{value:Plain{value:7_i64}});print(Box{value:9_i64});print(Box{value:"text"})}`
	if got := runJar(t, graalJava(t), compileJar(t, "format_scope.able", source)); got != "Box { value: Plain { value: 7 } }\nBox { value: 9 }\nBox { value: text }\n" {
		t.Fatalf("formatter scope: %q", got)
	}
	// Resetting compiler state must not retain earlier formatters or methods.
	for i := 0; i < 2; i++ {
		source = fmt.Sprintf("struct Plain {value:i64}\nfn main()->void {print(Plain{value:%d_i64})}", i)
		if got := runJar(t, graalJava(t), compileJar(t, "format_reset.able", source)); got != fmt.Sprintf("Plain { value: %d }\n", i) {
			t.Fatalf("formatter compilation reset: %q", got)
		}
	}
}

func TestNominalFormattingSharedStrict(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "06_15_nominal_recursive_formatting", "main.able")
	jar := filepath.Join(t.TempDir(), "nominal_text.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("strict nominal fallback rejected: %d", code)
	}
	leaf := "Node { value: 7, next: nil, children: [] }"
	root := "Node { value: 9, next: " + leaf + ", children: [" + leaf + "] }"
	want := "Record { z: 7, a: false }\n" + leaf + "\n" + root + "\nBox { value: [" + root + "] }\nPair { 13, hi }\nEmpty { }\nprefix Box { value: " + leaf + " } suffix\n"
	runSingleCarrierJar(t, "shared_nominal_text", jar, want)
}
