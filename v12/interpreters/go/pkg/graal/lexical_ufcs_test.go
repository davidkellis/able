package graal

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLexicalUFCS(t *testing.T) {
	cases := []struct{ name, source, want string }{
		{"named", `fn main(){count:=0;fn combine(a:i32,b:i32)->i32{count+=1;a+b};print(3.combine(4));print(count)}`, "7\n1\n"},
		{"alias", `fn plus(a:i32,b:i32)->i32{a+b};fn main(){copy:=plus;print(3.copy(4))}`, "7\n"},
		{"generic", `fn main(){count:=0;fn choose<T>(a:T,b:T)->T{count+=1;b};print(3.choose(4));print("first".choose<String>("second"));print(count)}`, "4\nsecond\n2\n"},
		{"wide", `fn main(){fn plus(a:i64,b:i64)->i64{a+b};print(3_i64.plus(4_i64))}`, "7\n"},
		{"capture", `fn main(){count:=0;fn combine(a:i32,b:i32)->i32{count+=1;a+b};fn use(a:i32)->i32{a.combine(4)};call:=use;print(call(3));print(count)}`, "7\n1\n"},
		{"implicit", `fn main(){fn combine(a:i32,b:i32)->i32{a+b};fn use(a:i32)->i32{#combine(4)};print(use(3))}`, "7\n"},
		{"order", `fn old(a:i32,b:i32)->String{"old"};fn changed(a:i32,b:i32)->String{"new"};fn main(){call:=old;fn change()->i32{call=changed;3};print(1.call(change()));print(1.call(2))}`, "old\nnew\n"},
		{"bound", `fn old(a:i32,b:i32)->String{"old"};fn changed(a:i32,b:i32)->String{"new"};fn main(){call:=old;held:=1.call;call=changed;print(held(4));print(1.call(4))}`, "old\nnew\n"},
		{"partial", `fn sum(a:i32,b:i32,c:i32)->i32{a+b+c};fn main(){call:=sum;held:=1.call(2);print(held(4))}`, "7\n"},
		{"generic_bound", `fn main(){fn choose<T>(a:T,b:T)->T{b};held:=1.choose;print(held(7));other:="first".choose;print(other("second"))}`, "7\nsecond\n"},
		{"specific", `struct Box T{value:T};methods Box T{fn name(self:Self)->String{"method"}};fn main(){fn name(value:Box i32)->String{"local"};print(Box i32{value:7}.name())}`, "local\n"},
		{"field", `struct Box{call:i32->i32};fn main(){fn call(value:Box,n:i32)->i32{0};box:=Box{call:fn(n:i32)->i32{n+1}};print(box.call(6))}`, "7\n"},
		{"ambient", `fn outer<T>(value:T)->T{fn choose<U>(first:U,second:T)->T{second};1.choose(value)};fn main(){print(outer("text"));print(outer(true))}`, "text\ntrue\n"},
		{"nullary_ignored", `fn main(){fn len<T>()->i32{7};items:=[1,2];print(items.len())}`, "2\n"},
		{"text_intrinsic", `fn main(){fn len_bytes(value:String)->i64{print("called");9_i64};words:=["a","é"];print((words[0] or {err=>raise err}).len_bytes())}`, "called\n9\n"},
		{"array_intrinsic", `fn main(){fn len(value:Array i32)->i64{print("called");9_i64};items:=[1,2];print(items.len())}`, "called\n9\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "lexical_ufcs_"+tc.name+".able", tc.source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLexicalUFCSStableInherentReexport(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"source.able": `package source
struct Box T{value:T}
methods Box T{fn read(self:Self)->T{self.value}}`,
		"api.able": `package api
import collisions.source.{Box,read::original}
export Box
read:=original`,
		"main.able": `import collisions.api.*
fn main(){print(Box i32{value:7}.read());print(Box String{value:"text"}.read())}`,
	})
	runImplementationEntry(t, entry, "7\ntext\n")
}

func TestLexicalUFCSReassignedReexport(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"source.able": `package source
struct Box{value:i32}
methods Box{
  fn read(self:Self)->i32{self.value}
  fn other(self:Self)->i32{0}
}`,
		"api.able": `package api
import collisions.source.{Box,read::original,other::replacement}
export Box
read:=original
fn change()->void{read=replacement}`,
		"main.able": `import collisions.api.*
fn main(){change();print(Box{value:7}.read())}`,
	})
	runImplementationEntry(t, entry, "7\n") // the method is nearer than a name from a wildcard import (spec 9.4)
}

func TestLexicalUFCSSharedFixtures(t *testing.T) {
	for fixture, want := range map[string]string{
		"09_14_lexical_ufcs":                     "7\n1\n7\n7\n4\nsecond\n3\nold\nold\nnew\n",
		"06_12_26_stdlib_test_harness_reporters": "discover_nonzero true\ndoc_run_ok true\ndoc_lines_nonzero true\nprogress_run_ok true\nprogress_lines_nonzero true\n",
	} {
		t.Run(fixture, func(t *testing.T) {
			runImplementationEntry(t, filepath.Join("..", "..", "..", "..", "fixtures", "exec", fixture, "main.able"), want)
		})
	}
}

// A name bound at the call site wins the tie with a method of the same
// signature (spec 9.4 step 3).
func TestLexicalUFCSPrefersTheBoundName(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"function", `struct Box{};methods Box{fn name(self:Self)->String{"method"}};fn main(){fn name(value:Box)->String{"local"};print(Box{}.name())}`, "local\n"},
		{"implicit", `struct Box{value:i32};methods Box{fn #read()->i32{#value}};fn main(){read:=fn(item:Box)->i32{#value*2};change:(Box,i32)->i32:={item,n=>#value+=n;#read()};print(change(Box{value:7},3))}`, "20\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, tc.name+".able", tc.source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLexicalUFCSRejectsInvalidCandidates(t *testing.T) {
	cases := []struct{ name, source, diagnostic string }{
		{"shadow", `fn combine(a:i32,b:i32)->i32{a+b};fn main(){combine:=4;print(3.combine(4))}`, "combine"},
		{"bound", `interface Mark{fn mark(self:Self)->String};impl Mark for i32{fn mark(self:Self)->String{"marked"}};fn main(){fn render<T:Mark>(value:T)->String{value.mark()};print("bad".render())}`, "does not implement"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := compileSource(tc.name+".able", []byte(tc.source)); err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("expected %q diagnostic, got %v", tc.diagnostic, err)
			}
		})
	}
}
