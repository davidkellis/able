package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
	"reflect"
	"testing"
)

func assertExternBytesIndependent(t *testing.T, value runtime.Value, host []byte) {
	t.Helper()
	arr, ok := value.(*runtime.ArrayValue)
	if !ok {
		t.Fatalf("expected Array, got %T", value)
	}
	host[0] = 17
	first, err := runtime.ArrayStoreMonoReadU8(arr.Handle, 0)
	if err != nil || first != 7 {
		t.Fatalf("host mutation leaked: %d, %v", first, err)
	}
	if err := runtime.ArrayStoreMonoWriteU8(arr.Handle, 0, 99); err != nil {
		t.Fatal(err)
	}
	if host[0] != 17 {
		t.Fatalf("Able mutation leaked: %v", host)
	}
}

func TestExternReflectedU8ResultCopiesHostStorage(t *testing.T) {
	for _, wrapped := range []bool{false, true} {
		t.Run(map[bool]string{false: "array", true: "union"}[wrapped], func(t *testing.T) {
			host := []byte{7, 8}
			var typ ast.TypeExpression = ast.Gen(ast.Ty("Array"), ast.Ty("u8"))
			if wrapped {
				typ = &ast.UnionTypeExpression{Members: []ast.TypeExpression{ast.Ty("String"), typ}}
			}
			value, err := New().fromHostValue(typ, reflect.ValueOf(host))
			if err != nil {
				t.Fatal(err)
			}
			assertExternBytesIndependent(t, value, host)
		})
	}
}

func TestExternFastU8ResultsCopyHostStorage(t *testing.T) {
	for _, arg := range []string{"String", "bytes"} {
		for _, union := range []bool{false, true} {
			for _, tracked := range []bool{false, true} {
				name := arg + map[bool]string{false: "_array", true: "_union"}[union] + map[bool]string{false: "_untracked", true: "_tracked"}[tracked]
				t.Run(name, func(t *testing.T) {
					host := []byte{7, 8}
					var input ast.TypeExpression = ast.Ty("String")
					args := []runtime.Value{runtime.StringValue{Val: "input"}}
					if arg == "bytes" {
						input = ast.Gen(ast.Ty("Array"), ast.Ty("u8"))
						args = []runtime.Value{runtime.ArrayStoreMonoValueFromU8Bytes([]byte{1})}
					}
					var result ast.TypeExpression = ast.Gen(ast.Ty("Array"), ast.Ty("u8"))
					if union {
						result = &ast.UnionTypeExpression{Members: []ast.TypeExpression{ast.Ty("String"), result}}
					}
					def := ast.Extern(ast.HostTargetGo, ast.Fn("produce", []*ast.FunctionParameter{ast.Param("value", input)}, nil, result, nil, nil, false, false), "return value")
					var fn any
					if arg == "String" {
						if union {
							fn = func(string) interface{} { return host }
						} else {
							fn = func(string) []byte { return host }
						}
					} else {
						if union {
							fn = func([]byte) interface{} { return host }
						} else {
							fn = func([]byte) []byte { return host }
						}
					}
					invoke := buildExternFastInvoker(def, fn)
					if invoke == nil {
						t.Fatal("fast invoker unavailable")
					}
					var interp *Interpreter
					if tracked {
						interp = New()
					}
					value, err := invoke(interp, args)
					if err != nil {
						t.Fatal(err)
					}
					assertExternBytesIndependent(t, value, host)
				})
			}
		}
	}
}
