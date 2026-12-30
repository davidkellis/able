package graal

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

const hashHandleMutationSource = `import able.kernel.{HashMapHandle,__able_hash_map_new,__able_hash_map_set,__able_hash_map_get,__able_hash_map_size}
struct Wrapped {handle:HashMapHandle}
fn receiver(value:Wrapped)->Wrapped {print("owner");value}
fn move(value:Wrapped,next:i64)->String {print("key");value.handle=next;"k"}
fn main() {
 first:=__able_hash_map_new();second:=__able_hash_map_new()
 __able_hash_map_set(first,"k",7_i64);__able_hash_map_set(second,"k",9_i64)
 __able_hash_map_set(second,"more",0_i64)
 wrapper:=Wrapped {handle:first}
 old:?i64:=__able_hash_map_get(receiver(wrapper).handle,move(wrapper,second));print(old)
 current:?i64:=__able_hash_map_get(wrapper.handle,"k");print(current)
 wrapper.handle=0_i64
 do {invalid:?i64:=__able_hash_map_get(wrapper.handle,move(wrapper,second))} rescue {case err=>print(err.message())}
 final:?i64:=__able_hash_map_get(wrapper.handle,"k");print(final)
 print(100_i64 // __able_hash_map_size(wrapper.handle))
}`

func TestHashHandleCachePreservesMutationAndArgumentOrder(t *testing.T) {
	if got := runJar(t, graalJava(t), hashKernelJar(t, hashHandleMutationSource)); got != "owner\nkey\n7\n9\nkey\nhash map handle 0 is not defined\n9\n50\n" {
		t.Fatalf("handle cache evaluation: %q", got)
	}
}

func TestHashHandleCacheRequiresCanonicalAliasIdentity(t *testing.T) {
	openJars(t)
	source := `import able.kernel.{HashMapHandle::ActualHandle}
type HashMapHandle=i64;
struct Native {handle:ActualHandle}
struct Foreign {handle:HashMapHandle}
struct Shadow HashMapHandle {handle:HashMapHandle}
fn main() {a:=Shadow String {handle:"value"};b:=Shadow i64 {handle:0_i64}}`
	jar := hashKernelJar(t, source)
	archive, err := zip.OpenReader(jar)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	seen := 0
	for _, entry := range archive.File {
		if entry.Name != "able/prog/S_Native.class" && entry.Name != "able/prog/S_Foreign.class" && !strings.HasPrefix(entry.Name, "able/prog/S_Shadow_") {
			continue
		}
		data, err := archive.Open(entry.Name)
		if err != nil {
			t.Fatal(err)
		}
		var body bytes.Buffer
		_, err = body.ReadFrom(data)
		data.Close()
		if err != nil {
			t.Fatal(err)
		}
		cached := bytes.Contains(body.Bytes(), []byte("$kernel$hash$handle"))
		if cached != (entry.Name == "able/prog/S_Native.class") {
			t.Fatalf("incorrect cache identity on %s", entry.Name)
		}
		seen++
	}
	if seen != 4 {
		t.Fatalf("inspected %d nominal carrier classes", seen)
	}
}

func TestHashPrimitivePayloadFieldsPreserveBits(t *testing.T) {
	source := `import able.kernel.{HashMap,__able_f32_bits,__able_f64_bits}
fn main() {
 floats:HashMap i64 f32:=HashMap.new();floats.raw_set(1_i64,-0.0_f32)
 floats.raw_get(1_i64) match {case n:f32=>print(__able_f32_bits(n)),case nil=>print("nil")}
 doubles:HashMap i64 f64:=HashMap.new();doubles.raw_set(1_i64,-0.0_f64)
 doubles.raw_get(1_i64) match {case n:f64=>print(__able_f64_bits(n)),case nil=>print("nil")}
 wide:HashMap i64 i128:=HashMap.new();wide.raw_set(1_i64,-170141183460469231731687303715884105728_i128)
 copy:=wide.raw_clone();print(copy.raw_get(1_i64))
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "2147483648\n9223372036854775808\n-170141183460469231731687303715884105728\n" {
		t.Fatalf("primitive hash payloads: %q", got)
	}
}
