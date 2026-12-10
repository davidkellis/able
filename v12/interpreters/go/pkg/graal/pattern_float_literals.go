package graal

import "able/interpreter-go/pkg/ast"

// A float literal pattern matches when `subject == literal` would (spec
// 10.3.5): an unsuffixed literal adopts the subject's float type (spec
// 6.1.1), so NaN never matches and -0.0 matches 0.0.
func floatPatternMatches(lit *ast.FloatLiteral, expect valType) bool {
	if !expect.floating() {
		return false
	}
	if lit.FloatType == nil {
		return true
	}
	if *lit.FloatType == ast.FloatTypeF32 {
		return expect.kind == kindFloat
	}
	return expect.kind == kindDouble
}

func (g *gen) emitFloatLiteralTest(lit *ast.FloatLiteral, subject valType, next string) error {
	got, err := g.emitExpected(lit, subject)
	if err != nil {
		return err
	}
	if !got.same(subject) {
		return g.fail(lit, "pattern type does not match the subject")
	}
	g.a.floatCompare(subject.vinfo(), false)
	g.a.ifBranch(0x9a, next)
	return nil
}
