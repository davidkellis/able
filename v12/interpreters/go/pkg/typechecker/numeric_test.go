package typechecker

import (
	"able/interpreter-go/pkg/ast"
	"strings"
	"testing"
)

func TestBinaryExpressionPromotesSignedIntegers(t *testing.T) {
	checker := New()
	i16 := ast.IntegerTypeI16
	i64 := ast.IntegerTypeI64
	expr := ast.Bin("+", ast.IntTyped(1, &i16), ast.IntTyped(2, &i64))
	assign := ast.Assign(ast.ID("sum"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	typ, ok := checker.infer[expr]
	if !ok {
		t.Fatalf("expected inferred type for expression")
	}
	if name := typeName(typ); name != "i64" {
		t.Fatalf("expected promoted type i64, got %s", name)
	}
}

func TestBinaryExpressionPromotesMixedSignedUnsigned(t *testing.T) {
	checker := New()
	i8 := ast.IntegerTypeI8
	u16 := ast.IntegerTypeU16
	expr := ast.Bin("+", ast.IntTyped(1, &i8), ast.IntTyped(2, &u16))
	assign := ast.Assign(ast.ID("value"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	typ, ok := checker.infer[expr]
	if !ok {
		t.Fatalf("expected inferred type for expression")
	}
	if name := typeName(typ); name != "i32" {
		t.Fatalf("expected promoted type i32, got %s", name)
	}
}

func TestBinaryExpressionAcceptsNumericUnionOperands(t *testing.T) {
	checker := New()
	i64 := ast.IntegerTypeI64
	left := ast.NewIfExpression(
		ast.Bool(true),
		ast.Block(ast.IntTyped(1, &i64)),
		nil,
		ast.Block(explicitI32Zero()),
	)
	right := ast.NewIfExpression(
		ast.Bool(false),
		ast.Block(ast.IntTyped(2, &i64)),
		nil,
		ast.Block(explicitI32Zero()),
	)
	expr := ast.Bin("+", left, right)
	assign := ast.Assign(ast.ID("sum"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	typ, ok := checker.infer[expr]
	if !ok {
		t.Fatalf("expected inferred type for expression")
	}
	if name := typeName(typ); name != "i64 | i32" {
		t.Fatalf("expected union result i64 | i32, got %s", name)
	}
}

func TestBinaryExpressionPromotesChainedNumericUnionAddition(t *testing.T) {
	checker := New()
	i64 := ast.IntegerTypeI64
	left := ast.NewIfExpression(
		ast.Bool(true),
		ast.Block(ast.IntTyped(1, &i64)),
		nil,
		ast.Block(explicitI32Zero()),
	)
	right := ast.NewIfExpression(
		ast.Bool(false),
		ast.Block(ast.IntTyped(2, &i64)),
		nil,
		ast.Block(explicitI32Zero()),
	)
	expr := ast.Bin("+", ast.Bin("+", left, right), ast.IntTyped(1, &i64))
	assign := ast.Assign(ast.ID("sum"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	typ, ok := checker.infer[expr]
	if !ok {
		t.Fatalf("expected inferred type for expression")
	}
	if name := typeName(typ); name != "i64" {
		t.Fatalf("expected promoted type i64, got %s", name)
	}
}

func TestBinaryExpressionPromotesChainedNumericUnionSubtraction(t *testing.T) {
	checker := New()
	i64 := ast.IntegerTypeI64
	right := ast.NewIfExpression(
		ast.Bool(true),
		ast.Block(ast.IntTyped(2, &i64)),
		nil,
		ast.Block(explicitI32Zero()),
	)
	expr := ast.Bin("-", ast.Bin("-", ast.IntTyped(5, &i64), right), ast.IntTyped(1, &i64))
	assign := ast.Assign(ast.ID("diff"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	typ, ok := checker.infer[expr]
	if !ok {
		t.Fatalf("expected inferred type for expression")
	}
	if name := typeName(typ); name != "i64" {
		t.Fatalf("expected promoted type i64, got %s", name)
	}
}

func TestBinaryExpressionReportsU128WithSignedOperand(t *testing.T) {
	checker := New()
	u128 := ast.IntegerTypeU128
	i32 := ast.IntegerTypeI32
	expr := ast.Bin("+", ast.IntTyped(1, &u128), ast.IntTyped(2, &i32))
	assign := ast.Assign(ast.ID("sum"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "has no result type for u128 and i32") {
		t.Fatalf("expected one promotion diagnostic, got %v", diags)
	}
}

func TestBinaryExpressionReportsOverflowWhenNoWidthAvailable(t *testing.T) {
	checker := New()
	i128 := ast.IntegerTypeI128
	u128 := ast.IntegerTypeU128
	expr := ast.Bin("+", ast.IntTyped(1, &i128), ast.IntTyped(2, &u128))
	assign := ast.Assign(ast.ID("value"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) == 0 {
		t.Fatalf("expected diagnostics for exceeding width")
	}
	if want := "has no result type for i128 and u128"; !strings.Contains(diags[0].Message, want) {
		t.Fatalf("expected diagnostic to mention %q, got %q", want, diags[0].Message)
	}
}

func TestBitwiseRequiresIntegerOperands(t *testing.T) {
	checker := New()
	expr := ast.Bin(".&", ast.Int(1), ast.Str("bad"))
	assign := ast.Assign(ast.ID("value"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) == 0 {
		t.Fatalf("expected diagnostic for bitwise operands")
	}
	if want := "requires integer operands"; !strings.Contains(diags[0].Message, want) {
		t.Fatalf("expected diagnostic to mention %q, got %q", want, diags[0].Message)
	}
}

func TestBitwiseXorSupported(t *testing.T) {
	checker := New()
	expr := ast.Bin(".^", ast.Int(1), ast.Int(2))
	assign := ast.Assign(ast.ID("mask"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for .^, got %v", diags)
	}
}

func TestComparisonRequiresNumericOperands(t *testing.T) {
	checker := New()
	assignString := ast.Assign(ast.ID("text"), ast.Str("hello"))
	compare := ast.Assign(ast.ID("flag"), ast.Bin("<", ast.ID("text"), ast.Int(1)))
	module := ast.NewModule([]ast.Statement{assignString, compare}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) == 0 {
		t.Fatalf("expected comparison diagnostic")
	}
	if want := "has no implementation for String and i32"; !strings.Contains(diags[0].Message, want) {
		t.Fatalf("expected diagnostic to mention %q, got %q", want, diags[0].Message)
	}
}

func TestDivisionPromotesToFloat(t *testing.T) {
	checker := New()
	expr := ast.Bin("/", ast.Int(5), ast.Int(2))
	assign := ast.Assign(ast.ID("value"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	typ, ok := checker.infer[expr]
	if !ok {
		t.Fatalf("expected inferred type for expression")
	}
	if name := typeName(typ); name != "f64" {
		t.Fatalf("expected promoted type f64, got %s", name)
	}
}

func TestDivModRequiresIntegerOperands(t *testing.T) {
	checker := New()
	expr := ast.Bin("//", ast.Int(5), ast.Flt(2.0))
	assign := ast.Assign(ast.ID("value"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) == 0 {
		t.Fatalf("expected diagnostic for integer-only operator")
	}
	if want := "requires integer operands"; !strings.Contains(diags[0].Message, want) {
		t.Fatalf("expected diagnostic mentioning %q, got %q", want, diags[0].Message)
	}
}

func TestDivModTypes(t *testing.T) {
	checker := New()
	quot := ast.Bin("//", ast.Int(7), ast.Int(3))
	rem := ast.Bin("%", ast.Int(7), ast.Int(3))
	divMod := ast.Bin("/%", ast.Int(7), ast.Int(3))
	module := ast.NewModule([]ast.Statement{
		ast.Assign(ast.ID("q"), quot),
		ast.Assign(ast.ID("r"), rem),
		ast.Assign(ast.ID("pair"), divMod),
	}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}

	qType, ok := checker.infer[quot]
	if !ok {
		t.Fatalf("expected inferred type for quotient")
	}
	if name := typeName(qType); name != "i32" {
		t.Fatalf("expected integer quotient, got %s", name)
	}

	rType, ok := checker.infer[rem]
	if !ok {
		t.Fatalf("expected inferred type for remainder")
	}
	if name := typeName(rType); name != "i32" {
		t.Fatalf("expected integer remainder, got %s", name)
	}

	pairType, ok := checker.infer[divMod]
	if !ok {
		t.Fatalf("expected inferred type for divmod result")
	}
	if name := typeName(pairType); name != "DivMod i32" {
		t.Fatalf("expected DivMod i32, got %s", name)
	}
}

// Ratio's arithmetic is the standard library's implementations (spec 14.1.4);
// the kernel type alone has none, and mixed operands need their own (6.12.3).
func TestRatioArithmeticNeedsImplementation(t *testing.T) {
	checker := New()
	ratio := ast.Call("__able_ratio_from_float", ast.Flt(0.5))
	expr := ast.Bin("+", ratio, ratio)
	assign := ast.Assign(ast.ID("r"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "'+' has no implementation for Ratio and Ratio") {
		t.Fatalf("expected a missing implementation, got %v", diags)
	}
}

func TestRatioDoesNotMixWithIntegers(t *testing.T) {
	checker := New()
	ratio := ast.Call("__able_ratio_from_float", ast.Flt(0.5))
	expr := ast.Bin("-", ratio, ast.Int(1))
	assign := ast.Assign(ast.ID("value"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "'-' has no implementation for Ratio and i32") {
		t.Fatalf("expected a missing implementation, got %v", diags)
	}
}

func TestRatioExponentRejected(t *testing.T) {
	checker := New()
	ratio := ast.Call("__able_ratio_from_float", ast.Flt(0.5))
	expr := ast.Bin("^", ratio, ratio)
	assign := ast.Assign(ast.ID("value"), expr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) == 0 {
		t.Fatalf("expected diagnostics for Ratio exponent")
	}
	if want := "does not support Ratio operands"; !strings.Contains(diags[0].Message, want) {
		t.Fatalf("expected diagnostic mentioning %q, got %q", want, diags[0].Message)
	}
}

// explicitI32Zero keeps an else branch i32 so the if expression stays a
// numeric union: an unsuffixed 0 would adopt its sibling's type (spec 6.1.1).
func explicitI32Zero() ast.Expression {
	i32 := ast.IntegerTypeI32
	return ast.IntTyped(0, &i32)
}

// The table of spec 6.3.2: only the unsigned operand needs an extra bit.
func TestMixedSignednessPromotion(t *testing.T) {
	for _, tc := range []struct{ left, right, want string }{
		{"i64", "u8", "i64"}, {"i64", "u16", "i64"}, {"u32", "i64", "i64"}, {"i64", "u64", "i128"},
		{"i32", "u8", "i32"}, {"u16", "i32", "i32"}, {"i32", "u32", "i64"}, {"i32", "u64", "i128"},
		{"i16", "u8", "i16"}, {"i16", "u16", "i32"}, {"i8", "u8", "i16"}, {"i8", "u16", "i32"},
		{"i128", "u64", "i128"}, {"i8", "i32", "i32"}, {"u8", "u64", "u64"},
	} {
		got, problem := promoteIntegerSuffixes(tc.left, tc.right)
		if got != tc.want || problem != "" {
			t.Errorf("%s with %s: got %q %s, want %s", tc.left, tc.right, got, problem, tc.want)
		}
	}
	if got, problem := promoteIntegerSuffixes("i128", "u128"); problem == "" {
		t.Errorf("i128 with u128: got %s, want no type", got)
	}
}
