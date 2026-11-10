package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestHostBodiesCoalesceWithAbleFallback(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		fallback := ast.Fn("answer", nil, []ast.Statement{ast.Int(42)}, ast.Ty("i32"), nil, nil, false, false)
		external := ast.Extern(ast.HostTargetJava, ast.Fn("answer", nil, nil, ast.Ty("i32"), nil, nil, false, false), "return 43;")
		body := []ast.Statement{external, fallback}
		if reverse {
			body[0], body[1] = body[1], body[0]
		}
		body = append(body, ast.Extern(ast.HostTargetGo, external.Signature, "return int32(44)"), ast.Call("answer"))
		checker := New()
		diagnostics, err := checker.CheckModule(ast.Mod(body, nil, nil))
		if err != nil || len(diagnostics) != 0 {
			t.Fatalf("reverse=%v: %v, %v", reverse, diagnostics, err)
		}
		typ, _ := checker.global.Lookup("answer")
		if function, ok := typ.(FunctionType); !ok || function.Definition != fallback {
			t.Fatalf("lost fallback definition: %#v", typ)
		}
	}
}

func TestHostBodyRejectsDuplicateTargetAndConflictingResult(t *testing.T) {
	for _, test := range []struct {
		name, result, diagnostic string
		target                   ast.HostTarget
	}{
		{"same_target", "i32", "duplicate declaration", ast.HostTargetJava},
		{"other_target_result", "String", "conflicts", ast.HostTargetGo},
		{"fallback_result", "String", "conflicts", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			first := ast.Extern(ast.HostTargetJava, ast.Fn("answer", nil, nil, ast.Ty("i32"), nil, nil, false, false), "return 43;")
			second := ast.Fn("answer", nil, []ast.Statement{ast.Str("bad")}, ast.Ty(test.result), nil, nil, false, false)
			var next ast.Statement = second
			if test.target != "" {
				next = ast.Extern(test.target, second, "return 44;")
			}
			diagnostics, err := New().CheckModule(ast.Mod([]ast.Statement{first, next}, nil, nil))
			if err != nil {
				t.Fatal(err)
			}
			for _, diagnostic := range diagnostics {
				if strings.Contains(diagnostic.Message, test.diagnostic) {
					return
				}
			}
			t.Fatalf("expected %s: %v", test.diagnostic, diagnostics)
		})
	}
}
