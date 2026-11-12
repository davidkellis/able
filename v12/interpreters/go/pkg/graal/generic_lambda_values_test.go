package graal

import (
	"strings"
	"testing"
)

func TestGenericClosureReassignmentAndJoins(t *testing.T) {
	source := `fn use<F>(f:F)->i32 {f(9_i32)}
fn main() {
 count:=0
 f:=fn<T>(value:T)->T {count+=1;value}
 old:=f
 print(f(7));print(f("first"))
 f=fn<U>(item:U)->U {count+=10;item}
 print(f(true));print(f(8_i64));print(count)
 print(old("old"));print(count)
 view:(i32)->i32:=f
 f=old
 print(view(3));print(count)
 joined:=if true {f} else {fn<V>(v:V)->V {v}}
 print(joined("joined"));print(use(joined))
 callbacks:=[f,fn<W>(w:W)->W {w}]
 print((callbacks[1] or {err=>raise err})(17_i64))
 inferred:=fn<X>(x:X) {x}
 inferred=fn<Y>(y:Y) {y}
 print(inferred("inferred"))
}`
	want := "7\nfirst\ntrue\n8\n22\nold\n23\n3\n33\njoined\n9\n17\ninferred\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generic_values.able", source)); got != want {
		t.Fatalf("generic values: %q, want %q", got, want)
	}
}

func TestGenericClosureSharedValueFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/07_18_polymorphic_closure_values/main.able",
		"7\nfirst\ntrue\n8\n22\nold\n23\n3\n33\njoined\n9\n17\ninferred\n")
}

func TestGenericClosureSchemeRejectsDifferentSignatures(t *testing.T) {
	for _, source := range []string{
		`fn main(){f:=fn<T>(x:T)->T {x};f=fn<U>(x:U)->String {"bad"};f(7)}`,
		`fn main(){f:=fn<T,U>(x:T,y:U)->T {x};f=fn<A,B>(x:A,y:B)->B {y};f(7,"bad")}`,
		`fn main(){f:=fn<T>(x:T)->?i32 {nil};f=fn<U>(x:U)->!i32 {0};f(7)}`,
		`interface A {fn a(self:Self)->i32};interface B {fn b(self:Self)->i32};fn main(){f:=fn<T:A>(x:T)->i32 {x.a()};f=fn<U:B>(x:U)->i32{x.b()}}`,
	} {
		if _, err := compileSource("bad_generic_values.able", []byte(source)); err == nil {
			t.Fatalf("different callable schemes accepted: %s", source)
		}
	}
}

func TestGenericClosureClosesTransitiveFunctionAndGeneratorDemands(t *testing.T) {
	source := `fn identity<T>(x:T)->T {x}
fn wrap<T>(x:T) {return fn<U>(other:U)->T {identity(x)}}
fn main() {
 factory:=fn<T>(x:T) {wrap(x)}
 f:=factory(7_i32)
 print(f("text"))
 iterator:=fn<T>(x:T) {Iterator {gen=>gen.yield(identity(x))}}
 it:=iterator(9_i32)
 print(it.next())
 it.close()
}`
	if got := runJar(t, graalJava(t), compileJar(t, "transitive_generic_values.able", source)); got != "7\n9\n" {
		t.Fatal(got)
	}
}

func TestGenericClosureImportedNestedFactoryAndCallerProof(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contract.able": `package contract
struct Box {value:i64}
interface Score {fn score(self:Self)->i64}`,
		"producer.able": `package producer
import collisions.contract.{Score}
private fn adjust(value:i64)->i64 {value+1000_i64}
fn make(offset:i64) {
 outer:=fn() {return fn<T:Score>(value:T)->i64 {adjust(value.score())+offset}}
 return outer()
}
fn second(offset:i64) {return fn<U>(value:U)->i64 where U:Score {adjust(value.score())+offset}}`,
		"main.able": `import collisions.contract.{Box,Score}
import collisions.producer
private impl Score for Box {fn score(self:Self)->i64 {self.value+100_i64}}
fn main(){f:=producer.make(3_i64);print(f(Box {value:7_i64}));f=producer.second(4_i64);print(f(Box {value:7_i64}))}`,
	})
	runImplementationEntry(t, entry, "1110\n1111\n")
}

func TestGenericClosureProjectionNormalizesVoidCarrier(t *testing.T) {
	source := `fn main(){f:=fn<T>(x:T)->T {x};g:(void)->void:=f;g(void);print("void")}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_void_carrier.able", source)); got != "void\n" {
		t.Fatal(got)
	}
}

func TestGenericClosureInferenceDoesNotAcceptContradictoryScheme(t *testing.T) {
	_, err := compileSource("contradictory_scheme.able", []byte(`fn main(){f:=fn<T>(x:T)->T{x};g:=fn<U>(x:U){if true {return "wrong"};x};f=g;f(7)}`))
	if err == nil || (!strings.Contains(err.Error(), "does not match") && !strings.Contains(err.Error(), "invariant")) {
		t.Fatalf("contradictory inferred scheme: %v", err)
	}
}
