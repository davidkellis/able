package typechecker

import (
	"able/interpreter-go/pkg/ast"
	"strings"
	"testing"
)

func TestWildcardPatternIgnoresValue(t *testing.T) {
	checker := New()
	assign := ast.Assign(ast.Wc(), ast.Int(5))
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

// Spec 5.2.8: a typed declaration that no value can match is an error.
func TestTypedPatternMismatchIsReportedInAssignment(t *testing.T) {
	checker := New()
	assign := ast.Assign(
		ast.TypedP(ast.ID("value"), ast.Ty("String")),
		ast.Int(1),
	)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "can never have type String") {
		t.Fatalf("expected an impossible-annotation diagnostic, got %v", diags)
	}
}

func TestTypedPatternReportsLiteralOverflow(t *testing.T) {
	checker := New()
	assign := ast.Assign(
		ast.TypedP(ast.ID("value"), ast.Ty("u8")),
		ast.Int(300),
	)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 {
		t.Fatalf("expected diagnostic for literal overflow, got %v", diags)
	}
	if !strings.Contains(diags[0].Message, "literal 300 does not fit in u8") {
		t.Fatalf("expected literal overflow message, got %q", diags[0].Message)
	}
}

func TestTypedPatternAllowsIntegerWidening(t *testing.T) {
	checker := New()
	statements := []ast.Statement{
		ast.Assign(ast.ID("value"), ast.Int(1)),
		ast.Assign(
			ast.TypedP(ast.ID("wide"), ast.Ty("i64")),
			ast.ID("value"),
		),
	}
	module := ast.NewModule(statements, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for widening integer typed pattern, got %v", diags)
	}
}

func TestTypedPatternRejectsExplicitIntegerLiteralNarrowing(t *testing.T) {
	checker := New()
	u64 := ast.IntegerTypeU64
	assign := ast.Assign(
		ast.TypedP(ast.ID("value"), ast.Ty("i32")),
		ast.IntTyped(1, &u64),
	)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 {
		t.Fatalf("expected one explicit literal mismatch diagnostic, got %v", diags)
	}
	if want := "literal 1_u64 has type u64, expected i32"; !strings.Contains(diags[0].Message, want) {
		t.Fatalf("expected diagnostic containing %q, got %q", want, diags[0].Message)
	}
}

func TestTypedArrayPatternMismatchIsReported(t *testing.T) {
	checker := New()
	assign := ast.Assign(
		ast.TypedP(ast.ID("values"), ast.Gen(ast.Ty("Array"), ast.Ty("String"))),
		ast.Arr(ast.Int(1)),
	)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "can never have type Array String") {
		t.Fatalf("expected an impossible-annotation diagnostic, got %v", diags)
	}
}
func TestTypedStructPatternMatchesInstance(t *testing.T) {
	checker := New()
	structDef := ast.StructDef(
		"Pair",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("i32"), "head"),
			ast.FieldDef(ast.Ty("i32"), "tail"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	assign := ast.Assign(
		ast.TypedP(
			ast.StructP(
				[]*ast.StructPatternField{
					ast.FieldP(ast.ID("head"), "head", nil),
					ast.FieldP(ast.ID("tail"), "tail", nil),
				},
				false,
				"Pair",
			),
			ast.Ty("Pair"),
		),
		ast.StructLit(
			[]*ast.StructFieldInitializer{
				ast.FieldInit(ast.Int(1), "head"),
				ast.FieldInit(ast.Int(2), "tail"),
			},
			false,
			"Pair",
			nil,
			nil,
		),
	)
	module := ast.NewModule([]ast.Statement{structDef, assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for matching struct typed pattern, got %v", diags)
	}
}
func TestTypedArrayPatternMatchesElementType(t *testing.T) {
	checker := New()
	assign := ast.Assign(
		ast.TypedP(
			ast.ID("values"),
			ast.Gen(ast.Ty("Array"), ast.Ty("i32")),
		),
		ast.Arr(ast.Int(1), ast.Int(2)),
	)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for matching array typed pattern, got %v", diags)
	}
}

func TestTypedArrayPatternAdoptsIntegerLiterals(t *testing.T) {
	checker := New()
	assign := ast.Assign(
		ast.TypedP(
			ast.ID("values"),
			ast.Gen(ast.Ty("Array"), ast.Ty("u8")),
		),
		ast.Arr(ast.Int(1), ast.Int(2)),
	)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for adopting integer literals, got %v", diags)
	}
}

