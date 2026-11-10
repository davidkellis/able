package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

func TestSafeMemberCallableTypes(t *testing.T) {
	integer := Type(IntegerType{Suffix: "i64"})
	function := Type(FunctionType{Params: []Type{integer, integer}, Return: integer})
	optionalFunction := NullableType{Inner: function}
	for _, test := range []struct {
		name     string
		field    Type
		optional bool
		args     int
		want     Type
		reject   bool
	}{
		{"capture", function, true, -1, optionalFunction, false},
		{"nullable return capture", FunctionType{Return: NullableType{Inner: integer}}, true, -1,
			NullableType{Inner: FunctionType{Return: NullableType{Inner: integer}}}, false},
		{"already optional capture", optionalFunction, true, -1, optionalFunction, false},
		{"redundant capture", function, false, -1, function, false},
		{"call", function, true, 2, NullableType{Inner: integer}, false},
		{"partial", function, true, 1, NullableType{Inner: FunctionType{Params: []Type{integer}, Return: integer}}, false},
		{"nullable return call", FunctionType{Return: NullableType{Inner: integer}}, true, 0, NullableType{Inner: integer}, false},
		{"redundant call", function, false, 2, integer, false},
		{"nullable field still needs handling", optionalFunction, true, 2, nil, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			checker := New()
			env := checker.global.Extend()
			var receiver Type = StructInstanceType{StructName: "Holder", Fields: map[string]Type{"callback": test.field}}
			if test.optional {
				receiver = NullableType{Inner: receiver}
			}
			env.Define("holder", receiver)
			env.Define("argument", integer)
			member := ast.Member(ast.ID("holder"), "callback")
			member.Safe = true
			var expr ast.Expression = member
			if test.args >= 0 {
				args := make([]ast.Expression, test.args)
				for i := range args {
					args[i] = ast.ID("argument")
				}
				expr = ast.CallExpr(member, args...)
			}
			diagnostics, inferred := checker.checkExpression(env, expr)
			if test.reject {
				for _, diagnostic := range diagnostics {
					if strings.Contains(diagnostic.Message, "cannot call non-callable") {
						return
					}
				}
				t.Fatalf("expected nullable callable rejection, got %v", diagnostics)
			}
			if len(diagnostics) != 0 || !exactTypeEquivalent(inferred, test.want) {
				t.Fatalf("got %#v, want %#v; diagnostics %v", inferred, test.want, diagnostics)
			}
			if recorded, _ := checker.infer.get(expr); !exactTypeEquivalent(recorded, test.want) {
				t.Fatalf("recorded %#v, want %#v", recorded, test.want)
			}
		})
	}
}

func TestSafeBoundMemberChecking(t *testing.T) {
	for _, source := range []string{
		`struct Counter{value:i64};methods Counter{fn #read()->i64{#value}}
fn select(counter:?Counter)->()->i64{counter?.read or {fn()->i64{0_i64}}}`,
		`struct Counter{value:i64};methods Counter{fn #add(a:i64,b:i64)->i64{#value+a+b}}
fn select(counter:?Counter)->i64->i64{counter?.add(3_i64) or {fn(n:i64)->i64{n}}}`,
		`struct Inner{value:?i64};struct Outer{inner:?Inner}
fn select(outer:?Outer)->?i64{outer?.inner?.value}`,
		`struct Counter{value:i64};methods Counter{fn #read()->?i64{#value}}
fn select(counter:?Counter)->?i64{counter?.read()}`,
	} {
		p, err := parser.NewModuleParser()
		if err != nil {
			t.Fatal(err)
		}
		module, err := p.ParseModule([]byte(source))
		p.Close()
		if err != nil {
			t.Fatal(err)
		}
		diagnostics, err := New().CheckModule(module)
		if err != nil || len(diagnostics) != 0 {
			t.Fatalf("source %s: %v, %v", source, diagnostics, err)
		}
	}
}
