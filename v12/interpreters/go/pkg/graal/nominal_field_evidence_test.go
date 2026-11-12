package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNominalFieldRetainsCallerEvidence(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"package.yml": "name: nominal_scope\n",
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Crate T where T:Score {value:T}
methods Crate T where T:Score {
 fn of(value:T)->Crate T {Crate {value:value}}
 fn read(self:Self)->i64 {self.value.score()}
}`,
		"main.able": `package main
import collisions.contracts.{Score::LibraryScore,Crate}
interface Score for T {fn unrelated(self:Self)->bool}
struct Key {value:i64}
impl LibraryScore for Key {fn score(self:Self)->i64 {self.value}}
type Wrapped = Crate Key
fn consume(value:Wrapped)->i64 {value.read()}
fn main() {
 direct:Crate Key:=Crate {value:Key {value:7_i64}}
 built:Wrapped:=Crate.of(Key {value:9_i64})
 print(consume(direct));print(consume(built))
}`,
	})
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "nominal_scope.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "7\n9\n" {
		t.Fatalf("nominal caller bounds: %q", got)
	}
}

func TestNominalNestedFieldsAndPatternsRetainIndependentEvidence(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
interface Left for T {fn left(self:Self)->i64}
interface Right for T {fn right(self:Self)->i64}
struct Cell T {value:T}
struct Pair A B {first:Cell A,second:Cell B,items:Array A}
fn inspect<X:Left,Y:Right>(pair:Pair X Y)->i64 {
 alias:=pair
 {first::first,second::second,items::items}:=alias
 sum:=first.value.left()+second.value.right()
 for item in items {sum=sum+item.left()}
 sum
}
methods Pair A B where A:Left,B:Right {
 fn read(self:Self)->i64 {inspect(self)}
}`,
		"main.able": `package main
import collisions.contracts.{Left,Right,Cell,Pair,inspect}
struct Key {value:i64}
private impl Left for Key {fn left(self:Self)->i64 {self.value}}
private impl Right for Key {fn right(self:Self)->i64 {10_i64*self.value}}
fn main() {
 pair:Pair Key Key:=Pair {
 first:Cell {value:Key {value:1_i64}},
 second:Cell {value:Key {value:2_i64}},
 items:[Key {value:3_i64},Key {value:4_i64}]
 }
 print(inspect(pair));print(pair.read())
}`,
	})
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "nested_evidence.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "28\n28\n" {
		t.Fatalf("independent field evidence: %q", got)
	}
}

func TestNominalFieldSpecializationsKeepPrivateChoicesSeparate(t *testing.T) {
	files := map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Cell T {value:T}
fn inspect<T:Score>(cell:Cell T)->i64 {cell.value.score()}
methods Cell U where U:Score {
 fn read(self:Self)->i64 {self.value.score()}
}
fn produce<T:Score>(value:T)->Cell T {Cell {value:value}}`,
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
		files[name+".able"] = "package " + name + "\n" + `import collisions.contracts.{Cell,Score,inspect,produce}
import collisions.values.{Key}
private impl Score for Key {fn score(self:Self)->i64 {` + result + `}}
fn test()->i64 {
 cell:=produce(Key {value:7_i64})
 inspect(cell)+cell.read()
}`
	}
	entry := writeReexportPackage(t, files)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "private_fields.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "14\n214\n14\n214\n" {
		t.Fatalf("private field evidence: %q", got)
	}
}

func TestNominalFieldLayoutDoesNotLeakPrivateEvidence(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Cell T {value:T}
fn produce<T:Score>(value:T)->Cell T {Cell {value:value}}`,
		"values.able": `package values
struct Key {value:i64}`,
		"producer.able": `package producer
import collisions.contracts.{Score,Cell,produce}
import collisions.values.{Key}
private impl Score for Key {fn score(self:Self)->i64 {self.value}}
fn force_specialization()->i64 {produce(Key {value:7_i64}).value.score()}`,
		"main.able": `package main
import collisions.producer.{force_specialization}
import collisions.contracts.{Cell,Score}
import collisions.values.{Key}
fn main() {
 print(force_specialization())
 plain:=Cell {value:Key {value:9_i64}}
 print(plain.value.score())
}`,
	})
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "method score") {
		t.Fatalf("private field evidence escaped through shared layout: %v", err)
	}
}

func TestNominalCallableFieldsRetainPerValueResultEvidence(t *testing.T) {
	files := map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Access T {get:T->T}
fn inspect<T:Score>(access:Access T,value:T)->i64 {access.get(value).score()}
methods Access U where U:Score {
 fn read(self:Self,value:U)->i64 {
  {get::callback}:=self
  callback(value).score()
 }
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
		files[name+".able"] = "package " + name + "\n" + `import collisions.contracts.{Access,Score,inspect}
import collisions.values.{Key}
private impl Score for Key {fn score(self:Self)->i64 {` + result + `}}
fn test()->i64 {
 access:Access Key:=Access {get:fn(value:Key)->Key {value}}
 inspect(access,Key {value:7_i64})+access.read(Key {value:7_i64})
}`
	}
	entry := writeReexportPackage(t, files)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "callable_field_evidence.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "14\n214\n14\n214\n" {
		t.Fatalf("callable field evidence: %q", got)
	}
}

