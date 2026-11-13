package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenericUnionEvidenceFixture(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "09_13_generic_union_evidence", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), compileJar(t, "generic_union_fixture.able", string(source))); got != "7\n7\n9\n11\n" {
		t.Fatalf("generic union fixture: %q", got)
	}
}

func TestGenericUnionFieldsRetainIndependentCallerEvidence(t *testing.T) {
	files := map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Missing {}
struct Leaf T {value:T}
union Value T = Missing | Leaf T
struct Envelope T where T:Score {payload:Value T}
fn make<T:Score>(value:T)->Envelope T {Envelope {payload:Leaf {value:value}}}
fn rebuild<T:Score>(box:Envelope T)->Envelope T {Envelope {payload:box.payload}}
fn inspect<T:Score>(box:Envelope T)->i64 {
 box.payload match {case Leaf {value::value} => value.score(),case _ => 0_i64}
}`,
		"values.able": `package values
struct Key {value:i64}`,
		"main.able": `package main
import collisions.a.{test::test_a}
import collisions.b.{test::test_b}
fn main() {print(test_a());print(test_b());print(test_a());print(test_b())}`,
	}
	for _, name := range []string{"a", "b"} {
		result := "self.value"
		if name == "b" {
			result = "100_i64+self.value"
		}
		files[name+".able"] = "package " + name + "\n" + `import collisions.contracts.{Score,make,rebuild,inspect}
import collisions.values.{Key}
private impl Score for Key {fn score(self:Self)->i64 {` + result + `}}
fn test()->i64 {inspect(rebuild(make(Key {value:7_i64})))}`
	}
	entry := writeReexportPackage(t, files)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "union_evidence.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "7\n107\n7\n107\n" {
		t.Fatalf("generic union evidence: %q", got)
	}
}

func TestGenericUnionStorageDoesNotLeakPrivateEvidence(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Missing {}
struct Leaf T {value:T}
union Value T = Missing | Leaf T
union Bounded T:Score = Missing | Leaf T
fn make<T:Score>(value:T)->Value T {Leaf {value:value}}
fn inspect<T:Score>(value:Value T)->i64 {value match {case Leaf {value::v}=>v.score(),case _=>0_i64}}`,
		"values.able": `package values
struct Key {value:i64}`,
		"producer.able": `package producer
import collisions.contracts.{Score,Value,Bounded,Leaf,make,inspect}
import collisions.values.{Key}
private impl Score for Key {fn score(self:Self)->i64 {self.value}}
fn force()->i64 {value:Bounded Key:=Leaf {value:Key {value:1_i64}};inspect(make(Key {value:7_i64}))}`,
		"main.able": `package main
import collisions.contracts.{Value,Leaf,inspect}
import collisions.values.{Key}
import collisions.producer.{force}
fn main() {print(force());plain:Value Key:=Leaf {value:Key {value:9_i64}};print(inspect(plain))}`,
	})
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("private union proof escaped its layout: %v", err)
	}
	main := `package main
import collisions.contracts.{Bounded,Leaf}
import collisions.values.{Key}
import collisions.producer.{force}
fn main() {print(force());plain:Bounded Key:=Leaf {value:Key {value:9_i64}};print(plain)}`
	if err := os.WriteFile(entry, []byte(main), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("cached bounded union authorized a fresh caller: %v", err)
	}
}

func TestConstrainedImplementationSelfRetainsNominalArguments(t *testing.T) {
	source := `interface Score for T {fn score(self:Self)->i64}
interface Rebuild for T {fn rebuild(self:Self)->Self}
struct Key {value:i64}
impl Score for Key {fn score(self:Self)->i64 {self.value}}
struct Leaf T {value:T}
struct Missing {}
union Value T = Missing | Leaf T
struct Envelope T where T:Score {payload:Value T}
impl Rebuild for Envelope T where T:Score {fn rebuild(self:Self)->Self {Envelope {payload:self.payload}}}
fn make<T:Score>(v:T)->Envelope T {Envelope {payload:Leaf {value:v}}}
fn inspect<T:Score>(box:Envelope T)->i64 {box.payload match {case Leaf {value::v}=>v.score(),case _=>0_i64}}
fn main() {print(inspect(make(Key {value:9_i64}).rebuild()))}`
	if got := runJar(t, graalJava(t), compileJar(t, "union_impl_self.able", source)); got != "9\n" {
		t.Fatalf("constrained nominal Self: %q", got)
	}
}

