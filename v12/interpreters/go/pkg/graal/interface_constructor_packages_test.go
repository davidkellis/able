package graal

import "testing"

func TestConstructorInterfaceSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/10_33_constructor_interfaces/main.able", "7\n7\nvalue 7\nvalue 7\n")
}

func TestConstructorInterfaceRetainsDeclarationScopeAndNominalIdentity(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
interface Transform A for M _ {
 fn read(self:M A)->A
 fn map<B>(self:M A,f:A->B)->M B
 fn copy(self:M A)->Self A {self}
}
struct Crate T {value:T}
impl Transform A for Crate {
 fn read(self:Self)->A {self.value}
 fn map<B>(self:Self,f:A->B)->Self B {Crate B {value:f(self.value)}}
}`,
		"main.able": `package main
import collisions.contracts.{Transform::Convert,Crate::Parcel}
struct Crate T {other:T}
interface Transform A for T {fn unrelated(self:Self)->bool}
fn main() {
 original:=Parcel i64 {value:6_i64}
 changed:=original.map(fn(n:i64)->String {if n==6_i64 {"captured"} else {"bad"}})
 print(changed.copy().read())
 changed match {case local:Crate String=>print("wrong family"),case foreign:Parcel String=>print(foreign.value),case _=>print("missing")}
}`,
	})
	runImplementationEntry(t, entry, "captured\ncaptured\n")
}

func TestConstructorIteratorUsesDefiningSentinelWithoutCallerImport(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.collections.deque.{Deque}
struct IteratorEnd {unrelated:bool}
fn main() {
 values:Deque i64=Deque.new()
 values.push_back(7_i64);values.push_back(11_i64)
 for value in values {print(value)}
}`})
	runImplementationEntry(t, entry, "7\n11\n")
}
