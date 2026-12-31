package graal

import (
	"strings"
	"testing"
)

func TestConstructorInterfaceUsesConcreteNominalTranslation(t *testing.T) {
	source := `
interface Transform A for M _ {
 fn first(self:M A)->A
 fn map<B>(self:M A, f:A->B)->M B
 fn copy(self:M A)->Self A {self}
 fn twice(self:M A)->A {self.first()}
}

struct Basket T {value:T}
impl Transform A for Basket {
 fn first(self:Self)->A {self.value}
 fn map<B>(self:Self, f:A->B)->Self B {Basket B {value:f(self.value)}}
}
fn main() {
 x:=Basket i64 {value:7_i64}
 print(x.first());print(x.copy().twice())
 y:=x.map(fn(n:i64)->String { if n == 7_i64 {"value 7"} else {"bad"} })
 print(y.first());print(y.copy().twice())
}
`
	if got := runJar(t, graalJava(t), compileJar(t, "constructor_nominal.able", source)); got != "7\n7\nvalue 7\nvalue 7\n" {
		t.Fatalf("constructor translation: %q", got)
	}
}

func TestConstructorInterfaceInheritedDefaultsAndPartialTarget(t *testing.T) {
	source := `
interface Read A for Self {fn read(self:Self)->A}
interface Transform A for C _ : Read A {
 fn map<B>(self:C A, f:A->B)->C B
 fn first(self:C A)->A {self.read()}
 fn copy(self:C A)->Self A {self}
}
struct Pair K V {key:K,value:V}
impl Transform A for Pair String {
 fn read(self:Self)->A {self.value}
 fn map<B>(self:Self,f:A->B)->Self B {Pair String B {key:self.key,value:f(self.value)}}
}
fn main() {
 x:=Pair String i64 {key:"key",value:9_i64}
 print(x.first());print(x.copy().key)
 y:=x.map(fn(n:i64)->bool {n == 9_i64})
 print(y.first());print(y.copy().key)
}
`
	if got := runJar(t, graalJava(t), compileJar(t, "constructor_partial.able", source)); got != "9\nkey\ntrue\nkey\n" {
		t.Fatalf("partial constructor: %q", got)
	}
}

func TestConstructorInterfaceDoesNotApplyOrdinaryGenericParameters(t *testing.T) {
	for _, source := range []string{
		`fn apply<F,T>(x:F T)->void {} fn main() {apply(1)}`,
		`struct Box T {value:T} fn use<T>(value:T)->void {} fn main() {use<Box>(1)}`,
	} {
		if _, err := compileSource("constructor_invalid.able", []byte(source)); err == nil {
			t.Fatalf("accepted an ordinary constructor argument: %s", source)
		}
	}
}

func TestConstructorInterfaceRejectsIncorrectResultFamily(t *testing.T) {
	source := `interface Transform A for M _ {fn map<B>(self:M A,f:A->B)->M B}
struct Basket T {value:T}
struct Other T {value:T}
impl Transform A for Basket {fn map<B>(self:Self,f:A->B)->Other B {Other B {value:f(self.value)}}}
fn main() {x:=Basket i64 {value:7_i64};x.map(fn(n:i64)->bool {true})}`
	if _, err := compileSource("constructor_wrong_result.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "return type expected") {
		t.Fatalf("wrong constructor return accepted or wrong diagnostic: %v", err)
	}
}
