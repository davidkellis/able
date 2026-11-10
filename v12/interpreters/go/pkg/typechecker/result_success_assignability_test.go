package typechecker

import "testing"

func TestResultSuccessValuesInArgumentAndBindingContexts(t *testing.T) {
	boolean := PrimitiveType{Kind: PrimitiveBool}
	text := PrimitiveType{Kind: PrimitiveString}
	optional := NullableType{Inner: boolean}
	result := func(success Type) Type {
		return AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{success}}
	}
	for _, test := range []struct {
		name     string
		from, to Type
		want     bool
	}{
		{"bool success", boolean, result(boolean), true},
		{"nullable success", boolean, result(optional), true},
		{"nil success", PrimitiveType{Kind: PrimitiveNil}, result(optional), true},
		{"wrong success", text, result(boolean), false},
		{"result remains fallible", result(boolean), boolean, false},
		{"array elements invariant", ArrayType{Element: boolean}, ArrayType{Element: result(boolean)}, false},
		{"callback parameter invariant", FunctionType{Params: []Type{boolean}, Return: boolean}, FunctionType{Params: []Type{result(boolean)}, Return: boolean}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := typeAssignable(test.from, test.to); got != test.want {
				t.Fatalf("%s assignable to %s = %v, want %v", typeName(test.from), typeName(test.to), got, test.want)
			}
		})
	}
}
