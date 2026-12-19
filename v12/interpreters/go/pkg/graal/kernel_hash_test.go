package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func hashKernelJar(t *testing.T, source string) string {
	t.Helper()
	root := t.TempDir()
	entry := filepath.Join(root, "main.able")
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(root, "hash.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	return jar
}

const hashKernelPrimitiveSource = `import able.kernel.{HashMap}
fn main() {
 map:HashMap String i64:=HashMap.with_capacity(2);alias:=map
 map.raw_set("é😀",7_i64);alias.raw_set("other",9_i64)
 print(map.raw_size());print(map.raw_get("é😀"));print(map.raw_contains("absent"))
 copy:=map.raw_clone();copy.raw_set("é😀",11_i64);print(map.raw_get("é😀"));print(copy.raw_get("é😀"))
 sum:=0_i64;copy.raw_for_each(fn(key:String,value:i64)->void {sum=sum+value});print(sum)
 print(copy.raw_remove("other"));print(copy.raw_remove("other"));copy.raw_clear();print(copy.raw_size());print(map.raw_size())
 nils:HashMap String ?i64:=HashMap.new();nils.raw_set("nil",nil);print(nils.raw_contains("nil"));print(nils.raw_get("nil"))
 wide:HashMap u128 bool:=HashMap.new();wide.raw_set(340282366920938463463374607431768211455_u128,false);print(wide.raw_get(340282366920938463463374607431768211455_u128))
 chars:HashMap char i32:=HashMap.new();chars.raw_set('😀',42);print(chars.raw_get('😀'))
}`

func TestHashKernelPrimitiveStorage(t *testing.T) {
	if got := runJar(t, graalJava(t), hashKernelJar(t, hashKernelPrimitiveSource)); got != "2\n7\nfalse\n7\n11\n20\n9\nnil\n0\n2\ntrue\nnil\nfalse\n42\n" {
		t.Fatalf("hash storage: %q", got)
	}
}

const hashKernelCustomSource = `import able.kernel.{HashMap,Hash,Eq,Hasher}
hash_calls:=0_i64;eq_calls:=0_i64
struct Key {value:i64}
methods Key {
 fn hash(self:Self,state:Hasher)->void {raise "inherent hash selected"}
 fn eq(self:Self,other:Self)->bool {false}
}
impl Eq for Key {fn eq(self:Self,other:Self)->bool {eq_calls=eq_calls+1;self.value==other.value}}
impl Hash for Key {fn hash(self:Self,state:Hasher)->void {hash_calls=hash_calls+1;state.write_u8(1_u8)}}
fn main() {
 map:HashMap Key i64:=HashMap.new();map.raw_set(Key {value:1_i64},7_i64);map.raw_set(Key {value:2_i64},9_i64)
 print(map.raw_get(Key {value:1_i64}));print(map.raw_get(Key {value:2_i64}));print(map.raw_size())
 before_hash:=hash_calls;before_eq:=eq_calls;copy:=map.raw_clone();print(hash_calls==before_hash);print(eq_calls==before_eq)
 copy.raw_set(Key {value:1_i64},11_i64);print(map.raw_get(Key {value:1_i64}));print(copy.raw_get(Key {value:1_i64}))
 total:=0_i64;map.raw_for_each(fn(key:Key,value:i64)->void {total=total+key.value+value});print(total)
}`

func TestHashKernelCallsHashAndEqWithCollisions(t *testing.T) {
	if got := runJar(t, graalJava(t), hashKernelJar(t, hashKernelCustomSource)); got != "7\n9\n2\ntrue\ntrue\n7\n11\n19\n" {
		t.Fatalf("custom hash dispatch: %q", got)
	}
}

func TestHashKernelCapturedPrivateKeyProofs(t *testing.T) {
	source := `import able.kernel.{Hash,Eq,Hasher,__able_hash_map_new,__able_hash_map_set,__able_hash_map_get}
struct Secret {value:i64}
private impl Eq for Secret {fn eq(self:Self,other:Self)->bool {self.value==other.value}}
private impl Hash for Secret {fn hash(self:Self,state:Hasher)->void {state.write_i64(self.value)}}
fn store<T:Hash+Eq>(key:T)->i64 {
 handle:=__able_hash_map_new();__able_hash_map_set(handle,key,42_i64)
 value:?i64:=__able_hash_map_get(handle,key);value match {case n:i64=>n,case nil=>-1_i64}
}
fn main() {print(store(Secret {value:7_i64}))}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "42\n" {
		t.Fatalf("captured private hash proof: %q", got)
	}
}

func TestHashKernelRuntimeFailures(t *testing.T) {
	source := `import able.kernel.{__able_hash_map_size}
fn main() {
 do {__able_hash_map_size(0_i64)} rescue {case err=>print(err.message())}
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "hash map handle 0 is not defined\n" {
		t.Fatalf("hash failures: %q", got)
	}
}

// HashMap K V requires K: Hash + Eq (spec, kernel types); f64 has neither.
func TestHashKernelRejectsUnhashableKeyType(t *testing.T) {
	root := t.TempDir()
	entry := filepath.Join(root, "main.able")
	source := "import able.kernel.{HashMap}\nfn main() {\n map:HashMap f64 i64:=HashMap.new()\n}\n"
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "f64 does not implement") {
		t.Fatalf("expected an unhashable key rejection, got %v", err)
	}
}

func TestDynamicHashHandlesShareKernelStorage(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 pkg:=dyn.def_package("hash.dynamic")!
 pkg.def("fn fetch(handle:i64)->i64 { value:?i64:=__able_hash_map_get(handle,\"é😀\");value match {case n:i64=>n,case nil=>-1_i64} }")!
 handle:=__able_hash_map_new();__able_hash_map_set(handle,"é😀",42_i64)
 dynimport hash.dynamic.{fetch};print(fetch(handle))
 pkg.def("fn fetch(handle:i64)->i64 {__able_hash_map_set(handle,\"é😀\",44_i64);44_i64}")!
 print(fetch(handle));value:?i64:=__able_hash_map_get(handle,"é😀");print(value)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_hash.able", source)); got != "42\n44\n44\n" {
		t.Fatalf("dynamic hash handles: %q", got)
	}
}

