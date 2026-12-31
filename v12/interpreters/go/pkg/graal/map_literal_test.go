package graal

import (
	"strings"
	"testing"
)

func TestMapLiteralOrderSpreadsContextsAndFreshStorage(t *testing.T) {
	source := `import able.kernel.{HashMap}
trace:=""
fn key(n:i32)->String {if n==1 {trace=trace+"k1"} else {trace=trace+"k2"};"same"}
fn value(n:i32)->i32 {if n==1 {trace=trace+"v1"} else {trace=trace+"v2"};n}
fn base()->HashMap String i32 {trace=trace+"s";#{"old":7,"same":8}}
fn empty()->HashMap String u8 {#{}}
type ByteMap=HashMap String u8
fn main() {
 map:=#{key(1):value(1),...base(),key(2):value(2)}
 print(trace);print(map.raw_get("same"));print(map.raw_get("old"))
 alias:=map;alias.raw_set("same",9);print(map.raw_get("same"))
 fresh:=#{...map};fresh.raw_set("same",10);print(map.raw_get("same"));print(fresh.raw_get("same"))
 bytes:HashMap String u8:=#{"max":255};print(bytes.raw_get("max"));print(empty().raw_size())
 nested:HashMap String ByteMap:=#{"inner":#{"byte":254}}
 nested.raw_get("inner") match {case child:ByteMap=>print(child.raw_get("byte")),case nil=>print("bad")}
 mixed:=#{"number":1,"flag":true};mixed.raw_get("flag") match {case b:bool=>print(b),case _=>print(false)}
}`
	want := "k1v1sk2v2\n2\n7\n9\n9\n10\n255\n0\n254\ntrue\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("map literal semantics: %q", got)
	}
}

func TestMapLiteralRejectsInvalidStaticInputs(t *testing.T) {
	for _, tc := range []struct{ source, diagnostic string }{
		{`import able.kernel.{HashMap};fn main() {map:=#{}}`, "empty map literal needs"},
		{`import able.kernel.{HashMap};fn main() {map:=#{1.5:7}}`, "must implement Hash"},
		{`import able.kernel.{HashMap};fn main() {map:=#{...42}}`, "spread requires a map"},
		{`import able.kernel.{HashMap};fn main() {map:HashMap String u8:=#{"bad":256}}`, "does not fit"},
		{`import able.kernel.{HashMap};fn main() {map:HashMap String u8:=#{"bad":7_i64}}`, "key/value context"},
	} {
		t.Run(tc.diagnostic, func(t *testing.T) {
			root := writeReexportPackage(t, map[string]string{"main.able": tc.source})
			_, err := compileFile(root)
			if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("expected %q, got %v", tc.diagnostic, err)
			}
		})
	}
}

func TestMixedArrayLiteralRetainsVariantTypes(t *testing.T) {
	source := `fn main() {
 values:=[1_i32,true,2.5]
 for value in values {print(value match {case n:i32=>"int",case b:bool=>"bool",case f:f64=>"float"})}
 nested:=[[],[1,2]];print(nested[0]!.len());print(nested[1]![1]!)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "mixed_literals.able", source)); got != "int\nbool\nfloat\n0\n2\n" {
		t.Fatalf("mixed literal types: %q", got)
	}
}

func TestMapLiteralInterfaceContextAndCustomEnumeration(t *testing.T) {
	source := `import able.collections.hash_map.{HashMap::CanonicalMap}
import able.collections.map.{Map,MapEntry}
import able.core.iteration.{Iterable}
struct HashMap {marker:i32}
struct Source {data:CanonicalMap String i64}
impl Map String i64 for Source {
 fn get(self:Self,key:String)->?i64 {self.data.raw_get(key)}
 fn set(self:Self,key:String,value:i64)->void {self.data.raw_set(key,value)}
 fn remove(self:Self,key:String)->?i64 {self.data.raw_remove(key)}
 fn contains(self:Self,key:String)->bool {self.data.raw_contains(key)}
 fn len(self:Self)->i64 {self.data.raw_size()}
}

impl Iterable (MapEntry String i64) for Source {
 fn each(self:Self,visit:MapEntry String i64->void)->void {self.data.raw_for_each(fn(key:String,value:i64)->void {visit(MapEntry {key:key,value:value})})}
}
fn main() {
 view:Map String u8:=#{"byte":255};print(view.get("byte"))
 empty:Map String u8:=#{};empty.set("byte",254);print(empty.get("byte"))
 source:=Source {data:#{"a":7_i64,"b":8_i64}}
 merged:=#{...source,"a":9_i64};print(merged.raw_get("a"));print(merged.raw_get("b"))
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "255\n254\n9\n8\n" {
		t.Fatalf("map interface/context: %q", got)
	}
}

func TestMapLiteralContextualCallbacksAndWidenedSpread(t *testing.T) {
	source := `import able.kernel.{HashMap}
fn main() {
 callbacks:HashMap String (i64->u8):=#{"byte":{n=>255}}
 callbacks.raw_get("byte") match {case callback:i64->u8=>print(callback(7_i64)),case nil=>print("missing")}
 source:=#{"value":7}
 widened:HashMap String ?i32:=#{...source}
 widened.raw_get("value") match {case value:?i32=>print(value),case _=>print("missing")}
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "255\n7\n" {
		t.Fatalf("contextual map payloads: %q", got)
	}
}
