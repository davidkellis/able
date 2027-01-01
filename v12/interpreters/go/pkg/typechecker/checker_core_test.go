package typechecker

import (
	"able/interpreter-go/pkg/ast"
	"strings"
	"testing"
)

func TestCheckerHandlesEmptyModule(t *testing.T) {
	checker := New()
	module := ast.NewModule(nil, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %d", len(diags))
	}
}
func TestCheckerDeclaresLetBinding(t *testing.T) {
	checker := New()
	assign := ast.Assign(ast.ID("x"), ast.Int(42))
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	if typ, ok := checker.infer[assign.Right]; !ok || typeName(typ) == "" {
		t.Fatalf("expected inferred type for literal, got %#v", typ)
	}
}
func TestCheckerUsesDefinedIdentifier(t *testing.T) {
	checker := New()
	structDef := ast.NewStructDefinition(ast.ID("Point"), nil, ast.StructKindNamed, nil, nil, false)
	assign := ast.Assign(ast.ID("x"), ast.Int(1))
	use := ast.ID("x")
	module := ast.NewModule([]ast.Statement{structDef, assign, use}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	if typ, ok := checker.infer[use]; !ok || typeName(typ) == "" {
		t.Fatalf("expected inferred type for identifier, got %#v", typ)
	}
}
func TestCheckerUndefinedIdentifier(t *testing.T) {
	checker := New()
	use := ast.ID("missing")
	module := ast.NewModule([]ast.Statement{use}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %v", diags)
	}
	if want := "undefined identifier"; !strings.Contains(diags[0].Message, want) {
		t.Fatalf("expected diagnostic containing %q, got %q", want, diags[0].Message)
	}
}
func TestCollectorReportsDuplicateDeclarations(t *testing.T) {
	checker := New()
	first := ast.StructDef("Thing", nil, ast.StructKindNamed, nil, nil, false)
	second := ast.StructDef("Thing", nil, ast.StructKindNamed, nil, nil, false)
	module := ast.NewModule([]ast.Statement{first, second}, nil, nil)
	origins := map[ast.Node]string{
		first:  "first.able",
		second: "second.able",
	}
	checker.SetNodeOrigins(origins)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(diags))
	}
	if want := "duplicate declaration 'Thing'"; !strings.Contains(diags[0].Message, want) {
		t.Fatalf("expected diagnostic containing %q, got %q", want, diags[0].Message)
	}
	if want := "first.able"; !strings.Contains(diags[0].Message, want) {
		t.Fatalf("expected diagnostic to reference %q, got %q", want, diags[0].Message)
	}
}
func TestCollectorCapturesGenericFunctionMetadata(t *testing.T) {
	checker := New()
	displayIface := ast.Iface("Display", nil, nil, nil, nil, nil, false)
	genericParam := ast.GenericParam("T", ast.InterfaceConstr(ast.Ty("Display")))
	whereClause := []*ast.WhereClauseConstraint{
		ast.WhereConstraint(ast.Ty("T"), ast.InterfaceConstr(ast.Ty("Display"))),
	}
	fn := ast.Fn(
		"identity",
		[]*ast.FunctionParameter{
			ast.Param("value", ast.Ty("T")),
		},
		[]ast.Statement{
			ast.ID("value"),
		},
		ast.Ty("T"),
		[]*ast.GenericParameter{genericParam},
		whereClause,
		false,
		false,
	)
	module := ast.NewModule([]ast.Statement{displayIface, fn}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	typ, ok := checker.global.Lookup("identity")
	if !ok {
		t.Fatalf("expected function type recorded for identity")
	}
	fnType, ok := typ.(FunctionType)
	if !ok {
		t.Fatalf("expected FunctionType, got %#v", typ)
	}
	if len(fnType.TypeParams) != 1 {
		t.Fatalf("expected 1 type parameter, got %d", len(fnType.TypeParams))
	}
	if fnType.TypeParams[0].Name != "T" {
		t.Fatalf("expected type parameter name T, got %q", fnType.TypeParams[0].Name)
	}
	if len(fnType.TypeParams[0].Constraints) != 1 {
		t.Fatalf("expected 1 generic constraint, got %d", len(fnType.TypeParams[0].Constraints))
	}
	if constraintName := typeName(fnType.TypeParams[0].Constraints[0]); constraintName != "Display" {
		t.Fatalf("expected constraint interface Display, got %q", constraintName)
	}
	if len(fnType.Where) != 1 || fnType.Where[0].TypeParam != "T" {
		t.Fatalf("expected where clause recorded for T, got %#v", fnType.Where)
	}
	if len(fnType.Params) != 1 {
		t.Fatalf("expected 1 parameter type, got %d", len(fnType.Params))
	}
	if paramTypeName := typeName(fnType.Params[0]); paramTypeName != "T" {
		t.Fatalf("expected parameter type param reference, got %q", paramTypeName)
	}
	if returnTypeName := typeName(fnType.Return); returnTypeName != "T" {
		t.Fatalf("expected return type param reference, got %q", returnTypeName)
	}
}
func TestStringInterpolationInfersStringType(t *testing.T) {
	checker := New()
	assign := ast.Assign(ast.ID("name"), ast.Str("world"))
	interp := ast.Interp(ast.Str("Hello, "), ast.ID("name"))
	module := ast.NewModule([]ast.Statement{assign, interp}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	typ, ok := checker.infer[interp]
	if !ok {
		t.Fatalf("expected interpolation inference entry")
	}
	if typeName(typ) != "String" {
		t.Fatalf("expected interpolation to yield String, got %q", typeName(typ))
	}
}
func TestStringInterpolationAllowsNonStringPartsForNow(t *testing.T) {
	checker := New()
	assign := ast.Assign(ast.ID("count"), ast.Int(42))
	interp := ast.Interp(ast.Str("Count: "), ast.ID("count"))
	module := ast.NewModule([]ast.Statement{assign, interp}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for interpolation, got %v", diags)
	}
}
func TestRethrowAllowedInsideRescue(t *testing.T) {
	checker := New()
	errorStruct := ast.StructDef(
		"Error",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("String"), "message"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	raiseBlock := ast.Block(
		ast.Raise(
			ast.StructLit(
				[]*ast.StructFieldInitializer{
					ast.FieldInit(ast.Str("boom"), "message"),
				},
				false,
				"Error",
				nil,
				nil,
			),
		),
	)
	rescue := ast.Rescue(
		raiseBlock,
		ast.Mc(ast.Wc(), ast.Block(ast.Rethrow())),
	)
	module := ast.NewModule([]ast.Statement{errorStruct, rescue}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for rethrow inside rescue, got %v", diags)
	}
}

func TestCheckerReportsStructRedeclaringInferredTypeParam(t *testing.T) {
	checker := New()
	structDef := ast.StructDef(
		"T",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("i32"), "value"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	fn := ast.Fn(
		"wrap",
		[]*ast.FunctionParameter{
			ast.Param("value", ast.Ty("T")),
		},
		[]ast.Statement{
			structDef,
			ast.Ret(ast.ID("value")),
		},
		ast.Ty("T"),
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
	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(diags))
	}
	if want := "cannot redeclare inferred type parameter 'T'"; !strings.Contains(diags[0].Message, want) {
		t.Fatalf("expected diagnostic containing %q, got %q", want, diags[0].Message)
	}
}

func TestCheckerReportsTypeAliasRedeclaringInferredTypeParam(t *testing.T) {
	checker := New()
	alias := ast.NewTypeAliasDefinition(ast.ID("T"), ast.Ty("i64"), nil, nil, false)
	fn := ast.Fn(
		"convert",
		[]*ast.FunctionParameter{
			ast.Param("value", ast.Ty("T")),
		},
		[]ast.Statement{
			alias,
			ast.Ret(ast.ID("value")),
		},
		ast.Ty("T"),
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
	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(diags))
	}
	if want := "cannot redeclare inferred type parameter 'T'"; !strings.Contains(diags[0].Message, want) {
		t.Fatalf("expected diagnostic containing %q, got %q", want, diags[0].Message)
	}
}
func TestRethrowOutsideRescueProducesDiagnostic(t *testing.T) {
	checker := New()
	module := ast.NewModule([]ast.Statement{ast.Rethrow()}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) == 0 {
		t.Fatalf("expected diagnostic for rethrow outside rescue")
	}
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "rethrow is only valid inside rescue handlers") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing rethrow diagnostic: %v", diags)
	}
}
func TestLabeledBreakRequiresBreakpoint(t *testing.T) {
	checker := New()
	module := ast.NewModule([]ast.Statement{ast.Brk("missing", nil)}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) == 0 {
		t.Fatalf("expected diagnostic for labeled break without breakpoint")
	}
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "unknown break label") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing labeled break diagnostic: %v", diags)
	}
}
func TestLabeledBreakInsideBreakpoint(t *testing.T) {
	checker := New()
	breakpoint := ast.Bp("loop", ast.Brk("loop", ast.Int(1)))
	module := ast.NewModule([]ast.Statement{breakpoint}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for labeled break inside breakpoint, got %v", diags)
	}
}
func TestStructMemberAccessInfersFieldType(t *testing.T) {
	checker := New()
	structDef := ast.StructDef(
		"Point",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("i32"), "x"),
			ast.FieldDef(ast.Ty("i32"), "y"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	literal := ast.StructLit(
		[]*ast.StructFieldInitializer{
			ast.FieldInit(ast.Int(5), "x"),
			ast.FieldInit(ast.Int(6), "y"),
		},
		false,
		"Point",
		nil,
		nil,
	)
	assign := ast.Assign(ast.ID("pt"), literal)
	member := ast.Member(ast.ID("pt"), "x")
	module := ast.NewModule([]ast.Statement{structDef, assign, member}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	memberType, ok := checker.infer[member]
	if !ok {
		t.Fatalf("expected inference for member access")
	}
	if typeName(memberType) != "i32" {
		t.Fatalf("expected field type i32, got %q", typeName(memberType))
	}
}
func TestStructMemberAccessMissingField(t *testing.T) {
	checker := New()
	structDef := ast.StructDef(
		"Point",
		[]*ast.StructFieldDefinition{
			ast.FieldDef(ast.Ty("i32"), "x"),
		},
		ast.StructKindNamed,
		nil,
		nil,
		false,
	)
	assign := ast.Assign(
		ast.ID("pt"),
		ast.StructLit(
			[]*ast.StructFieldInitializer{
				ast.FieldInit(ast.Int(1), "x"),
			},
			false,
			"Point",
			nil,
			nil,
		),
	)
	member := ast.Member(ast.ID("pt"), "z")
	module := ast.NewModule([]ast.Statement{structDef, assign, member}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) == 0 {
		t.Fatalf("expected diagnostic for missing field")
	}
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "has no member 'z'") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing field diagnostic not found: %v", diags)
	}
}
func TestArrayLiteralInfersElementType(t *testing.T) {
	checker := New()
	arr := ast.Arr(ast.Int(1), ast.Int(2), ast.Int(3))
	assign := ast.Assign(ast.ID("values"), arr)
	module := ast.NewModule([]ast.Statement{assign}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	arrType, ok := checker.infer[arr]
	if !ok {
		t.Fatalf("expected inference entry for array literal")
	}
	array, ok := arrType.(ArrayType)
	if !ok {
		t.Fatalf("expected ArrayType, got %#v", arrType)
	}
	if array.Element == nil {
		t.Fatalf("expected element type information")
	}
	if typeName(array.Element) != "i32" {
		t.Fatalf("expected element type i32, got %q", typeName(array.Element))
	}
}
func TestArrayLiteralElementTypeMismatchProducesDiagnostic(t *testing.T) {
	checker := New()
	arr := ast.Arr(ast.Int(1), ast.Str("two"))
	module := ast.NewModule([]ast.Statement{arr}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected mixed element types to merge into a union, got diagnostics: %v", diags)
	}
	arrType, ok := checker.infer[arr]
	if !ok {
		t.Fatalf("expected inference entry for array literal")
	}
	array, ok := arrType.(ArrayType)
	if !ok {
		t.Fatalf("expected ArrayType, got %#v", arrType)
	}
	union, ok := array.Element.(UnionLiteralType)
	if !ok {
		t.Fatalf("expected union element type, got %T", array.Element)
	}
	if len(union.Members) != 2 {
		t.Fatalf("expected two union members, got %d", len(union.Members))
	}
}
func TestEmptyArrayLiteralDefaultsToUnknownElement(t *testing.T) {
	checker := New()
	arr := ast.Arr()
	module := ast.NewModule([]ast.Statement{arr}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "cannot infer the element type of []") {
		t.Fatalf("expected the open element type to be reported, got %v", diags)
	}
	arrType, ok := checker.infer[arr]
	if !ok {
		t.Fatalf("expected inference entry for empty array")
	}
	array, ok := arrType.(ArrayType)
	if !ok {
		t.Fatalf("expected ArrayType, got %#v", arrType)
	}
	if array.Element == nil || !isUnknownType(array.Element) {
		t.Fatalf("expected unknown element type, got %#v", array.Element)
	}
}
func TestArrayIndexExpressionInfersElementType(t *testing.T) {
	checker := New()
	assign := ast.Assign(ast.ID("items"), ast.Arr(ast.Int(1), ast.Int(2)))
	index := ast.Index(ast.ID("items"), ast.Int(1))
	module := ast.NewModule([]ast.Statement{assign, ast.OrElse(index, nil)}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	idxType, ok := checker.infer[index]
	if !ok {
		t.Fatalf("expected inference entry for index expression")
	}
	applied, ok := idxType.(AppliedType)
	if !ok {
		t.Fatalf("expected index expression to have Result type, got %T", idxType)
	}
	base, ok := applied.Base.(StructType)
	if !ok || base.StructName != "Result" {
		t.Fatalf("expected Result base, got %#v", applied.Base)
	}
	if len(applied.Arguments) != 1 || typeName(applied.Arguments[0]) != "i32" {
		t.Fatalf("expected Result i32, got %#v", idxType)
	}
}
func TestArrayIndexExpressionRequiresIntegerIndex(t *testing.T) {
	checker := New()
	assign := ast.Assign(ast.ID("items"), ast.Arr(ast.Int(1), ast.Int(2)))
	index := ast.Index(ast.ID("items"), ast.Str("oops"))
	module := ast.NewModule([]ast.Statement{assign, index}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "index must be an integer") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected integer index diagnostic, got %v", diags)
	}
}
func TestIndexingNonArrayProducesDiagnostic(t *testing.T) {
	checker := New()
	assign := ast.Assign(ast.ID("value"), ast.Int(5))
	index := ast.Index(ast.ID("value"), ast.Int(0))
	module := ast.NewModule([]ast.Statement{assign, index}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "cannot index into type") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected cannot index diagnostic, got %v", diags)
	}
}
func TestRangeExpressionProducesRangeType(t *testing.T) {
	checker := New()
	rangeExpr := ast.Range(ast.Int(1), ast.Int(3), true)
	module := ast.NewModule([]ast.Statement{rangeExpr}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	typ, ok := checker.infer[rangeExpr]
	if !ok {
		t.Fatalf("expected inference entry for range expression")
	}
	rt, ok := typ.(RangeType)
	if !ok {
		t.Fatalf("expected RangeType, got %#v", typ)
	}
	if rt.Element == nil || typeName(rt.Element) != "i32" {
		t.Fatalf("expected range element type i32, got %#v", rt.Element)
	}
}

func TestRangeExpressionFreezesUniqueProtocolImplementation(t *testing.T) {
	checker := New()
	implementation := ast.Impl(
		"Range",
		ast.Ty("Factory"),
		nil,
		nil,
		[]*ast.GenericParameter{ast.GenericParam("T")},
		[]ast.TypeExpression{ast.Ty("T"), ast.Ty("T"), ast.Ty("T")},
		nil,
		false,
	)
	checker.implementations = []ImplementationSpec{{
		InterfaceName: "Range",
		TypeParams:    []GenericParamSpec{{Name: "T"}},
		Target:        StructType{StructName: "Factory"},
		InterfaceArgs: []Type{
			TypeParameterType{ParameterName: "T"},
			TypeParameterType{ParameterName: "T"},
			TypeParameterType{ParameterName: "T"},
		},
		Definition: implementation,
	}}
	rangeExpr := ast.Range(ast.Int(1), ast.Int(3), true)
	diagnostics, inferred := checker.checkRangeExpression(
		NewEnvironment(nil),
		rangeExpr,
	)
	if len(diagnostics) != 0 {
		t.Fatalf("range diagnostics = %v", diagnostics)
	}
	if _, ok := inferred.(RangeType); !ok {
		t.Fatalf("range inference = %#v", inferred)
	}
	selection, ok := checker.methodSelections[rangeExpr]
	if !ok || selection.Kind != MethodSelectionImplementation ||
		selection.Implementation != implementation {
		t.Fatalf("range selection = %#v", selection)
	}
}
func TestRangeExpressionRequiresNumericBounds(t *testing.T) {
	checker := New()
	rangeExpr := ast.Range(ast.Str("a"), ast.Int(3), false)
	module := ast.NewModule([]ast.Statement{rangeExpr}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "range start must be an integer or a char") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected numeric start diagnostic, got %v", diags)
	}
}
func TestRangeExpressionRejectsNonIntegerBounds(t *testing.T) {
	checker := New()
	rangeExpr := ast.Range(ast.Int(1), ast.Flt(1.5), true)
	module := ast.NewModule([]ast.Statement{rangeExpr}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "range end must be an integer or a char") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected range end numeric diagnostic, got %v", diags)
	}
}
func TestPropagationExtractsSuccessBranch(t *testing.T) {
	checker := New()
	assign := ast.Assign(ast.ID("handle"), ast.Spawn(ast.Int(10)))
	valueCall := ast.CallExpr(ast.Member(ast.ID("handle"), "value"))
	prop := ast.Prop(valueCall)
	fn := ast.Fn("run", nil, []ast.Statement{assign, prop}, nil, nil, nil, false, false)
	module := ast.NewModule([]ast.Statement{fn}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
	propType, ok := checker.infer[prop]
	if !ok {
		t.Fatalf("expected propagation inference entry")
	}
	if propType == nil || typeName(propType) != "i32" {
		t.Fatalf("expected propagation to produce i32, got %#v", propType)
	}
}
func TestPropagationRequiresFutureErrorUnion(t *testing.T) {
	checker := New()
	prop := ast.Prop(ast.Int(5))
	fn := ast.Fn("run", nil, []ast.Statement{prop}, nil, nil, nil, false, false)
	module := ast.NewModule([]ast.Statement{fn}, nil, nil)
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "'!' requires an Option or Result value") {
		t.Fatalf("expected a diagnostic for propagation on non-union type, got %v", diags)
	}
}

func TestFunctionReturnAcceptsImplementationForInterfaceUnion(t *testing.T) {
	checker := New()
	module := ast.Mod(
		[]ast.Statement{
			ast.Iface("Marker", nil, nil, nil, nil, nil, false),
			ast.StructDef("Issue", nil, ast.StructKindNamed, nil, nil, false),
			ast.Impl("Marker", ast.Ty("Issue"), nil, nil, nil, nil, nil, false),
			ast.Fn(
				"make_issue",
				nil,
				[]ast.Statement{ast.Ret(ast.StructLit(nil, false, "Issue", nil, nil))},
				ast.UnionT(ast.Ty("i32"), ast.Ty("Marker")),
				nil, nil, false, false,
			),
		},
		nil,
		ast.Pkg([]interface{}{"main"}, false),
	)

	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("CheckModule returned error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}