func TestHashCursorReinsertAndInvalidSlots(t *testing.T) {
	source := `import able.kernel.{HashMap}
fn main() {
  map: HashMap i32 String := HashMap.new()
  map.raw_set(1, "first")
  map.raw_set(2, "second")
  map.raw_set(3, "third")
  limit := map.raw_stamp()
  first := map.raw_next_slot(0, -1_i64, limit)
  after := map.raw_slot_seq(first)
  map.raw_remove(2)
  do { print(map.raw_slot_key(1)) } rescue { case err => print(err.message()) }
  map.raw_set(2, "reinserted")
  map.raw_set(3, "updated")
  next := map.raw_next_slot(first + 1, after, limit)
  print(map.raw_slot_key(next))
  print(map.raw_slot_value(next))
  print(map.raw_next_slot(next + 1, map.raw_slot_seq(next), limit))
  do { print(map.raw_slot_value(-1)) } rescue { case err => print(err.message()) }
  do { print(map.raw_slot_seq(4)) } rescue { case err => print(err.message()) }
}`
	want := "hash map slot 1 holds no entry\n3\nupdated\n-1\nhash map slot -1 holds no entry\nhash map slot 4 holds no entry\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("cursor after reinsertion: %q", got)
	}
}

func TestDynamicHashCursor(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  pkg := dyn.def_package("cursor.dynamic")!!
  pkg.def("import able.kernel.{HashMap};fn read() -> i64 { m: HashMap i32 i64 := HashMap.new(); m.raw_set(1,42_i64); s := m.raw_next_slot(0,-1_i64,m.raw_stamp()); m.raw_slot_value(s) }")!!
  dynimport cursor.dynamic.{read}
  print(read())
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "42\n" {
		t.Fatalf("dynamic hash cursor: %q", got)
	}
}
