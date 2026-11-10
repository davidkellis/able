package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func TestVoidCoercionDiscardsPrimitiveAndNominalValues(t *testing.T) {
	interp := New()
	for _, value := range []runtime.Value{
		runtime.NilValue{}, runtime.VoidValue{}, runtime.BoolValue{Val: false},
		runtime.StringValue{Val: "text"}, runtime.NewSmallInt(17, runtime.IntegerI64),
		&runtime.ArrayValue{}, &runtime.StructInstanceValue{},
	} {
		t.Run(value.Kind().String(), func(t *testing.T) {
			for _, path := range []string{"inline", "ordinary"} {
				var got runtime.Value
				var err error
				if path == "inline" {
					var handled bool
					got, handled, err = inlineCoerceValueBySimpleType("void", value)
					if !handled {
						t.Fatal("void coercion was not handled")
					}
				} else {
					got, err = interp.coerceValueToType(ast.Ty("void"), value)
				}
				if _, ok := got.(runtime.VoidValue); err != nil || !ok {
					t.Fatalf("%s: got %T, %v; want void", path, got, err)
				}
			}
		})
	}
}

func TestVoidPatternMatchesValuesWhileAssignmentsCoerce(t *testing.T) {
	interp := New()
	for _, value := range []runtime.Value{runtime.NilValue{}, runtime.NewSmallInt(7, runtime.IntegerI32), runtime.VoidValue{}} {
		_, want := value.(runtime.VoidValue)
		if got, matched := interp.matchTypedPatternValue(ast.Ty("void"), value); matched != want {
			t.Fatalf("void pattern on %T: got %T, matched=%v; want %v", value, got, matched, want)
		}
		got, err := interp.assignmentTypedPatternValue(ast.Ty("void"), value, nil)
		if _, ok := got.(runtime.VoidValue); !ok || err != nil {
			t.Fatalf("void assignment on %T: got %T, %v", value, got, err)
		}
	}
}
