//go:build !(js && wasm)

package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
	"able/interpreter-go/pkg/typechecker"
)

func TestBytecodeFinalLiteralUsesCheckedCarrier(t *testing.T) {
	for name, typ := range map[string]typechecker.Type{
		"f32": typechecker.FloatType{Suffix: "f32"},
		"i64": typechecker.IntegerType{Suffix: "i64"},
	} {
		t.Run(name, func(t *testing.T) {
			literal := ast.Int(42)
			i := NewBytecode()
			i.installRuntimeInferenceFacts(bytecodeInferenceFacts{literal: typ})
			program, err := i.lowerExpressionToBytecode(literal)
			if err != nil {
				t.Fatal(err)
			}
			if len(program.instructions) == 0 || program.instructions[0].op == bytecodeOpConstI32 {
				t.Fatalf("checked %s literal entered raw i32 path", name)
			}
			value := program.instructions[0].value
			if name == "f32" {
				number, ok := value.(runtime.FloatValue)
				if !ok || number.TypeSuffix != runtime.FloatF32 || number.Val != 42 {
					t.Fatalf("f32 carrier lost: %#v", value)
				}
			} else {
				number, ok := value.(runtime.IntegerValue)
				if !ok || number.TypeSuffix != runtime.IntegerI64 {
					t.Fatalf("i64 carrier lost: %#v", value)
				}
			}
		})
	}
	literal := ast.Int(42)
	program, err := NewBytecode().lowerExpressionToBytecode(literal)
	if err != nil {
		t.Fatal(err)
	}
	if len(program.instructions) == 0 || program.instructions[0].op != bytecodeOpConstI32 {
		t.Fatal("unconstrained i32 literal lost its raw fast path")
	}
}