func TestTypedArrayPatternReportsLiteralOverflow(t *testing.T) {
	checker := New()
	assign := ast.Assign(
		ast.TypedP(
			ast.ID("values"),
			ast.Gen(ast.Ty("Array"), ast.Ty("u8")),
		),
		ast.Arr(ast.Int(300)),
	)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 {
		t.Fatalf("expected diagnostic for literal overflow, got %v", diags)
	}
	if !strings.Contains(diags[0].Message, "literal 300 does not fit in u8") {
		t.Fatalf("expected literal overflow message, got %q", diags[0].Message)
	}
}

func TestStructPatternMatchesUnionVariants(t *testing.T) {
	checker := New()
	point := ast.StructDef(
		"Point",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("f64"), "x"),
			ast.FieldDef(ast.Ty("f64"), "y"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	circle := ast.StructDef(
		"Circle",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("f64"), "radius"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	rectangle := ast.StructDef(
		"Rectangle",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("f64"), "width"),
			ast.FieldDef(ast.Ty("f64"), "height"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	moveTo := ast.StructDef(
		"MoveTo",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("Point"), "to"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	shape := ast.UnionDef(
		"Shape",
		[]ast.TypeExpression{ast.Ty("Circle"), ast.Ty("Rectangle"), ast.Ty("MoveTo")},
		nil,
		nil,
		false,
	)
	bindShape := ast.Assign(
		ast.TypedP(ast.ID("shape"), ast.Ty("Shape")),
		ast.StructLit([]*ast.StructFieldInitializer{
			ast.FieldInit(ast.Flt(1.0), "radius"),
		}, false, "Circle", nil, nil),
	)
	match := ast.Match(
		ast.ID("shape"),
		ast.Mc(
			ast.StructP([]*ast.StructPatternField{
				ast.FieldP(ast.ID("r"), "radius", nil),
			}, false, "Circle"),
			ast.ID("r"),
		),
		ast.Mc(
			ast.StructP([]*ast.StructPatternField{
				ast.FieldP(ast.ID("w"), "width", nil),
			}, false, "Rectangle"),
			ast.ID("w"),
		),
		ast.Mc(ast.Wc(), ast.Flt(0.0)), // MoveTo: match must be exhaustive (8.1.2)
	)

	module := ast.NewModule([]ast.Statement{
		point, circle, rectangle, moveTo, shape, bindShape, match,
	}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for struct pattern on union variants, got %v", diags)
	}
}

func TestTypedMapPatternAdoptsNestedLiterals(t *testing.T) {
	checker := New()
	table := ast.Iface("Map", nil, []*ast.GenericParameter{ast.GenericParam("K"), ast.GenericParam("V")}, ast.Ty("Self"), nil, nil, false)
	assign := ast.Assign(
		ast.TypedP(
			ast.ID("headers"),
			ast.Gen(
				ast.Ty("HashMap"),
				ast.Ty("String"),
				ast.Gen(ast.Ty("Array"), ast.Ty("u8")),
			),
		),
		ast.MapLit([]ast.MapLiteralElement{
			ast.MapEntry(ast.Str("ok"), ast.Arr(ast.Int(1), ast.Int(2))),
		}),
	)
	module := ast.NewModule([]ast.Statement{table, assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for nested map literals, got %v", diags)
	}
}

func TestTypedMapPatternReportsNestedLiteralOverflow(t *testing.T) {
	checker := New()
	table := ast.Iface("Map", nil, []*ast.GenericParameter{ast.GenericParam("K"), ast.GenericParam("V")}, ast.Ty("Self"), nil, nil, false)
	assign := ast.Assign(
		ast.TypedP(
			ast.ID("headers"),
			ast.Gen(
				ast.Ty("HashMap"),
				ast.Ty("String"),
				ast.Gen(ast.Ty("Array"), ast.Ty("u8")),
			),
		),
		ast.MapLit([]ast.MapLiteralElement{
			ast.MapEntry(ast.Str("bad"), ast.Arr(ast.Int(512))),
		}),
	)
	module := ast.NewModule([]ast.Statement{table, assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 {
		t.Fatalf("expected diagnostic for nested literal overflow, got %v", diags)
	}
	if !strings.Contains(diags[0].Message, "literal 512 does not fit in u8") {
		t.Fatalf("expected literal overflow message, got %q", diags[0].Message)
	}
}

func TestTypedRangePatternReportsLiteralOverflow(t *testing.T) {
	checker := New()
	assign := ast.Assign(
		ast.TypedP(
			ast.ID("window"),
			ast.Gen(ast.Ty("Range"), ast.Ty("u8")),
		),
		ast.Range(ast.Int(0), ast.Int(512), true),
	)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 {
		t.Fatalf("expected diagnostic for range literal overflow, got %v", diags)
	}
	if !strings.Contains(diags[0].Message, "literal 512 does not fit in u8") {
		t.Fatalf("expected literal overflow message, got %q", diags[0].Message)
	}
}

func TestTypedRangePatternAdoptsLiterals(t *testing.T) {
	checker := New()
	assign := ast.Assign(
		ast.TypedP(
			ast.ID("window"),
			ast.Gen(ast.Ty("Range"), ast.Ty("u8")),
		),
		ast.Range(ast.Int(1), ast.Int(10), true),
	)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for matching range literals, got %v", diags)
	}
}

func TestTypedIteratorPatternReportsLiteralOverflow(t *testing.T) {
	checker := New()
	iter := ast.IteratorLit(
		ast.Yield(ast.Int(512)),
	)
	assign := ast.Assign(
		ast.TypedP(
			ast.ID("iter"),
			ast.Gen(ast.Ty("Iterator"), ast.Ty("u8")),
		),
		iter,
	)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 {
		t.Fatalf("expected diagnostic for iterator literal overflow, got %v", diags)
	}
	if !strings.Contains(diags[0].Message, "literal 512 does not fit in u8") {
		t.Fatalf("expected literal overflow message, got %q", diags[0].Message)
	}
}

func TestTypedFuturePatternReportsLiteralOverflow(t *testing.T) {
	checker := New()
	assign := ast.Assign(
		ast.TypedP(
			ast.ID("task"),
			ast.Gen(ast.Ty("Future"), ast.Ty("u8")),
		),
		ast.Spawn(ast.Int(512)),
	)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 {
		t.Fatalf("expected diagnostic for future literal overflow, got %v", diags)
	}
	if !strings.Contains(diags[0].Message, "literal 512 does not fit in u8") {
		t.Fatalf("expected literal overflow message, got %q", diags[0].Message)
	}
}

func TestTypedPatternProvidesAnnotationTypeWhenSubjectUnknown(t *testing.T) {
	checker := New()
	valueUse := ast.ID("value")
	clause := ast.Mc(
		ast.TypedP(ast.ID("value"), ast.Ty("String")),
		valueUse,
	)
	matchExpr := ast.Match(ast.ID("subject"), clause)
	fn := ast.Fn(
		"demo",
		[]*ast.FunctionParameter{
			ast.Param("subject", nil),
		},
		[]ast.Statement{
			ast.Ret(matchExpr),
		},
		ast.Ty("String"),
		nil,
		nil,
		false,
		false,
	)
	module := ast.NewModule([]ast.Statement{fn}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	typ, ok := checker.infer[valueUse]
	if !ok {
		t.Fatalf("expected inference entry for value identifier")
	}
	if typeName(typ) != "String" {
		t.Fatalf("expected value to infer String type, got %q", typeName(typ))
	}
	matchType, ok := checker.infer[matchExpr]
	if !ok {
		t.Fatalf("expected inference entry for match expression")
	}
	if typeName(matchType) != "String" {
		t.Fatalf("expected match expression to infer String, got %q", typeName(matchType))
	}
}

// Spec 5.2.8: a typed pattern that no i32 can match is an error.
func TestImpossibleTypedPatternInMatch(t *testing.T) {
	checker := New()
	clause := ast.Mc(
		ast.TypedP(ast.ID("value"), ast.Ty("String")),
		ast.ID("value"),
	)
	matchExpr := ast.Match(ast.ID("subject"), clause)
	fn := ast.Fn(
		"demo",
		[]*ast.FunctionParameter{
			ast.Param("subject", ast.Ty("i32")),
		},
		[]ast.Statement{
			ast.Ret(matchExpr),
		},
		ast.Ty("i32"),
		nil,
		nil,
		false,
		false,
	)
	module := ast.NewModule([]ast.Statement{fn}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "pattern can never match a value of type i32") {
		t.Fatalf("expected an impossible-pattern diagnostic, got %v", diags)
	}
}
func TestLiteralPatternMatchesSubjectType(t *testing.T) {
	checker := New()
	assign := ast.Assign(ast.ID("value"), ast.Int(42))
	match := ast.Match(
		ast.ID("value"),
		ast.Mc(ast.LitP(ast.Int(42)), ast.Int(1)),
		ast.Mc(ast.Wc(), ast.Int(0)),
	)
	module := ast.NewModule([]ast.Statement{assign, match}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for matching literal pattern, got %v", diags)
	}
	clause := match.Clauses[0]
	literalPat, ok := clause.Pattern.(*ast.LiteralPattern)
	if !ok {
		t.Fatalf("expected literal pattern in clause")
	}
	inferred, ok := checker.infer[literalPat]
	if !ok {
		t.Fatalf("expected inference entry for literal pattern")
	}
	if typeName(inferred) != "i32" {
		t.Fatalf("expected literal pattern to infer i32, got %q", typeName(inferred))
	}
}

// Spec 5.2.8: an integer literal can never match a String.
func TestImpossibleLiteralPattern(t *testing.T) {
	checker := New()
	assign := ast.Assign(ast.ID("value"), ast.Str("hello"))
	match := ast.Match(
		ast.ID("value"),
		ast.Mc(ast.LitP(ast.Int(1)), ast.Str("fallback")),
	)
	module := ast.NewModule([]ast.Statement{assign, match}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "pattern can never match a value of type String") {
		t.Fatalf("expected an impossible-pattern diagnostic, got %v", diags)
	}
}
func TestMatchStructPatternBindsNestedFields(t *testing.T) {
	checker := New()
	inner := ast.StructDef(
		"Inner",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("i32"), "value"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	outer := ast.StructDef(
		"Outer",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("Inner"), "inner"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	assign := ast.Assign(
		ast.ID("outer"),
		ast.StructLit(
			[]*ast.StructFieldInitializer{
				ast.FieldInit(
					ast.StructLit(
						[]*ast.StructFieldInitializer{
							ast.FieldInit(ast.Int(3), "value"),
						},
						false,
						"Inner",
						nil,
						nil,
					),
					"inner",
				),
			},
			false,
			"Outer",
			nil,
			nil,
		),
	)
	matchClause := ast.Mc(
		ast.StructP(
			[]*ast.StructPatternField{
				ast.FieldP(
					ast.StructP(
						[]*ast.StructPatternField{
							ast.FieldP(ast.ID("val"), "value", nil),
						},
						false,
						"Inner",
					),
					"inner",
					nil,
				),
			},
			false,
			"Outer",
		),
		ast.ID("val"),
	)
	matchExpr := ast.Match(ast.ID("outer"), matchClause)
	module := ast.NewModule([]ast.Statement{inner, outer, assign, matchExpr}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for nested struct pattern, got %v", diags)
	}
	typ, ok := checker.infer[matchExpr]
	if !ok {
		t.Fatalf("expected inference entry for match expression")
	}
	if typ == nil || typeName(typ) != "i32" {
		t.Fatalf("expected match expression to infer i32, got %#v", typ)
	}
}
func TestMatchArrayPatternInfersRestType(t *testing.T) {
	checker := New()
	assign := ast.Assign(
		ast.ID("items"),
		ast.Arr(ast.Int(1), ast.Int(2), ast.Int(3)),
	)
	tailID := ast.ID("tail")
	matchClause := ast.Mc(
		ast.ArrP([]ast.Pattern{ast.ID("head")}, tailID),
		ast.ID("tail"),
	)
	matchExpr := ast.Match(ast.ID("items"), matchClause, ast.Mc(ast.Wc(), ast.Int(0)))
	module := ast.NewModule([]ast.Statement{assign, matchExpr}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for array rest pattern, got %v", diags)
	}
	inferred, ok := checker.infer[tailID]
	if !ok {
		t.Fatalf("expected inference entry for tail identifier")
	}
	arrType, ok := inferred.(ArrayType)
	if !ok {
		t.Fatalf("expected tail to have ArrayType, got %#v", inferred)
	}
	if arrType.Element == nil || typeName(arrType.Element) != "i32" {
		t.Fatalf("expected tail element type i32, got %#v", arrType.Element)
	}
}
func TestForLoopPatternBindsIdentifier(t *testing.T) {
	checker := New()
	structDef := ast.StructDef(
		"Pair",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("i32"), "head"),
			ast.FieldDef(ast.Ty("i32"), "tail"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	items := ast.Assign(
		ast.ID("inbox"),
		ast.Arr(
			ast.StructLit(
				[]*ast.StructFieldInitializer{
					ast.FieldInit(ast.Int(1), "head"),
					ast.FieldInit(ast.Int(2), "tail"),
				},
				false,
				"Pair",
				nil,
				nil,
			),
			ast.StructLit(
				[]*ast.StructFieldInitializer{
					ast.FieldInit(ast.Int(3), "head"),
					ast.FieldInit(ast.Int(4), "tail"),
				},
				false,
				"Pair",
				nil,
				nil,
			),
		),
	)
	headExpr := ast.ID("head")
	loop := ast.ForIn(
		ast.StructP(
			[]*ast.StructPatternField{
				ast.FieldP(ast.ID("head"), "head", nil),
				ast.FieldP(ast.ID("tail"), "tail", nil),
			},
			false,
			"Pair",
		),
		ast.ID("inbox"),
		headExpr,
	)
	module := ast.NewModule([]ast.Statement{structDef, items, loop}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	typ, ok := checker.infer[headExpr]
	if !ok {
		t.Fatalf("expected inference for loop body identifier")
	}
	if typeName(typ) != "i32" {
		t.Fatalf("expected head to have type i32, got %q", typeName(typ))
	}
}
