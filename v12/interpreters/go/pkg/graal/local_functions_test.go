package graal

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalNamedFunctionsShareTypedCells(t *testing.T) {
	source := `fn main(){
 count:=0
 fn next(value:i32)->i32 {count+=1;value+count}
 alias:=next
 print(alias(7));print(next(8));print(count)
 fn identity<T>(value:T)->T {count+=1;value}
 copy:=identity
 print(copy(7));print(copy("text"));print(count)
 narrow:i32->i32:=copy
 print(narrow(10));print(count)
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_cells.able", source)); got != "8\n10\n2\n7\ntext\n4\n10\n5\n" {
		t.Fatalf("local named cells: %q", got)
	}
}

func TestLocalNamedFunctionsRecurseThroughSharedCells(t *testing.T) {
	source := `fn main(){
 count:=0
 fn sum(n:i32)->i32 {count+=1;if n==0 {0}else{n+sum(n-1)}}
 alias:=sum;print(alias(5));print(count)
 fn even(n:i32)->bool {count+=1;if n==0 {true}else{odd(n-1)}}
 fn odd(n:i32)->bool {count+=1;if n==0 {false}else{even(n-1)}}
 print(even(5));print(count)
 fn repeat<T>(n:i32,value:T)->T {count+=1;if n==0 {value}else{repeat(n-1,value)}}
 call:=repeat;print(call(2,"done"));print(call(1,8));print(count)
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_recursive.able", source)); got != "15\n6\nfalse\n12\ndone\n8\n17\n" {
		t.Fatalf("local named recursive: %q", got)
	}
}

func TestLocalNamedFunctionValuesEscapeTheirScope(t *testing.T) {
	source := `fn factory<T>(seed:T)->i32->T {
 count:=0
 fn read(n:i32)->T {count+=n;print(count);seed}
 read
 }
 fn main(){
 first:=factory("first");second:=factory(7_i32)
 print(first(2));print(second(3));print(first(4))
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_escape.able", source)); got != "2\nfirst\n3\n7\n6\nfirst\n" {
		t.Fatalf("local named escape: %q", got)
	}
}

func TestLocalNamedGenericFunctionRetainsBounds(t *testing.T) {
	source := `interface Mark {fn mark(self:Self)->String}
 impl Mark for i32 {fn mark(self:Self)->String {"marked"}}
 fn main(){count:=0;fn render<T:Mark>(value:T)->String {count+=1;value.mark()};copy:=render;print(copy("bad"))}`
	if _, err := compileSource("local_named_bound.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("local named missing bound: %v", err)
	}
}

func TestLocalNamedFunctionsKeepIterationCells(t *testing.T) {
	source := `fn exercise()->!void{
 callbacks:Array (i32->i32):=[]
 index:=0
 while index < 3 {
 value:=index
 fn read(n:i32)->i32 {value+=n;value}
 callbacks.push(read)
 index+=1
 }
 one:=callbacks[0]!;two:=callbacks[1]!;three:=callbacks[2]!
 print(one(10));print(two(10));print(one(1));print(three(10))
 do {}
 }
 fn main(){exercise()}`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_iteration.able", source)); got != "10\n11\n11\n12\n" {
		t.Fatalf("local named iteration cells: %q", got)
	}
}

func TestLocalNamedGenericFunctionsMutuallyRecurse(t *testing.T) {
	source := `fn main(){
 count:=0
 fn first<T>(n:i32,value:T)->T {count+=1;if n==0 {value}else{second(n-1,value)}}
 fn second<T>(n:i32,value:T)->T {count+=1;if n==0 {value}else{first(n-1,value)}}
 copy:=first;print(copy(3,"done"));print(second(2,7));print(count)
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_generic_mutual.able", source)); got != "done\n7\n7\n" {
		t.Fatalf("local named generic mutual: %q", got)
	}
}

