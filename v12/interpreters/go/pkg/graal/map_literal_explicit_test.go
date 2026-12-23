package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMapLiteralExplicitTypesAliasesGenericsAndCallbacks(t *testing.T) {
	source := `import able.kernel.{HashMap,Hash,Eq,Hasher,__able_hash_map_get}
struct Secret {value:i64}
private impl Eq for Secret {fn eq(self:Self,other:Self)->bool {self.value==other.value}}
private impl Hash for Secret {fn hash(self:Self,state:Hasher)->void {state.write_i64(self.value)}}
methods Secret {fn singleton(self:Self)->HashMap Self u8 {#<Self,u8>{self:250}}}
fn read_private<K:Hash+Eq>(map:HashMap K u8,key:K)->?u8 {
 value:?u8:=__able_hash_map_get(map.handle,key);value
}

type Key=String
type Byte=u8
type ByteMap=HashMap String u8
fn wrap<T>(value:T)->HashMap Key T {#<Key,T>{"key":value}}
fn empty<T>()->HashMap Key T {#<Key,T>{}}
fn main() {
 map:=#<Key,Byte>{"a":255,...#<String,u8>{"a":254,"b":7}}
 print(map.raw_get("a"));print(map.raw_get("b"))
 print(empty<i64>().raw_size());print(wrap<i64>(9_i64).raw_get("key"))
 nested:=#<Key,ByteMap>{"inner":#{"byte":253}}
 nested.raw_get("inner") match {case child:ByteMap=>print(child.raw_get("byte")),case nil=>print("missing")}
 callbacks:=#<String,(i64)->u8>{"byte":{n=>252}}
 callbacks.raw_get("byte") match {case callback:i64->u8=>print(callback(7_i64)),case nil=>print("missing")}
 emptyUnion:=#<
 String,
 i32|bool
 >{}
 print(emptyUnion.raw_size())
 do {wrong:HashMap String i64:=#<String,u8>{"a":1}} rescue {case e:Error=>print(e.message())}
 secrets:=#<Secret,u8>{Secret {value:1_i64}:251};print(read_private<Secret>(secrets,Secret {value:1_i64}))
 self_map:=(Secret {value:1_i64}).singleton();print(self_map.raw_size())
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "254\n7\n0\n9\n253\n252\n0\nTyped pattern mismatch in assignment: expected HashMap String i64, got HashMap String u8\n251\n1\n" {
		t.Fatalf("explicit map semantics: %q", got)
	}
}

func TestMapLiteralExplicitTypesRejectInvalidInputs(t *testing.T) {
	for _, tc := range []struct{ source, diagnostic string }{
		{`map:=#<String>{}`, "two type arguments"},
		{`map:=#<String,u8,i64>{}`, "two type arguments"},
		{`map:=#<String,u8>{"a":256}`, "does not fit"},
		{`map:=#<String,u8>{"a":7_i64}`, "key/value context"},
		{`map:=#<f64,i64>{}`, "must implement Hash"},
		{`take(#<String,u8>{"a":1})`, "match"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			root := writeReexportPackage(t, map[string]string{"main.able": "import able.kernel.{HashMap};fn take(map:HashMap String i64) {};fn main() {" + tc.source + "}"})
			_, err := compileFile(root)
			if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("expected %q, got %v", tc.diagnostic, err)
			}
		})
	}
}

func TestMapLiteralCapturesPrivateKeyProofWithoutExportingIt(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"main.able": `package main
import collisions.maker.{make,Secret}
fn main() {print(make().raw_size())}`,
		"maker.able": `package maker
import able.kernel.{HashMap,Hash,Eq,Hasher}
struct Secret {value:i64}
private impl Hash for Secret {fn hash(self:Self,state:Hasher)->void {state.write_i64(self.value)}}
private impl Eq for Secret {fn eq(self:Self,other:Self)->bool {self.value==other.value}}
fn make()->HashMap Secret u8 {#<Secret,u8>{Secret {value:1_i64}:7}}`,
	})
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "private_map.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "1\n" {
		t.Fatalf("captured map construction: %q", got)
	}
	source := `package main
import collisions.maker.{make,Secret}
fn main() {print(make().raw_size());own:=#<Secret,u8>{}}`
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "map literal key must implement Hash") {
		t.Fatalf("private key proof leaked to consumer: %v", err)
	}
}
