package graal

import (
	"strings"
	"testing"
)

func TestConstructorImplementationCannotStrengthenMethodObligations(t *testing.T) {
	source := `interface Required for Self {fn mark(self:Self)->bool}
interface Read A for F _ {fn read(self:F A)->A}
struct Item T {value:T}
impl Read A for Item {fn read(self:Self)->A where Self A:Required {self.value}}
fn main() {x:=Item i64 {value:7_i64};print(x.read())}`
	if _, err := compileSource("constructor_extra_constraint.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "constructor where clause does not match") {
		t.Fatalf("strengthened constructor method: %v", err)
	}
}

func TestConstructorImplementationKeepsAlphaEquivalentMethodObligations(t *testing.T) {
	source := `interface Marker for Self {fn mark(self:Self)->bool}
interface Transform A for F _ {fn map<B>(self:F A,f:A->B)->F B where F B:Marker}
struct Item T {value:T}
impl Marker for Item T {fn mark(self:Self)->bool {true}}
impl Transform A for Item {
 fn map<U>(self:Self,f:A->U)->Self U where Self U:Marker {Item U {value:f(self.value)}}
}
fn main() {x:=Item i64 {value:7_i64};y:=x.map(fn(n:i64)->bool {n==7_i64});print(y.value)}`
	if got := runJar(t, graalJava(t), compileJar(t, "constructor_equivalent_constraints.able", source)); got != "true\n" {
		t.Fatalf("equivalent constructor obligation: %q", got)
	}
}
