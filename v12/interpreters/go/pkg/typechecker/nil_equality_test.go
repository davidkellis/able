package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

// Spec 14.1.5: `x == nil` is allowed for every type; the checker warns where
// the type of x has no nil.
func TestNilComparisonWarnings(t *testing.T) {
	i32 := IntegerType{Suffix: "i32"}
	for _, test := range []struct {
		typ  Type
		warn bool
	}{
		{i32, true},
		{StructType{StructName: "Box"}, true},
		{ArrayType{Element: NullableType{Inner: i32}}, true},
		{PrimitiveType{Kind: PrimitiveNil}, false},
		{NullableType{Inner: i32}, false},
		{UnionLiteralType{Members: []Type{i32, PrimitiveType{Kind: PrimitiveString}}}, true},
		{UnionLiteralType{Members: []Type{i32, PrimitiveType{Kind: PrimitiveNil}}}, false},
		{TypeParameterType{ParameterName: "T"}, false},
		{InterfaceType{InterfaceName: "Display"}, false},
		{UnknownType{}, false},
	} {
		diags := nilComparisonDiagnostics(ast.Bin("==", ast.ID("x"), ast.Nil()), test.typ)
		if len(diags) != 0 != test.warn {
			t.Errorf("%s: got %v, want a warning: %t", typeName(test.typ), diags, test.warn)
		}
		if len(diags) != 0 && (diags[0].Severity != SeverityWarning || !strings.Contains(diags[0].Message, "is always false here")) {
			t.Errorf("%s: %v", typeName(test.typ), diags)
		}
	}
}