func TestLocalNamedFunctionDeclarationOrder(t *testing.T) {
	source := `fn main(){
 text:="no error"
 do {print(later(1))} rescue {case error=>text=error.message()}
 fn later(value:i32)->i32 {value}
 print(text);print(later(2))
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_order.able", source)); !strings.Contains(got, "Undefined variable 'later'") || !strings.HasSuffix(got, "\n2\n") {
		t.Fatalf("local named initialization order: %q", got)
	}
}

func TestLocalNamedGenericFunctionsRetainAmbientTypesAndBounds(t *testing.T) {
	source := `interface Mark {fn mark(self:Self)->String}
 impl Mark for i32 {fn mark(self:Self)->String {"marked"}}
 fn outer<T>(seed:T)->String {
 count:=0
 fn render<U>(value:U)->String where U:Mark {count+=1;print(seed);value.mark()}
 copy:=render;copy(7_i32)
 }
 fn main(){print(outer("first"));print(outer(true))}`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_ambient.able", source)); got != "first\nmarked\ntrue\nmarked\n" {
		t.Fatalf("local named ambient: %q", got)
	}
}

func TestLocalNamedFunctionsInferReturnAfterLexicalBindings(t *testing.T) {
	source := `fn main(){
 value:=7
 fn read(){value}
 call:=read;print(call());value=9;print(call())
 fn identity<T>(item:T){value+=1;item}
 copy:=identity;print(copy("text"));print(copy(true));print(value)
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_inferred.able", source)); got != "7\n9\ntext\ntrue\n11\n" {
		t.Fatalf("local named inferred returns: %q", got)
	}
}

func TestLocalNamedDeclarationsYieldVoid(t *testing.T) {
	source := `fn definition()->void {fn read()->i32 {7}}
 fn main(){definition();print("done")}`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_void.able", source)); got != "done\n" {
		t.Fatalf("local named declaration value: %q", got)
	}
}

func TestLocalNamedFunctionsShadowOuterFunctions(t *testing.T) {
	source := `fn identity<T>(value:T)->T {value}
 fn main(){
 outer:=identity
 do {fn identity<T>(value:T)->T {print("local");value};copy:=identity;print(copy(7));print(copy("text"))}
 print(outer(true));print(identity(8))
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_shadow.able", source)); got != "local\n7\nlocal\ntext\ntrue\n8\n" {
		t.Fatalf("local named shadow: %q", got)
	}
}

func TestLocalNamedFunctionsInferParameterBinders(t *testing.T) {
	source := `fn outer<T>(seed:T)->T {
 fn identity(value:U)->U {value}
 copy:=identity;copy(seed)
 }
 fn main(){
 count:=0
 fn identity(value){count+=1;value}
 copy:=identity;print(copy(7));print(copy("text"));print(count)
 print(outer(true))
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_inferred_parameters.able", source)); got != "7\ntext\n2\ntrue\n" {
		t.Fatalf("local named inferred binders: %q", got)
	}
}

func TestLocalNamedFunctionSharedFixture(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "09_07_local_named_function_values", "main.able")
	runImplementationEntry(t, entry, "7\ntext\n9\n3\n15\ndone\ntrue\n2\nfirst\n3\n8\n6\nfirst\n10\n11\n11\n12\n")
}

func TestLocalNamedGenericFunctionsKeepPrivateCallerEvidence(t *testing.T) {
	for _, order := range []string{"print(first.run());print(second.run())", "print(second.run());print(first.run())"} {
		entry := writeReexportPackage(t, map[string]string{
			"contracts.able": `package contracts
interface Mark {fn mark(self:Self)->String}`,
			"first.able": `package first
import collisions.contracts.{Mark}
private impl Mark for i32 {fn mark(self:Self)->String {"first"}}
fn run()->String {count:=0;fn render<T:Mark>(value:T)->String {count+=1;value.mark()};copy:=render;copy(1_i32)}`,
			"second.able": `package second
import collisions.contracts.{Mark}
private impl Mark for i32 {fn mark(self:Self)->String {"second"}}
fn run()->String {count:=0;fn render<T:Mark>(value:T)->String {count+=1;value.mark()};copy:=render;copy(1_i32)}`,
			"main.able": `import collisions.first
import collisions.second
fn main(){` + order + `}`,
		})
		want := "first\nsecond\n"
		if strings.HasPrefix(order, "print(second") {
			want = "second\nfirst\n"
		}
		runImplementationEntry(t, entry, want)
	}
}

func TestLocalNamedGenericValuesEscapeDistinctAmbientInstances(t *testing.T) {
	source := `fn factory<T>(seed:T) {
 count:=0
 fn identity<U>(value:U)->U {count+=1;print(seed);print(count);value}
 identity
 }
 fn main(){a:=factory("first");b:=factory(true);print(a(7));print(b("text"));print(a(false))}`
	if got := runJar(t, graalJava(t), compileJar(t, "local_named_poly_escape.able", source)); got != "first\n1\n7\ntrue\n1\ntext\nfirst\n2\nfalse\n" {
		t.Fatalf("local named polymorphic escape: %q", got)
	}
}
