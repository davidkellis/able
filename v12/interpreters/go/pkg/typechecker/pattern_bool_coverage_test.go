package typechecker

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

// Spec 8.1.2: the literal patterns `true` and `false` together cover bool,
// also as a member of a union.
func TestBoolLiteralPatternsCoverBool(t *testing.T) {
	for name, source := range map[string]string{
		"bool":          "fn f(b: bool) -> i32 { b match { case true => 1, case false => 0 } }",
		"bool_reversed": "fn f(b: bool) -> i32 { b match { case false => 0, case true => 1 } }",
		"nullable_bool": "fn f(b: ?bool) -> i32 { b match { case true => 1, case false => 0, case nil => -1 } }",
		"nil_first":     "fn f(b: ?bool) -> i32 { b match { case nil => -1, case true => 1, case false => 0 } }",
		"union_bool":    "fn f(v: bool | String) -> i32 { v match { case s: String => 2, case true => 1, case false => 0 } }",
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, source); len(diags) != 0 {
				t.Fatalf("unexpected: %v", diags)
			}
		})
	}
	for name, tc := range map[string]struct{ source, want string }{
		"only_true":       {"fn f(b: bool) -> i32 { b match { case true => 1 } }", "non-exhaustive match"},
		"guarded_false":   {"fn f(b: bool) -> i32 { b match { case true => 1, case false if b => 0 } }", "non-exhaustive match"},
		"nullable_no_nil": {"fn f(b: ?bool) -> i32 { b match { case true => 1, case false => 0 } }", "non-exhaustive match"},
		"after_both":      {"fn f(b: bool) -> i32 { b match { case true => 1, case false => 0, case _ => 2 } }", "unreachable clause"},
	} {
		t.Run(name, func(t *testing.T) {
			if diags := checkLiteralSource(t, tc.source); !diagnosticsContain(diags, tc.want) {
				t.Fatalf("want %q, got %v", tc.want, diags)
			}
		})
	}
}

func TestPatternCoverageBoolLiteralsAreExhaustive(t *testing.T) {
	both := ast.Match(ast.Bool(true), ast.Mc(ast.LitP(ast.Bool(true)), ast.Int(1)), ast.Mc(ast.LitP(ast.Bool(false)), ast.Int(0)))
	assertPatternCoverage(t, checkPatternCoverageModule(t, both), both, true)
	one := ast.Match(ast.Bool(true), ast.Mc(ast.LitP(ast.Bool(true)), ast.Int(1)))
	assertPatternCoverage(t, checkPatternCoverageModule(t, one), one, false)
}
