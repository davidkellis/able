package graal

import (
	"path/filepath"
	"testing"
)

func TestOpenReceiverLexicalGenericClosedParameter(t *testing.T) {
	source := scopedArrayProducer + `
 count:=0
 inspect:=fn<U>(array:Array i64,value:U)->U {count+=1;print(array.size());value}
 print(a.inspect("text"));print(a.inspect(7_i64));print(count)
}`
	runScopedSource(t, source, "2\ntext\n2\n7\n2\n", false)
}

func TestOpenReceiverLexicalGenericExplicitParameter(t *testing.T) {
	source := scopedArrayProducer + `
 count:=0
 inspect:=fn<T>(array:Array T)->i32 {count+=1;print(array.size());count}
 print(a.inspect<i64>());print(a.inspect<i64>());print(count)
}`
	runScopedSource(t, source, "2\n1\n2\n2\n2\n", false)
}

func TestOpenReceiverLexicalGenericArgumentInference(t *testing.T) {
	source := scopedArrayProducer + `
 count:=0
 inspect:=fn<T>(array:Array T,value:T)->T {count+=1;value}
 print(a.inspect(11_i64));print(a.inspect(13_i64));print(count)
}`
	runScopedSource(t, source, "11\n13\n2\n", false)
}

func TestOpenReceiverLexicalGenericResultInference(t *testing.T) {
	source := scopedArrayProducer + `
 inspect:=fn<T>(array:Array T)->?T {array.get(0)}
 value:?i64:=a.inspect()
 print(value or {0_i64})
}`
	runScopedSource(t, source, "7\n", false)
}

func TestOpenReceiverLexicalGenericCapturedAndRebound(t *testing.T) {
	source := scopedArrayProducer + `
 count:=0
 inspect:=fn<T>(array:Array T,n:i64)->String {count+=1;"original"}
 use:=fn()->String {a.inspect<i64>(7_i64)}
 print(use())
 replace:=fn()->i64 {inspect=fn<U>(array:Array U,n:i64)->String {count+=10;"replacement"};9_i64}
 print(a.inspect<i64>(replace()));print(a.inspect<i64>(7_i64));print(count)
}`
	runScopedSource(t, source, "original\noriginal\nreplacement\n12\n", false)
}

func TestOpenReceiverLexicalGenericSpawnPreparation(t *testing.T) {
	source := scopedArrayProducer + `
 count:=0
 inspect:=fn<T>(array:Array T,n:i64)->i64 {count+=1;n}
 task:=spawn a.inspect<i64>(do {print("argument");7_i64})
 print(task.value() or {e=>raise e});print(count)
 do {spawn a.inspect<i64>(do {return void;9_i64});print("wrong")} ensure {print("cleanup")}
}`
	runScopedSource(t, source, "argument\n7\n1\ncleanup\n", false)
}

func TestOpenReceiverLexicalGenericFieldPriority(t *testing.T) {
	source := `fn main(){
 p:=dyn.def_package("scoped.lexical.field") or {e=>raise e}
 p.def("struct Holder {inspect:i32->String};fn make()->Holder {Holder {inspect:fn(n:i32)->String {\"field\"}}}") or {e=>raise e}
 dynimport scoped.lexical.field.{make}
 inspect:=fn<T>(array:Array i64,n:T)->String {"fallback"}
 print(make().inspect(7))
}`
	runScopedSource(t, source, "field\n", false)
}

func TestOpenReceiverLexicalGenericSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "13_45_scoped_lexical_generics", "main.able")
	runImplementationEntry(t, entry, "11\ntext\nfalse\n13\n4\n17\n5\n2\n")
}

func TestOpenReceiverLexicalGenericKeepsBoundsAndInvariantReceiver(t *testing.T) {
	source := `interface Mark {fn mark(self:Self)->String}
 private impl Mark for i64 {fn mark(self:Self)->String {"marked"}}
` + scopedArrayProducer + `
 count:=0
 inspect:=fn<T:Mark>(array:Array T,value:T)->String {count+=1;value.mark()}
 print(a.inspect(7_i64));print(count)
 do {a.inspect("wrong");print("wrong")} rescue {case _:Error=>print("bound rejected")}
 copy:=fn<T>(array:Array T,value:T)->T {count+=1;value}
 do {a.copy("wrong");print("wrong")} rescue {case _:Error=>print("shape rejected")}
 print(count)
}`
	runScopedSource(t, source, "marked\n1\nbound rejected\nshape rejected\n1\n", false)
}

func TestOpenReceiverLexicalGenericPartialCapture(t *testing.T) {
	source := scopedArrayProducer + `
 count:=0
 inspect:=fn<T>(array:Array T,offset:i64,value:i64)->i64 {count+=1;offset+value+(array.size() as i64)}
 held:i64->i64:=a.inspect<i64>(10_i64)
 inspect=fn<U>(array:Array U,offset:i64,value:i64)->i64 {count+=10;99_i64}
 print(held(7_i64));print(a.inspect<i64>(10_i64,7_i64));print(count)
}`
	runScopedSource(t, source, "19\n99\n11\n", false)
}
