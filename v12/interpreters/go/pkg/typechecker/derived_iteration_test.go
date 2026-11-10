package typechecker

import (
	"strings"
	"testing"
)

func derivedIterationContext(protocol string) (*Checker, Type, Type, ImplementationSpec) {
	c := New()
	integer := IntegerType{Suffix: "i32"}
	param := TypeParameterType{ParameterName: "T"}
	box := StructType{StructName: "Cursor", TypeParams: []GenericParamSpec{{Name: "T"}}}
	subject := AppliedType{Base: box, Arguments: []Type{integer}}
	base := InterfaceType{InterfaceName: protocol, TypeParams: []GenericParamSpec{{Name: "Element"}}}
	read := InterfaceType{InterfaceName: "Read", TypeParams: []GenericParamSpec{{Name: "K"}, {Name: "V"}}, Bases: []Type{
		AppliedType{Base: base, Arguments: []Type{ArrayType{Element: TypeParameterType{ParameterName: "V"}}}},
	}}
	indirect := InterfaceType{InterfaceName: "Indirect", TypeParams: []GenericParamSpec{{Name: "X"}, {Name: "Y"}}, Bases: []Type{
		AppliedType{Base: read, Arguments: []Type{TypeParameterType{ParameterName: "Y"}, TypeParameterType{ParameterName: "X"}}},
	}}
	c.global.Define("RenamedProtocol", base)
	c.global.Define(protocol, StructType{StructName: "HiddenOriginal"})
	spec := ImplementationSpec{InterfaceName: "Indirect", Interface: indirect, TypeParams: []GenericParamSpec{{Name: "T"}}, Target: AppliedType{Base: box, Arguments: []Type{param}}, InterfaceArgs: []Type{param, PrimitiveType{Kind: PrimitiveString}}}
	c.implementations = []ImplementationSpec{spec}
	return c, subject, ArrayType{Element: integer}, spec
}

func TestDerivedNominalIterationSubstitutesEveryBase(t *testing.T) {
	for _, protocol := range []string{"Iterator", "Iterable"} {
		t.Run(protocol, func(t *testing.T) {
			c, subject, want, _ := derivedIterationContext(protocol)
			for _, typ := range []Type{subject, AliasType{AliasName: "RenamedCursor", Target: subject}} {
				element, ok, detail := c.checkedIterableElement(typ)
				if !ok || detail != "" || !typesEquivalentForSignature(element, want) {
					t.Fatalf("derived element: %v %v %s; want %v", element, ok, detail, want)
				}
			}
		})
	}
}

func TestDerivedNominalIterationRequiresVisibleImplicitEvidence(t *testing.T) {
	c, subject, _, spec := derivedIterationContext("Iterator")
	spec.ImplName = "ExplicitOnly"
	c.implementations = []ImplementationSpec{spec}
	if _, ok, _ := c.checkedIterableElement(subject); ok {
		t.Fatal("named derived implementation selected implicitly")
	}
	c.implementations = nil
	if _, ok, _ := c.checkedIterableElement(subject); ok {
		t.Fatal("missing derived implementation accepted")
	}
	spec.ImplName = ""
	spec.Obligations = []ConstraintObligation{{Subject: TypeParameterType{ParameterName: "T"}, TypeParam: "T", Constraint: InterfaceType{InterfaceName: "Readable"}}}
	c.implementations = []ImplementationSpec{spec}
	if _, ok, _ := c.checkedIterableElement(subject); ok {
		t.Fatal("unsatisfied derived implementation constraint accepted")
	}
}

func TestDerivedNominalIterationRetainsSelectionAndAmbiguity(t *testing.T) {
	c, subject, want, spec := derivedIterationContext("Iterator")
	base := InterfaceType{InterfaceName: "Iterator", TypeParams: []GenericParamSpec{{Name: "Element"}}}
	generic := ImplementationSpec{InterfaceName: "Iterator", Interface: base, Target: TypeParameterType{ParameterName: "Any"}, TypeParams: []GenericParamSpec{{Name: "Any"}}, InterfaceArgs: []Type{PrimitiveType{Kind: PrimitiveString}}}
	c.implementations = []ImplementationSpec{generic, spec}
	element, ok, detail := c.checkedIterableElement(subject)
	if !ok || detail != "" || !typesEquivalentForSignature(element, want) {
		t.Fatalf("specific derived element: %v %v %s", element, ok, detail)
	}
	duplicate := spec
	duplicate.InterfaceArgs = []Type{PrimitiveType{Kind: PrimitiveString}, IntegerType{Suffix: "i32"}}
	c.implementations = []ImplementationSpec{spec, duplicate}
	if _, ok, detail := c.checkedIterableElement(subject); ok || !strings.Contains(strings.ToLower(detail), "ambiguous") {
		t.Fatalf("derived ambiguity lost: %v %s", ok, detail)
	}
}
