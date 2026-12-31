package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// adoptFloatSiblings types whole-number literals beside float literals as f64
// (spec 6.1.1), where nothing is expected. siblings are the elements, map values
// or results of branches with the given types so far, which it updates. The
// type stays with the literals, so that they are emitted with it.
func (g *gen) adoptFloatSiblings(siblings []ast.Expression, types []valType) {
	if g.hinted || len(siblings) != len(types) {
		return
	}
	numbers, depth, ok := typechecker.FloatLiteralSiblings(siblings, func(i int) bool {
		return !slices.ContainsFunc(patternAlternatives(types[i]), func(typ valType) bool {
			return typ.numeric() || typ.kind == kindArray || typ.kind == kindDyn || typ.kind == kindFieldValue
		})
	})
	if !ok {
		return
	}
	for _, number := range numbers {
		g.adoptLiteral(number, doubleType())
	}
	typ := doubleType()
	for range depth {
		typ = arrayType(typ)
	}
	for i, expr := range siblings {
		if typechecker.FloatLiteralSibling(expr) {
			types[i] = typ
		}
	}
}

// adoptLiteralSiblings applies both sibling rules to the results of a form that
// emits each of them where it stands.
func (g *gen) adoptLiteralSiblings(siblings []ast.Expression, types []valType) {
	if g.hinted || len(siblings) != len(types) {
		return
	}
	g.adoptFloatSiblings(siblings, types)
	shared, ok := siblingLiteralType(siblings, types)
	if !ok {
		return
	}
	for i, expr := range siblings {
		if typechecker.UntypedNumericExpression(expr) {
			g.adoptLiteral(expr, shared)
			types[i] = shared
		}
	}
}

func (g *gen) adoptLiteral(expr ast.Expression, typ valType) {
	switch n := expr.(type) {
	case *ast.IntegerLiteral, *ast.FloatLiteral:
		if g.adoptedLiterals == nil {
			g.adoptedLiterals = map[ast.Expression]valType{}
		}
		g.adoptedLiterals[expr] = typ
	case *ast.UnaryExpression:
		g.adoptLiteral(n.Operand, typ)
	case *ast.BinaryExpression:
		g.adoptLiteral(n.Left, typ)
		if !countOperator(n.Operator) {
			g.adoptLiteral(n.Right, typ)
		}
	}
}
