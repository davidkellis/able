package flow

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/parser"
)

func TestDeclaredVoidReturnsDiscardImplicitAndExplicitValues(t *testing.T) {
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer moduleParser.Close()
	module, err := moduleParser.ParseModule([]byte(`package declared_void

type Unit = void

fn implicit_value() -> void { 41 }
fn explicit_value() -> void { return 42 }
fn alias_value() -> Unit { 43 }
`))
	if err != nil {
		t.Fatal(err)
	}
	for index, name := range []string{"implicit_value", "explicit_value", "alias_value"} {
		t.Run(name, func(t *testing.T) {
			image, coverage, err := LowerFunction(
				module, name, "declared_void.able", uint64(2_200+index),
			)
			if err != nil {
				t.Fatalf("LowerFunction: %v; coverage=%+v", err, coverage)
			}
			assertDeclaredVoidReturnRegisters(t, image)
		})
	}
}

func assertDeclaredVoidReturnRegisters(t *testing.T, image *semanticabi.Image) {
	t.Helper()
	voidRegisters := make(map[uint32]bool)
	nonVoidConstant := false
	for _, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpLoadConst || len(instruction.Operands) < 2 {
			continue
		}
		constant := image.Constants[instruction.Operands[1]]
		if constant.Tag == semanticabi.TagKindVoid {
			voidRegisters[instruction.Operands[0]] = true
		} else {
			nonVoidConstant = true
		}
	}
	returns := 0
	for _, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpReturnValue || len(instruction.Operands) == 0 {
			continue
		}
		returns++
		if !voidRegisters[instruction.Operands[0]] {
			t.Fatalf("return register %d is not a void constant", instruction.Operands[0])
		}
	}
	if returns != 1 || !nonVoidConstant {
		t.Fatalf("returns=%d non_void_expression_evaluated=%t", returns, nonVoidConstant)
	}
}
