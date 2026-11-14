package typechecker

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestAssignmentValueIncludesRequiredConversion(t *testing.T) {
	for _, name := range []string{"binding", "typed", "typed_guard", "typed_raw", "typed_guard_raw", "field", "index"} {
		t.Run(name, func(t *testing.T) {
			checker := New()
			env := checker.global.Extend()
			env.Define("x", IntegerType{Suffix: "i64"})
			env.Define("raw", UnknownType{})
			env.Define("box", StructInstanceType{StructName: "Box", Fields: map[string]Type{"value": IntegerType{Suffix: "i64"}}})
			env.Define("items", ArrayType{Element: IntegerType{Suffix: "i64"}})
			var target ast.AssignmentTarget = ast.ID("x")
			switch name {
			case "typed", "typed_raw":
				target = ast.TypedP(ast.ID("x"), ast.Ty("i64"))
			case "typed_guard", "typed_guard_raw":
				target = ast.TypedP(ast.ID("x"), ast.Ty("i32"))
			case "field":
				target = ast.Member(ast.ID("box"), "value")
			case "index":
				target = ast.NewIndexExpression(ast.ID("items"), ast.Int(0))
			}
			suffix := ast.IntegerTypeI32
			var rhs ast.Expression = ast.IntTyped(13, &suffix)
			if name == "typed_raw" || name == "typed_guard_raw" {
				rhs = ast.ID("raw")
			}
			expression := ast.AssignOp(ast.AssignmentAssign, target, rhs)
			diagnostics, got := checker.checkExpression(env, expression)
			var want Type = IntegerType{Suffix: "i64"}
			if name == "index" || name == "typed_guard" || name == "typed_raw" || name == "typed_guard_raw" {
				want = AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{want}}
			}
			if len(diagnostics) != 0 || !exactTypeEquivalent(got, want) {
				t.Fatalf("got %s, want %s; diagnostics %v", typeName(got), typeName(want), diagnostics)
			}
			if name == "binding" || name == "typed" || name == "typed_guard" || name == "typed_raw" || name == "typed_guard_raw" {
				bound, _ := env.Lookup("x")
				if !exactTypeEquivalent(bound, IntegerType{Suffix: "i64"}) {
					t.Fatalf("stored binding type %s, want i64", typeName(bound))
				}
			}
			original, _ := checker.infer.get(rhs)
			if name == "typed_raw" || name == "typed_guard_raw" {
				return
			}
			if integer, ok := original.(IntegerType); !ok || integer.Suffix != "i32" {
				t.Fatalf("source suffix lost: %#v", original)
			}
		})
	}
}

func TestRefutableAssignmentRetainsDeclaredDestination(t *testing.T) {
	checker := New()
	env := checker.global.Extend()
	env.Define("x", IntegerType{Suffix: "i64"})
	env.Define("value", UnionLiteralType{Members: []Type{IntegerType{Suffix: "i32"}, PrimitiveType{Kind: PrimitiveString}}})
	for _, annotation := range []string{"i64", "i32"} {
		expression := ast.AssignOp(ast.AssignmentAssign, ast.TypedP(ast.ID("x"), ast.Ty(annotation)), ast.ID("value"))
		checker.markConditionAssignment(expression) // refutable only as a condition (spec 5.2)
		diagnostics, got := checker.checkExpression(env, expression)
		want := AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{IntegerType{Suffix: "i64"}}}
		if len(diagnostics) != 0 || !exactTypeEquivalent(got, want) {
			t.Errorf("%s: got %s want %s: %v", annotation, typeName(got), typeName(want), diagnostics)
		}
		bound, _ := env.Lookup("x")
		if !exactTypeEquivalent(bound, IntegerType{Suffix: "i64"}) {
			t.Errorf("%s changed declared destination to %s", annotation, typeName(bound))
		}
	}
}

func TestAssignmentGuardRejectsIncompatibleDestination(t *testing.T) {
	checker := New()
	env := checker.global.Extend()
	env.Define("x", IntegerType{Suffix: "i64"})
	expression := ast.AssignOp(ast.AssignmentAssign, ast.TypedP(ast.ID("x"), ast.Ty("String")), ast.Str("wrong"))
	diagnostics, _ := checker.checkExpression(env, expression)
	if len(diagnostics) != 1 {
		t.Fatalf("expected incompatible annotation diagnostic, got %v", diagnostics)
	}
	bound, _ := env.Lookup("x")
	if !exactTypeEquivalent(bound, IntegerType{Suffix: "i64"}) {
		t.Fatalf("changed declared destination to %s", typeName(bound))
	}
}

