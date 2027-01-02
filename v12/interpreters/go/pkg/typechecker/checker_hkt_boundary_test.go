package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestRuntimeFieldRejectsUnboundTypeConstructor(t *testing.T) {
	field := ast.NewStructFieldDefinition(
		ast.Gen(ast.Ty("Array"), ast.WildT()),
		ast.ID("values"),
	)
	module := ast.Mod(
		[]ast.Statement{
			ast.StructDef("Bad", []*ast.StructFieldDefinition{field}, ast.StructKindNamed, nil, nil, false),
		},
		nil,
		nil,
	)

	checker := New()
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("CheckModule returned error: %v", err)
	}
	assertUnboundValueTypeDiagnostic(t, diags)
}

func TestTypeConstructorAliasCannotAnnotateRuntimeValue(t *testing.T) {
	alias := ast.NewTypeAliasDefinition(
		ast.ID("AnyArray"),
		ast.Gen(ast.Ty("Array"), ast.WildT()),
		nil,
		nil,
		false,
	)
	binding := ast.Assign(
		ast.TypedP(ast.ID("values"), ast.Ty("AnyArray")),
		ast.Arr(ast.Int(1), ast.Int(2)),
	)
	module := ast.Mod([]ast.Statement{alias, binding}, nil, nil)

	checker := New()
	diags, err := checker.CheckModule(module)
	if err != nil {
		t.Fatalf("CheckModule returned error: %v", err)
	}
	assertUnboundValueTypeDiagnostic(t, diags)
}

func TestTypeConstructorAliasDeclarationRemainsValid(t *testing.T) {
	alias := ast.NewTypeAliasDefinition(
		ast.ID("AnyArray"),
		ast.Gen(ast.Ty("Array"), ast.WildT()),
		nil,
		nil,
		false,
	)

	checker := New()
	diags, err := checker.CheckModule(ast.Mod([]ast.Statement{alias}, nil, nil))
	if err != nil {
		t.Fatalf("CheckModule returned error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected constructor alias declaration to remain valid, got %v", diags)
	}
}

func TestAppliedFunctionParameterIsAConstructorParameter(t *testing.T) {
	keep := func(params ...*ast.GenericParameter) *ast.FunctionDefinition {
		return ast.Fn("keep", []*ast.FunctionParameter{ast.Param("value", ast.Gen(ast.Ty("F"), ast.Ty("T")))},
			[]ast.Statement{ast.ID("value")}, ast.Gen(ast.Ty("F"), ast.Ty("T")), params, nil, false, false)
	}
	for _, def := range []*ast.FunctionDefinition{keep(ast.GenericParam("F"), ast.GenericParam("T")), keep()} {
		diags, err := New().CheckModule(ast.Mod([]ast.Statement{def}, nil, nil))
		if err != nil || len(diags) != 0 {
			t.Fatalf("CheckModule: %v, %v", diags, err)
		}
		if f := def.GenericParams[0]; f.Name.Name != "F" || f.Places != 1 || def.GenericParams[1].Places != 0 {
			t.Fatalf("want F with one open place and T with none, got %s", ast.FunctionLabel(def))
		}
	}
}

func TestStructParameterCannotBeApplied(t *testing.T) {
	field := ast.NewStructFieldDefinition(ast.Gen(ast.Ty("F"), ast.Ty("i32")), ast.ID("value"))
	def := ast.StructDef("Wrap", []*ast.StructFieldDefinition{field}, ast.StructKindNamed, []*ast.GenericParameter{ast.GenericParam("F")}, nil, false)
	diags, err := New().CheckModule(ast.Mod([]ast.Statement{def}, nil, nil))
	if err != nil || len(diags) != 1 || !strings.Contains(diags[0].Message, "F is an ordinary type parameter here and cannot be applied") {
		t.Fatalf("want one diagnostic for F, got %v, %v", diags, err)
	}
}

func assertUnboundValueTypeDiagnostic(t *testing.T, diags []Diagnostic) {
	t.Helper()
	for _, diag := range diags {
		if strings.Contains(diag.Message, "runtime value types must bind every type argument") {
			return
		}
	}
	t.Fatalf("expected unbound runtime value type diagnostic, got %v", diags)
}