func nominalFieldFactoryPackage(t *testing.T, main string) string {
	t.Helper()
	files := map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Cell T {value:T}
fn produce<T:Score>(value:T)->Cell T {Cell {value:value}}
methods Cell U where U:Score {fn read(self:Self)->i64 {self.value.score()}}`,
		"values.able": `package values
struct Key {value:i64}`,
		"main.able": `package main
import collisions.a.{make::make_a}
import collisions.b.{make::make_b}
import collisions.contracts.{Cell,Score}
` + main,
	}
	for _, name := range []string{"a", "b"} {
		result := "self.value"
		if name == "b" {
			result = "100_i64+self.value"
		}
		files[name+".able"] = "package " + name + "\n" + `import collisions.contracts.{Score,produce}
import collisions.values.{Key}
private impl Score for Key {fn score(self:Self)->i64 {` + result + `}}
fn make() {produce(Key {value:7_i64})}`
	}
	return writeReexportPackage(t, files)
}

func TestNominalInferredResultsAndSameProofJoinRetainEvidence(t *testing.T) {
	entry := nominalFieldFactoryPackage(t, `fn both<X:Score,Y:Score>(a:Cell X,b:Cell Y)->i64 {a.value.score()+b.value.score()}
fn choose()->bool {false}
fn main() {
 a:=make_a();b:=make_b();print(a.read());print(b.read());print(both(a,b))
 joined:=if choose() {make_a()} else {make_a()};print(joined.read())
}`)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "inferred_field_evidence.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "7\n107\n114\n7\n" {
		t.Fatalf("inferred nominal evidence: %q", got)
	}
}

func TestNominalConflictingEvidenceNeverSelectsTheFirstChoice(t *testing.T) {
	for _, tc := range []struct{ source, diagnostic string }{
		{`fn choose()->bool {false};fn main() {value:=if choose() {make_a()} else {make_b()};print(value.read())}`, "conflicting captured"},
		{`fn main() {value:=make_a();value=make_b();print(value.read())}`, "conflicting captured"},
		{`fn both<T:Score>(a:Cell T,b:Cell T)->i64 {a.value.score()+b.value.score()};fn main() {print(both(make_a(),make_b()))}`, "conflicting captured"},
	} {
		entry := nominalFieldFactoryPackage(t, tc.source)
		if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Fatalf("unresolved evidence must be rejected, expected %s: %v", tc.diagnostic, err)
		}
	}
}

func TestNominalInferredConstructionCopiesAndContextualCallbacks(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Cell T {value:T}
struct Access T {call:T->i64}
fn inferred<T:Score>(value:T) {Cell {value:value}}
fn copied<T:Score>(cell:Cell T) {Cell {...cell}}
fn callback<T:Score>(value:T)->Access T {Access {call:{item=>item.score()}}}
fn inspect<T:Score>(access:Access T,value:T)->i64 {access.call(value)}
`,
		"main.able": `package main
import collisions.contracts.{Score,Cell,Access,inferred,copied,callback,inspect}
struct Key {value:i64}
private impl Score for Key {fn score(self:Self)->i64 {self.value}}
fn main() {
 first:=inferred(Key {value:7_i64});second:=copied(first)
 print(second.value.score())
 access:=callback(Key {value:9_i64});print(inspect(access,Key {value:9_i64}))
}`,
	})
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "constructor_field_evidence.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "7\n9\n" {
		t.Fatalf("constructor evidence: %q", got)
	}
}

func TestNominalContextualLambdasKeepPrimitiveProofsPerSpecialization(t *testing.T) {
	files := map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Access T {call:T->i64}
fn callback<T:Score>(value:T)->Access T {Access {call:{item=>item.score()}}}
fn inspect<T:Score>(access:Access T,value:T)->i64 {access.call(value)}`,
		"main.able": `package main
import collisions.a.{test::test_a}
import collisions.b.{test::test_b}
fn main() {print(test_a());print(test_b());print(test_a());print(test_b())}`,
	}
	for _, name := range []string{"a", "b"} {
		result := "self"
		if name == "b" {
			result = "100_i64+self"
		}
		files[name+".able"] = "package " + name + "\n" + `import collisions.contracts.{Score,callback,inspect}
private impl Score for i64 {fn score(self:Self)->i64 {` + result + `}}
fn test()->i64 {access:=callback(7_i64);inspect(access,7_i64)}`
	}
	entry := writeReexportPackage(t, files)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "primitive_callback_evidence.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "7\n107\n7\n107\n" {
		t.Fatalf("primitive contextual evidence: %q", got)
	}
}
