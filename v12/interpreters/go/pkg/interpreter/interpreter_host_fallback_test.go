package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func TestGoHostBodyOverridesFallbackInEitherOrder(t *testing.T) {
	for _, mode := range []execMode{execModeTreewalker, execModeBytecode} {
		for _, reverse := range []bool{false, true} {
			fallback := ast.Fn("answer", nil, []ast.Statement{ast.Int(42)}, ast.Ty("i32"), nil, nil, false, false)
			external := ast.Extern(ast.HostTargetGo, ast.Fn("answer", nil, nil, ast.Ty("i32"), nil, nil, false, false), "return int32(43)")
			body := []ast.Statement{fallback, external}
			if reverse {
				body[0], body[1] = body[1], body[0]
			}
			interp := newInterpreter(nil, mode)
			_, env, err := interp.EvaluateModule(ast.Mod(body, nil, nil))
			if err != nil {
				t.Fatal(err)
			}
			value, _ := env.Lookup("answer")
			if _, ok := value.(*runtime.NativeFunctionValue); !ok {
				t.Fatalf("mode=%v reverse=%v: selected %T, want Go body", mode, reverse, value)
			}
		}
	}
}
