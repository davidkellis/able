package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
	"reflect"
	"testing"
)

// assertExternBytesShared checks that an Array u8 result adopted the host's
// slice (spec 16.2: an extern result is transferred without a copy) when
// shared is true, and is an independent copy otherwise.
func assertExternBytesShared(t *testing.T, value runtime.Value, host []byte, shared bool) {
	t.Helper()
	arr, ok := value.(*runtime.ArrayValue)
	if !ok {
		t.Fatalf("expected Array, got %T", value)
	}
	if err := runtime.ArrayStoreMonoWriteU8(arr.Handle, 0, 99); err != nil {
		t.Fatal(err)
	}
	if got := host[0] == 99; got != shared {
		t.Fatalf("host storage shared = %v, want %v", got, shared)
	}
}

func TestExternReflectedU8ResultAdoptsHostStorage(t *testing.T) {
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
			assertExternBytesShared(t, value, host, true)
		})
	}
}

func TestExternDetachResultCopiesBorrowedArgument(t *testing.T) {
	arg := []byte{1, 2, 3}
	rows := [][]byte{arg}
	args := []reflect.Value{reflect.ValueOf(rows)}
	if got := externDetachResult(reflect.ValueOf([]byte{4}), args); got.Index(0).Uint() != 4 {
		t.Fatalf("unrelated result changed: %v", got)
	}
	detached := externDetachResult(reflect.ValueOf(rows[:1]), args).Interface().([][]byte)
	if &detached[0] == &rows[0] || &detached[0][0] == &arg[0] {
		t.Fatalf("a returned borrowed argument must be copied deeply")
	}
}

func TestExternFastU8ResultsTransferHostStorage(t *testing.T) {
	for _, arg := range []string{"String", "bytes", "echo"} {
		for _, union := range []bool{false, true} {
			for _, tracked := range []bool{false, true} {
				name := arg + map[bool]string{false: "_array", true: "_union"}[union] + map[bool]string{false: "_untracked", true: "_tracked"}[tracked]
				t.Run(name, func(t *testing.T) {
					host := []byte{7, 8}
					var input ast.TypeExpression = ast.Ty("String")
					args := []runtime.Value{runtime.StringValue{Val: "input"}}
					if arg != "String" {
						input = ast.Gen(ast.Ty("Array"), ast.Ty("u8"))
						args = []runtime.Value{runtime.ArrayStoreMonoValueFromOwnedU8Bytes(host)}
						if arg == "bytes" {
							args = []runtime.Value{runtime.ArrayStoreMonoValueFromU8Bytes([]byte{1})}
						}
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
						// "echo" returns the borrowed argument, which must be copied.
						if union {
							fn = func(value []byte) interface{} { return map[bool][]byte{true: value, false: host}[arg == "echo"] }
						} else {
							fn = func(value []byte) []byte { return map[bool][]byte{true: value, false: host}[arg == "echo"] }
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
					assertExternBytesShared(t, value, host, arg != "echo")
				})
			}
		}
	}
}
