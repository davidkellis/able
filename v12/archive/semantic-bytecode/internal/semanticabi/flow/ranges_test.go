package flow

import (
	"bytes"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func TestRangeLoweringEvaluatesEndpointsOnceInOrderAndIsDeterministic(
	t *testing.T,
) {
	start := ast.Fn("start", nil, []ast.Statement{ast.Int(1)}, ast.Ty("i32"), nil, nil, false, false)
	finish := ast.Fn("finish", nil, []ast.Statement{ast.Int(3)}, ast.Ty("i32"), nil, nil, false, false)
	rangeExpression := ast.Range(
		ast.CallExpr(ast.ID("start")),
		ast.CallExpr(ast.ID("finish")),
		true,
	)
	main := ast.Fn("main", nil, []ast.Statement{rangeExpression}, ast.Ty("Array"), nil, nil, false, false)
	module := ast.Mod(
		[]ast.Statement{start, finish, main},
		nil,
		ast.Pkg([]interface{}{"range_order"}, false),
	)
	first, _, err := LowerFunction(module, "main", "range_order.able", 1_901)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := LowerFunction(module, "main", "range_order.able", 1_901)
	if err != nil {
		t.Fatal(err)
	}
	encodedFirst, err := semanticabi.Encode(first)
	if err != nil {
		t.Fatal(err)
	}
	encodedSecond, err := semanticabi.Encode(second)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encodedFirst, encodedSecond) {
		t.Fatal("range image encoding is not deterministic")
	}
	var calls []string
	for _, instruction := range first.Instructions {
		if instruction.Opcode != semanticabi.OpInvoke {
			continue
		}
		target := first.CallTargets[instruction.Operands[1]]
		calls = append(calls, first.Strings[target.Name])
	}
	want := []string{"start", "finish", "inclusive_range"}
	if len(calls) != len(want) {
		t.Fatalf("range calls = %v, want %v", calls, want)
	}
	for index := range want {
		if calls[index] != want[index] {
			t.Fatalf("range calls = %v, want %v", calls, want)
		}
	}
	target := first.CallTargets[first.Instructions[len(first.Instructions)-2].Operands[1]]
	if target.Flags != semanticabi.CallTargetRangeInclusive || target.Arity != 2 {
		t.Fatalf("range target = %+v", target)
	}
}

func TestRangeCallTargetRejectsConflictingModes(t *testing.T) {
	image, _, err := LowerFunction(
		ast.Mod(
			[]ast.Statement{ast.Fn(
				"main", nil,
				[]ast.Statement{ast.Range(ast.Int(1), ast.Int(2), false)},
				ast.Ty("Array"), nil, nil, false, false,
			)},
			nil,
			ast.Pkg([]interface{}{"range_invalid"}, false),
		),
		"main",
		"range_invalid.able",
		1_902,
	)
	if err != nil {
		t.Fatal(err)
	}
	image.CallTargets[0].Flags |= semanticabi.CallTargetRangeInclusive
	if err := semanticabi.Validate(image); err == nil {
		t.Fatal("conflicting range modes validated")
	}
}
