package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func TestBytecodeNominalPatternsInspectInterfacePayload(t *testing.T) {
	interp := NewBytecode()
	vm := newBytecodeVM(interp, interp.GlobalEnvironment())
	payload := bytecodeGenericStructPatternValue("Box", ast.Ty("i32"))
	view := runtime.InterfaceValue{Underlying: payload}
	for _, value := range []runtime.Value{view, &view} {
		got, matched := bytecodeMatchExactStructDefinition(payload.Definition, value)
		if !matched || got != payload {
			t.Fatalf("concrete pattern on %T: got %v, matched %v", value, got, matched)
		}
		for _, parameter := range []string{"i32", "u32"} {
			typ := ast.Gen(ast.Ty("Box"), ast.Ty(parameter))
			want := parameter == "i32"
			got, matched, decided := vm.bytecodeMatchExactGenericStructPattern(typ, value)
			if !decided || matched != want || (matched && got != payload) {
				t.Fatalf("uncached %s on %T: got %v, matched %v, decided %v", parameter, value, got, matched, decided)
			}
			plan := bytecodeGenericStructPatternPlanForTypeExpr(typ)
			got, matched, decided = vm.bytecodeMatchExactGenericStructPatternPlan(plan, value)
			if !decided || matched != want || (matched && got != payload) {
				t.Fatalf("cached %s on %T: got %v, matched %v, decided %v", parameter, value, got, matched, decided)
			}
		}
	}
}
