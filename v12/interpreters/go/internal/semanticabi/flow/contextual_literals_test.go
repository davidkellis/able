package flow

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

func TestCheckedPrimitiveLiteralFactsEmitExactNativeConstants(t *testing.T) {
	module := contextualLiteralModule(t)
	tests := []struct {
		function string
		target   string
		tag      uint32
		aux      uint32
		wantBits uint64
	}{
		{"narrow", "i8", semanticabi.TagKindInteger, 1, 0},
		{"wide", "i64", semanticabi.TagKindInteger, 4, 0},
		{"unsigned", "u8", semanticabi.TagKindInteger, 6, 0},
		{"rounded", "f32", semanticabi.TagKindFloat, 1, math.Float64bits(float64(float32(16_777_217)))},
		{"float64", "f64", semanticabi.TagKindFloat, 2, math.Float64bits(16_777_217)},
	}
	for index, test := range tests {
		t.Run(test.function, func(t *testing.T) {
			literal := contextualLiteralInFunction(t, module, test.function)
			image, coverage, err := LowerFunctionWithOptions(
				module, test.function, "contextual_literals.able", uint64(10_100+index),
				Options{CheckedPrimitiveLiteralTypes: map[ast.Expression]string{literal: test.target}},
			)
			if err != nil || !coverage.Complete() {
				t.Fatalf("lower: %v; coverage=%+v", err, coverage)
			}
			constant := contextualLiteralConstant(t, image, literal)
			if constant.Tag != test.tag || constant.Aux != test.aux {
				t.Fatalf("constant tag/aux = %d/%d, want %d/%d",
					constant.Tag, constant.Aux, test.tag, test.aux)
			}
			if test.tag == semanticabi.TagKindFloat &&
				binary.LittleEndian.Uint64(constant.Data) != test.wantBits {
				t.Fatalf("float bits = %#x, want %#x",
					binary.LittleEndian.Uint64(constant.Data), test.wantBits)
			}
			encoded, err := semanticabi.Encode(image)
			if err != nil {
				t.Fatal(err)
			}
			for run := 0; run < 3; run++ {
				again, _, err := LowerFunctionWithOptions(
					module, test.function, "contextual_literals.able", uint64(10_100+index),
					Options{CheckedPrimitiveLiteralTypes: map[ast.Expression]string{literal: test.target}},
				)
				againBytes, encodeErr := semanticabi.Encode(again)
				if err != nil || encodeErr != nil || !bytes.Equal(encoded, againBytes) {
					t.Fatalf("run %d deterministic lowering: lower=%v encode=%v", run+1, err, encodeErr)
				}
			}
		})
	}
}

func TestCheckedPrimitiveLiteralFactsFailClosed(t *testing.T) {
	module := contextualLiteralModule(t)
	tests := []struct {
		name     string
		function string
		target   string
	}{
		{"missing fact keeps strict move", "wide", ""},
		{"overflow", "overflow", "i8"},
		{"nominal target", "narrow", "Meter"},
		{"explicit suffix", "explicit", "i64"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			literal := contextualLiteralInFunction(t, module, test.function)
			options := Options{}
			if test.target != "" {
				options.CheckedPrimitiveLiteralTypes = map[ast.Expression]string{literal: test.target}
			}
			_, _, first := LowerFunctionWithOptions(
				module, test.function, "contextual_literals.able", 10_200, options,
			)
			_, _, second := LowerFunctionWithOptions(
				module, test.function, "contextual_literals.able", 10_200, options,
			)
			if first == nil || second == nil || first.Error() != second.Error() {
				t.Fatalf("errors = %v and %v", first, second)
			}
		})
	}
}

func TestCheckedPrimitiveLiteralFactsReachNestedFlowBodies(t *testing.T) {
	module := contextualLiteralModule(t)
	for index, function := range []string{"lambda_body", "iterator_body", "spawn_body"} {
		t.Run(function, func(t *testing.T) {
			literal := contextualLiteralInFunction(t, module, function)
			image, coverage, err := LowerFunctionWithOptions(
				module, function, "contextual_literals.able", uint64(10_300+index),
				Options{CheckedPrimitiveLiteralTypes: map[ast.Expression]string{literal: "i64"}},
			)
			if err != nil || !coverage.Complete() || image == nil {
				t.Fatalf("nested lower: image=%p coverage=%+v err=%v", image, coverage, err)
			}
		})
	}
}

func contextualLiteralModule(t *testing.T) *ast.Module {
	t.Helper()
	source := []byte(`package contextual_literals

fn narrow() -> i8 { value: i8 := 7; value }
fn wide() -> i64 { value: i64 := 3000000000; value }
fn unsigned() -> u8 { value: u8 := 200; value }
fn rounded() -> f32 { value: f32 := 16777217; value }
fn float64() -> f64 { value: f64 := 16777217; value }
fn overflow() -> i8 { value: i8 := 128; value }
fn explicit() -> i64 { value: i64 := 7_i32; value }
fn lambda_body() -> dynamic { { => value: i64 := 3000000003; value } }
fn iterator_body() -> dynamic {
  Iterator i64 { gen =>
    value: i64 := 3000000004
    gen.yield(value)
  }
}
fn spawn_body() -> Future { spawn { value: i64 := 3000000005; value } }
`)
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer moduleParser.Close()
	module, err := moduleParser.ParseModule(source)
	if err != nil {
		t.Fatal(err)
	}
	return module
}

func contextualLiteralInFunction(t *testing.T, module *ast.Module, name string) *ast.IntegerLiteral {
	t.Helper()
	function := findFunction(module, name)
	if function == nil {
		t.Fatalf("missing function %s", name)
	}
	var result *ast.IntegerLiteral
	ast.Walk(function.Body, func(node ast.Node) bool {
		if result != nil {
			return false
		}
		if literal, ok := node.(*ast.IntegerLiteral); ok {
			result = literal
			return false
		}
		return true
	})
	if result == nil {
		t.Fatalf("missing integer literal in %s", name)
	}
	return result
}

func contextualLiteralConstant(
	t *testing.T,
	image *semanticabi.Image,
	literal *ast.IntegerLiteral,
) semanticabi.ConstantRecord {
	t.Helper()
	line := literal.Span().Start.Line
	for _, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpLoadConst || len(instruction.Operands) != 2 {
			continue
		}
		source := image.Sources[instruction.Source]
		if int(source.StartLine) == line {
			return image.Constants[instruction.Operands[1]]
		}
	}
	t.Fatalf("missing constant at line %d", line)
	return semanticabi.ConstantRecord{}
}
