package graal

import "testing"

func TestOwnedMapHandleExposureMutationAndCopies(t *testing.T) {
	source := `import able.kernel.{HashMap,HashMapHandle,__able_hash_map_get}
fn expose(map:HashMap String i64)->String {print(map.handle>0_i64);"a"}
fn main() {
 first:=#{"a":7_i64};alias:=first
 ## Exposure in a later argument must preserve the earlier storage snapshot.
 snapshot:?i64:=__able_hash_map_get(first.handle,expose(first));print(snapshot);print(first.handle==alias.handle)
 second:=#{"a":9_i64};print(first.handle!=second.handle)
 raw:?i64:=__able_hash_map_get(first.handle,"a");print(raw)
 source:=#{"a":9_i64}
 copy:HashMap String i64:=HashMap {...source};copy.raw_set("a",11_i64);print(source.raw_get("a"))
 third:=#{"a":13_i64};third.handle=0_i64
 do {third.raw_get("a");print("bad")} rescue {case _=>print("invalid")}
 third.handle=first.handle;print(third.raw_get("a"));third.handle+=0_i64;print(third.raw_get("a"))
 hidden:=#{"a":17_i64}
 {handle::token:i64}:=hidden
 captured:?i64:=__able_hash_map_get(token,"a");print(token>0_i64);print(captured)
 matched:=#{"a":19_i64}
 matched match {case {handle::token:i64}=>{
   value:?i64:=__able_hash_map_get(token,"a");print(value)
 }}
}`
	want := "true\n7\ntrue\ntrue\n7\n11\ninvalid\n7\n7\ntrue\n17\n19\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("owned handle semantics: %q", got)
	}
}

func TestOwnedMapInvalidatesZeroBeforeAnyExposure(t *testing.T) {
	source := `import able.kernel.{HashMap,__able_hash_map_get}
fn invalidate(map:HashMap String i64)->String {map.handle=0_i64;"a"}
fn main() {
 map:=#{"a":7_i64}
 value:?i64:=__able_hash_map_get(map.handle,invalidate(map));print(value)
 do {map.raw_get("a");print("bad")} rescue {case _=>print("invalid")}
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "7\ninvalid\n" {
		t.Fatalf("owned zero invalidation: %q", got)
	}
}

func TestOwnedKernelAllocationUsesCanonicalFieldProof(t *testing.T) {
	source := `import able.kernel.{HashMapHandle,__able_hash_map_new,__able_hash_map_set,__able_hash_map_get,__able_hash_map_clone}
struct Unrelated {storage:HashMapHandle}
fn main() {
 first:=Unrelated {storage:__able_hash_map_new()}
 __able_hash_map_set(first.storage,"a",7_i64)
 second:=Unrelated {storage:__able_hash_map_clone(first.storage)}
 __able_hash_map_set(second.storage,"a",9_i64)
 before:?i64:=__able_hash_map_get(first.storage,"a");after:?i64:=__able_hash_map_get(second.storage,"a")
 print(before);print(after);print(first.storage!=second.storage)
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "7\n9\ntrue\n" {
		t.Fatalf("general canonical field ownership: %q", got)
	}
}

func TestDynamicOwnedMapExposesSharedHandle(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.kernel.{__able_hash_map_get}
fn main() {
 pkg:=dyn.def_package("owned.dynamic")!
 pkg.def("import able.kernel.{HashMap};fn make()->i64 {map:HashMap String i64:=HashMap.new();map.raw_set(\"a\",42_i64);map.handle}")!
 dynimport owned.dynamic.{make};handle:=make()
 value:?i64:=__able_hash_map_get(handle,"a");print(value)
 pkg.def("fn change(handle:i64)->i64 {__able_hash_map_set(handle,\"a\",44_i64);44_i64}")!
 dynimport owned.dynamic.{change};print(change(handle))
 final:?i64:=__able_hash_map_get(handle,"a");print(final)
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "42\n44\n44\n" {
		t.Fatalf("dynamic owned handle sharing: %q", got)
	}
}