func TestRefutableAssignmentCoversAllSourceAlternatives(t *testing.T) {
	for _, source := range []Type{
		UnionType{UnionName: "Value", Variants: []Type{IntegerType{Suffix: "i32"}, PrimitiveType{Kind: PrimitiveString}}},
		NullableType{Inner: IntegerType{Suffix: "i32"}},
		AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{IntegerType{Suffix: "i32"}}},
	} {
		checker := New()
		env := checker.global.Extend()
		env.Define("x", IntegerType{Suffix: "i64"})
		env.Define("value", source)
		expression := ast.AssignOp(ast.AssignmentAssign, ast.TypedP(ast.ID("x"), ast.Ty("i64")), ast.ID("value"))
		checker.markConditionAssignment(expression) // refutable only as a condition (spec 5.2)
		diagnostics, got := checker.checkExpression(env, expression)
		want := AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{IntegerType{Suffix: "i64"}}}
		if len(diagnostics) != 0 || !exactTypeEquivalent(got, want) {
			t.Fatalf("%s: got %s want %s: %v", typeName(source), typeName(got), typeName(want), diagnostics)
		}
	}
}
func TestFloatingAssignmentGuardWidensIntoDestination(t *testing.T) {
	checker := New()
	env := checker.global.Extend()
	env.Define("x", FloatType{Suffix: "f64"})
	env.Define("value", FloatType{Suffix: "f32"})
	expression := ast.AssignOp(ast.AssignmentAssign, ast.TypedP(ast.ID("x"), ast.Ty("f32")), ast.ID("value"))
	diagnostics, got := checker.checkExpression(env, expression)
	want := AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{FloatType{Suffix: "f64"}}}
	if len(diagnostics) != 0 || !exactTypeEquivalent(got, want) {
		t.Fatalf("got %s want %s: %v", typeName(got), typeName(want), diagnostics)
	}
	bound, _ := env.Lookup("x")
	if !exactTypeEquivalent(bound, FloatType{Suffix: "f64"}) {
		t.Fatalf("changed destination to %s", typeName(bound))
	}
	if typeAssignable(FloatType{Suffix: "f64"}, FloatType{Suffix: "f32"}) || typeAssignable(ArrayType{Element: FloatType{Suffix: "f32"}}, ArrayType{Element: FloatType{Suffix: "f64"}}) {
		t.Fatal("widening weakened narrowing or nominal invariance")
	}
}

func TestAssignmentGuardRejectsPartlyIncompatibleUnion(t *testing.T) {
	checker := New()
	checker.global.Define("Guard", UnionType{UnionName: "Guard", Variants: []Type{IntegerType{Suffix: "i32"}, PrimitiveType{Kind: PrimitiveString}}})
	env := checker.global.Extend()
	env.Define("x", IntegerType{Suffix: "i64"})
	suffix := ast.IntegerTypeI32
	expression := ast.AssignOp(ast.AssignmentAssign, ast.TypedP(ast.ID("x"), ast.Ty("Guard")), ast.IntTyped(13, &suffix))
	diagnostics, _ := checker.checkExpression(env, expression)
	if len(diagnostics) != 1 {
		t.Fatalf("expected incompatible annotation diagnostic, got %v", diagnostics)
	}
	bound, _ := env.Lookup("x")
	if !exactTypeEquivalent(bound, IntegerType{Suffix: "i64"}) {
		t.Fatalf("changed declared destination to %s", typeName(bound))
	}
}

func TestSerialAssignmentUsesDeclaredUnionAfterFlowNarrowing(t *testing.T) {
	checker := New()
	env := checker.global.Extend()
	declared := UnionLiteralType{Members: []Type{IntegerType{Suffix: "i64"}, PrimitiveType{Kind: PrimitiveString}}}
	env.Define("value", declared)
	env.declareBindingType("value", declared)
	suffix := ast.IntegerTypeI32
	first := ast.AssignOp(ast.AssignmentAssign, ast.ID("value"), ast.IntTyped(13, &suffix))
	diagnostics, got := checker.checkExpression(env, first)
	if len(diagnostics) != 0 || !exactTypeEquivalent(got, IntegerType{Suffix: "i64"}) {
		t.Fatalf("first assignment: %s, %v", typeName(got), diagnostics)
	}
	for _, target := range []ast.AssignmentTarget{ast.ID("value"), ast.TypedP(ast.ID("value"), ast.Ty("String"))} {
		expression := ast.AssignOp(ast.AssignmentAssign, target, ast.Str("ok"))
		diagnostics, got = checker.checkExpression(env, expression)
		var want Type = PrimitiveType{Kind: PrimitiveString}
		if _, guarded := target.(*ast.TypedPattern); guarded {
			want = AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{want}}
		}
		if len(diagnostics) != 0 || !exactTypeEquivalent(got, want) {
			t.Fatalf("later assignment: %s, want %s: %v", typeName(got), typeName(want), diagnostics)
		}
	}
}