func TestReturnedUnionAlternativeSuppliesNestedArrayContext(t *testing.T) {
	source := `struct Empty {}
struct Branch T {items:Array T}
union Tree T = Empty | Branch T
struct Out T {tree:Tree T}
fn build<T>(value:T)->Out T {
 items:=Array.with_capacity(2)
 loop {items.push(value);break}
 return Out {tree:Branch {items:items}}
}
fn main() {result:=build(255_u8);result.tree match {case Branch {items}=>print(items[0]),case _=>print(0)}}`
	if got := runJar(t, graalJava(t), compileJar(t, "union_array_context.able", source)); got != "255\n" {
		t.Fatalf("returned union array context: %q", got)
	}
}

func TestArrayWriteInferenceKeepsScopeAndRuntimeOrder(t *testing.T) {
	source := `fn main() {
 calls:=0_i64
 next:=fn()->i64 {calls=calls+1_i64;calls}
 items:=Array.with_capacity(2)
 do {items:=["shadow"];items.push("other");print(items.len())}
 items.push(next())
 print(calls);print(items[0])
 empty:=[];empty.push(7_i64);print(empty[0])
}`
	if got := runJar(t, graalJava(t), compileJar(t, "array_write_scope.able", source)); got != "2\n1\n1\n7\n" {
		t.Fatalf("array inference scope/order: %q", got)
	}
	for _, source := range []string{
		`fn main() {items:=Array.new();do {items:=["shadow"];items.push("other")};print(items.len())}`,
		`fn main() {items:Array i64:=[];items.push("wrong")}`,
	} {
		if _, err := compileSource("invalid_array_write_scope.able", []byte(source)); err == nil {
			t.Fatalf("invalid array inference accepted: %s", source)
		}
	}
}

// The spawned body uses a local declared after the array, so only its final
// struct literal can type the elements when the array is declared.
func TestArrayWriteInferenceFromLaterSpawnedStruct(t *testing.T) {
	source := `struct R {n:i32}
fn main() {
 handles:=Array.new()
 depth:=1
 loop {
  if depth>3 {break}
  worker:=depth
  handles.push(spawn {doubled:=worker .<< 1;R {n:doubled}})
  depth=depth+1
 }
 total:=0
 for handle in handles {total=total+(handle.value()!! as R).n}
 print(total)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "array_spawn_tail.able", source)); got != "12\n" {
		t.Fatalf("array inferred from spawned struct: %q", got)
	}
}

func TestGenericUnionMembersInferThroughOtherArgumentsAndResults(t *testing.T) {
	source := `struct Empty {}
struct Leaf T {value:T}
union Value T = Empty | Leaf T
fn choose<T>(value:Value T,fallback:T)->T {value match {case Leaf {value::v}=>v,case _=>fallback}}
fn keep<T>(value:Value T)->Value T {value}
fn empty()->Value i64 {keep(Empty {})}
fn main() {print(choose(Empty {},9_i64));print(choose(Leaf {value:11_i64},0_i64));print(empty() match {case Empty {}=>true,case _=>false})}`
	if got := runJar(t, graalJava(t), compileJar(t, "union_argument_context.able", source)); got != "9\n11\ntrue\n" {
		t.Fatalf("union argument/result inference: %q", got)
	}
	for _, source := range []string{
		`struct Empty {};struct Leaf T {value:T};union Value T = Empty | Leaf T;fn keep<T>(value:Value T)->Value T {value};fn main() {print(keep(Empty {}))}`,
		`struct Empty {};struct Leaf T {value:T};union Value T = Empty | Leaf T;fn use<T>(value:Value T,fallback:T)->T {fallback};fn main() {print(use(true,9_i64))}`,
	} {
		if _, err := compileSource("invalid_union_argument.able", []byte(source)); err == nil {
			t.Fatalf("invalid union argument accepted: %s", source)
		}
	}
}
