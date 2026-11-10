package typechecker

import (
	"able/interpreter-go/pkg/ast"
	"testing"
)

func TestDerivedIterationSubstitutesConcreteSelfRecursively(t *testing.T) {
	c := New()
	self := TypeParameterType{ParameterName: "Self"}
	subject := StructType{StructName: "Cursor"}
	primitive := IntegerType{Suffix: "i32"}
	for _, element := range []Type{self, ArrayType{Element: self}, NullableType{Inner: self},
		FutureType{Result: self}, FunctionType{Params: []Type{self}, Return: self},
		AppliedType{Base: StructType{StructName: "Pair"}, Arguments: []Type{primitive, self}}} {
		base := InterfaceType{InterfaceName: "Iterator", TypeParams: []GenericParamSpec{{Name: "T"}}}
		derived := InterfaceType{InterfaceName: "Derived", Bases: []Type{AppliedType{Base: base, Arguments: []Type{element}}}}
		c.implementations = []ImplementationSpec{{InterfaceName: "Derived", Interface: derived, Target: subject}}
		actual, ok, detail := c.checkedIterableElement(subject)
		expected := substituteType(element, map[string]Type{"Self": subject})
		if !ok || detail != "" || !typesEquivalentForSignature(actual, expected) {
			t.Fatalf("recursive Self: %v %v %s; want %v", actual, ok, detail, expected)
		}
	}
}

func TestDerivedIterationRetainsSelfConstructorApplication(t *testing.T) {
	c := New()
	integer := IntegerType{Suffix: "i32"}
	base := StructType{StructName: "Cursor", TypeParams: []GenericParamSpec{{Name: "T"}}}
	c.global.Define("Cursor", base)
	subject := AppliedType{Base: base, Arguments: []Type{integer}}
	protocol := InterfaceType{InterfaceName: "Iterator", TypeParams: []GenericParamSpec{{Name: "T"}}}
	derived := InterfaceType{InterfaceName: "Derived", TypeParams: []GenericParamSpec{{Name: "A"}},
		SelfTypePattern: ast.Gen(ast.Ty("C"), ast.WildT()),
		Bases: []Type{AppliedType{Base: protocol, Arguments: []Type{
			AppliedType{Base: TypeParameterType{ParameterName: "Self"}, Arguments: []Type{TypeParameterType{ParameterName: "A"}}},
		}}},
	}
	c.implementations = []ImplementationSpec{{InterfaceName: "Derived", Interface: derived, Target: base, InterfaceArgs: []Type{integer}}}
	actual, ok, detail := c.checkedIterableElement(subject)
	if !ok || detail != "" || !typesEquivalentForSignature(actual, subject) {
		t.Fatalf("constructor Self: %v %v %s; want %v", actual, ok, detail, subject)
	}
}

func TestDerivedIterationKeepsExistentialSelfAbstract(t *testing.T) {
	c := New()
	self := TypeParameterType{ParameterName: "Self"}
	protocol := InterfaceType{InterfaceName: "Iterator", TypeParams: []GenericParamSpec{{Name: "T"}}}
	derived := InterfaceType{InterfaceName: "Derived", Bases: []Type{AppliedType{Base: protocol, Arguments: []Type{self}}}}
	actual, ok, _ := c.checkedIterableElement(derived)
	if !ok || !typesEquivalentForSignature(actual, self) {
		t.Fatalf("existential Self was made concrete: %v %v", actual, ok)
	}
}
