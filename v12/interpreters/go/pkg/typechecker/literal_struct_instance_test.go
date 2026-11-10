package typechecker

import "testing"

func TestLiteralStructInstanceRetainsGenericAliasFields(t *testing.T) {
	definition := StructType{StructName: "Declared", TypeParams: []GenericParamSpec{{Name: "A"}, {Name: "B"}},
		Fields: map[string]Type{"first": TypeParameterType{ParameterName: "A"}, "second": TypeParameterType{ParameterName: "B"}}}
	alias := AliasType{TypeParams: []GenericParamSpec{{Name: "K"}, {Name: "V"}},
		Target: AppliedType{Base: definition, Arguments: []Type{TypeParameterType{ParameterName: "V"}, TypeParameterType{ParameterName: "K"}}}}
	instance, ok := literalStructInstance(alias, []Type{IntegerType{Suffix: "i64"}, PrimitiveType{Kind: PrimitiveString}})
	if !ok || instance.StructName != "Declared" || instance.Fields["first"].Name() != (PrimitiveType{Kind: PrimitiveString}).Name() || instance.Fields["second"].Name() != (IntegerType{Suffix: "i64"}).Name() {
		t.Fatalf("literal alias field shape: %#v", instance)
	}
}
