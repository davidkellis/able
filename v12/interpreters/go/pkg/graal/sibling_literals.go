package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// siblingLiteralType applies the sibling rule of spec 6.1.1 to array
// elements and if/match results: when every typed sibling has the same
// primitive number type, the literal-only siblings adopt it (`[b, 0]` with
// `b: u8` is `Array u8`). types[i] is the type inferred for exprs[i] without
// context; a nil expression is ignored.
func siblingLiteralType(exprs []ast.Expression, types []valType) (valType, bool) {
	var shared valType
	found, untyped := false, false
	for idx, expr := range exprs {
		if expr == nil || idx >= len(types) {
			continue
		}
		if typechecker.UntypedNumericExpression(expr) {
			untyped = true
			continue
		}
		if types[idx].kind == kindNever {
			continue
		}
		typ := valueType(types[idx])
		if !typ.numeric() {
			return valType{}, false
		}
		if found && !typ.same(shared) {
			return valType{}, false
		}
		shared, found = typ, true
	}
	if !found || !untyped {
		return valType{}, false
	}
	if shared.integer() {
		// A float literal never adopts an integer type; ordinary joining applies.
		for _, expr := range exprs {
			if expr != nil && typechecker.UntypedNumericExpression(expr) && containsFloatLiteral(expr) {
				return valType{}, false
			}
		}
	}
	return shared, true
}

// siblingArray is the one array type among the typed branches of an if, match
// or rescue. An empty array literal in another branch takes it.
type siblingArray struct {
	typ   valType
	mixed bool
}

func (s *siblingArray) add(typ valType) {
	if typ.kind != kindArray {
		return
	}
	s.mixed = s.mixed || s.typ.kind == kindArray && !s.typ.same(typ)
	s.typ = typ
}

// openEmptyArray reports an empty array literal without a type yet.
func (g *gen) openEmptyArray(expr ast.Expression) bool {
	literal, ok := expr.(*ast.ArrayLiteral)
	if !ok || len(literal.Elements) != 0 || g.hinted {
		return false
	}
	_, typed := g.comparedLiterals[literal]
	return !typed
}

func (g *gen) adoptSiblingArray(literal ast.Expression, sibling siblingArray) {
	if sibling.typ.kind == kindArray && !sibling.mixed {
		g.typeComparedLiteral(literal, sibling.typ)
	}
}

// operandContext hides the expected type of a comparison or arithmetic
// expression from its operands until the returned function runs. A comparison's
// is its bool result's, and arithmetic takes its type from the typed operand
// (spec 6.1.1). Only a literal-only expression adopts the expected type, and the
// left operand of a count operator has a context of its own.
func (g *gen) operandContext(expr *ast.BinaryExpression) func() {
	if !g.hinted {
		return func() {}
	}
	if !isComparison(expr.Operator) &&
		(!arithmetic(expr.Operator) || countOperator(expr.Operator) || typechecker.UntypedNumericExpression(expr) || g.ownsPlaceholder(expr)) {
		return func() {}
	}
	previous, hinted := g.hint, g.hinted
	g.hinted = false
	return func() { g.hint, g.hinted = previous, hinted }
}

func containsFloatLiteral(expr ast.Expression) bool {
	switch e := expr.(type) {
	case *ast.FloatLiteral:
		return true
	case *ast.UnaryExpression:
		return e != nil && containsFloatLiteral(e.Operand)
	case *ast.BinaryExpression:
		return e != nil && (containsFloatLiteral(e.Left) || containsFloatLiteral(e.Right))
	}
	return false
}

// resultExpression is the expression that produces a branch's value: the
// branch itself or the final expression of a (nested) block.
func resultExpression(expr ast.Expression) ast.Expression {
	for {
		block, ok := expr.(*ast.BlockExpression)
		if !ok || block == nil {
			return expr
		}
		if len(block.Body) == 0 {
			return nil
		}
		last, ok := block.Body[len(block.Body)-1].(ast.Expression)
		if !ok {
			return nil
		}
		expr = last
	}
}
