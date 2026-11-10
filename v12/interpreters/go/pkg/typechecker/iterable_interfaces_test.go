package typechecker

import "testing"

func TestInterfaceIterationFollowsAppliedBasesAndAliases(t *testing.T) {
	parameter := func(name string) Type { return TypeParameterType{ParameterName: name} }
	iterator := InterfaceType{InterfaceName: "Iterator", TypeParams: []GenericParamSpec{{Name: "T"}}}
	derived := InterfaceType{InterfaceName: "Window", TypeParams: []GenericParamSpec{{Name: "K"}, {Name: "V"}}, Bases: []Type{
		AppliedType{Base: iterator, Arguments: []Type{ArrayType{Element: parameter("V")}}},
	}}
	outer := InterfaceType{InterfaceName: "Reader", TypeParams: []GenericParamSpec{{Name: "Value"}, {Name: "Key"}}, Bases: []Type{
		AppliedType{Base: derived, Arguments: []Type{parameter("Key"), parameter("Value")}},
	}}
	integer := IntegerType{Suffix: "i32"}
	text := PrimitiveType{Kind: PrimitiveString}
	for _, typ := range []Type{
		AppliedType{Base: derived, Arguments: []Type{text, integer}},
		AppliedType{Base: outer, Arguments: []Type{integer, text}},
		AliasType{AliasName: "Readable", Target: AppliedType{Base: outer, Arguments: []Type{integer, text}}},
	} {
		element, ok := iterableElementType(typ)
		array, arrayOK := element.(ArrayType)
		if !ok || !arrayOK || typeName(array.Element) != typeName(integer) {
			t.Fatalf("iteration element for %s: %v, %v", typeName(typ), element, ok)
		}
		base := AppliedType{Base: iterator, Arguments: []Type{ArrayType{Element: integer}}}
		if !typeAssignable(typ, base) {
			t.Fatalf("derived value cannot upcast to %s", typeName(base))
		}
		if typeAssignable(typ, AppliedType{Base: iterator, Arguments: []Type{ArrayType{Element: text}}}) ||
			typeAssignable(ArrayType{Element: typ}, ArrayType{Element: base}) ||
			typeAssignable(FunctionType{Return: typ}, FunctionType{Return: base}) {
			t.Fatal("base conversion weakened generic invariance")
		}
	}
	if _, ok := iterableElementType(InterfaceType{InterfaceName: "Unrelated", Methods: map[string]FunctionType{"next": {Return: integer}}}); ok {
		t.Fatal("a method name supplied unrelated nominal protocol evidence")
	}
}
