package typechecker

import (
	"strings"
	"testing"
)

func TestNominalIterationUsesVisibleGenericImplementation(t *testing.T) {
	integer := IntegerType{Suffix: "i32"}
	param := TypeParameterType{ParameterName: "Value"}
	box := StructType{StructName: "Cursor", TypeParams: []GenericParamSpec{{Name: "Value"}}}
	subject := AppliedType{Base: box, Arguments: []Type{integer}}
	for _, name := range []string{"Iterator", "Iterable"} {
		t.Run(name, func(t *testing.T) {
			c := New()
			iface := InterfaceType{InterfaceName: name, TypeParams: []GenericParamSpec{{Name: "T"}}}
			c.global.Define(name, iface)
			spec := ImplementationSpec{InterfaceName: name, Interface: iface, Target: AppliedType{Base: box, Arguments: []Type{param}}, TypeParams: []GenericParamSpec{{Name: "Value"}}, InterfaceArgs: []Type{param}}
			c.implementations = []ImplementationSpec{spec}
			for _, typ := range []Type{subject, AliasType{AliasName: "Ints", Target: subject}} {
				element, ok, detail := c.checkedIterableElement(typ)
				if !ok || detail != "" || !typesEquivalentForSignature(element, integer) {
					t.Fatalf("lost nominal element: %v %v %s", element, ok, detail)
				}
			}
			spec.ImplName = "OnlyExplicit"
			c.implementations = []ImplementationSpec{spec}
			if _, ok, _ := c.checkedIterableElement(subject); ok {
				t.Fatal("named implementation selected implicitly")
			}
			c.implementations = nil
			if _, ok, _ := c.checkedIterableElement(subject); ok {
				t.Fatal("nominal type accepted without protocol evidence")
			}
		})
	}
}

func TestNominalIterationRetainsSpecificityAndAmbiguity(t *testing.T) {
	c := New()
	iface := InterfaceType{InterfaceName: "Iterator", TypeParams: []GenericParamSpec{{Name: "T"}}}
	c.global.Define("Iterator", iface)
	subject := StructType{StructName: "Cursor"}
	integer := IntegerType{Suffix: "i32"}
	text := PrimitiveType{Kind: PrimitiveString}
	concrete := ImplementationSpec{InterfaceName: "Iterator", Interface: iface, Target: subject, InterfaceArgs: []Type{integer}}
	generic := ImplementationSpec{InterfaceName: "Iterator", Interface: iface, Target: TypeParameterType{ParameterName: "Any"}, TypeParams: []GenericParamSpec{{Name: "Any"}}, InterfaceArgs: []Type{text}}
	c.implementations = []ImplementationSpec{generic, concrete}
	element, ok, detail := c.checkedIterableElement(subject)
	if !ok || detail != "" || !typesEquivalentForSignature(element, integer) {
		t.Fatalf("wrong specific element: %v %v %s", element, ok, detail)
	}
	duplicate := concrete
	duplicate.InterfaceArgs = []Type{text}
	c.implementations = []ImplementationSpec{concrete, duplicate}
	if _, ok, detail := c.checkedIterableElement(subject); ok || !strings.Contains(strings.ToLower(detail), "ambiguous") {
		t.Fatalf("ambiguous protocols accepted: %v %s", ok, detail)
	}
}

func TestNominalIterationChecksImplementationConstraints(t *testing.T) {
	c := New()
	iface := InterfaceType{InterfaceName: "Iterable", TypeParams: []GenericParamSpec{{Name: "T"}}}
	required := InterfaceType{InterfaceName: "Readable"}
	c.global.Define("Iterable", iface)
	c.global.Define("Readable", required)
	integer := IntegerType{Suffix: "i32"}
	param := TypeParameterType{ParameterName: "T"}
	box := StructType{StructName: "Cursor", TypeParams: []GenericParamSpec{{Name: "T"}}}
	subject := AppliedType{Base: box, Arguments: []Type{integer}}
	spec := ImplementationSpec{InterfaceName: "Iterable", Interface: iface, Target: AppliedType{Base: box, Arguments: []Type{param}}, TypeParams: []GenericParamSpec{{Name: "T"}}, InterfaceArgs: []Type{param}, Obligations: []ConstraintObligation{{Subject: param, TypeParam: "T", Constraint: required}}}
	c.implementations = []ImplementationSpec{spec}
	if _, ok, _ := c.checkedIterableElement(subject); ok {
		t.Fatal("unsatisfied constraint supplied iteration evidence")
	}
}

func TestNominalIterationRetainsRenamedProtocolDeclaration(t *testing.T) {
	c := New()
	iface := InterfaceType{InterfaceName: "Iterator", TypeParams: []GenericParamSpec{{Name: "T"}}}
	c.global.Define("Walk", iface)
	c.global.Define("Iterator", StructType{StructName: "Unrelated"})
	subject := StructType{StructName: "Cursor"}
	integer := IntegerType{Suffix: "i32"}
	c.implementations = []ImplementationSpec{{InterfaceName: "Iterator", Interface: iface, Target: subject, InterfaceArgs: []Type{integer}}}
	element, ok, detail := c.checkedIterableElement(subject)
	if !ok || detail != "" || !typesEquivalentForSignature(element, integer) {
		t.Fatalf("renamed nominal protocol lost: %v %v %s", element, ok, detail)
	}
}

func TestImplementationValidationRetainsRenamedProtocolDeclaration(t *testing.T) {
	c := New()
	iface := InterfaceType{InterfaceName: "Iterator", Methods: map[string]FunctionType{"next": {Return: IntegerType{Suffix: "i32"}}}}
	c.global.Define("Walk", iface)
	c.implementations = []ImplementationSpec{{InterfaceName: "Iterator", Interface: iface, Target: StructType{StructName: "Cursor"}}}
	diagnostics := c.validateImplementations()
	if len(diagnostics) != 1 || !strings.Contains(diagnostics[0].Message, "missing method 'next'") {
		t.Fatalf("aliased implementation skipped validation: %v", diagnostics)
	}
}
