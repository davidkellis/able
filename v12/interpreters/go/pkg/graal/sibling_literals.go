package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// siblingLiteralType applies the sibling rule of spec 6.1.1 to array
// elements and if/match results: when every typed sibling has the same
// primitive number type, the literal-only siblings adopt it (`[b, 0]` with
// `b: u8` is `Array u8`). types[i] is the type inferred for exprs[i] without
// context; a nil expression is ignored.
func siblingLiteralType(exprs []ast.Expression, types []valType) (valType, bool) {
	shared, ok := typedSiblingType(exprs, types)
	if !ok || shared.integer() && slices.ContainsFunc(exprs, typechecker.UntypedFloatExpression) {
		return valType{}, false // A float literal never adopts an integer type; ordinary joining applies.
	}
	return shared, true
}

// typedSiblingType is the primitive number type that all typed siblings of a
// literal-only expression have.
func typedSiblingType(exprs []ast.Expression, types []valType) (valType, bool) {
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
	if shared.floating() && typechecker.HindersFloatSiblings(exprs) {
		return valType{}, false
	}
	return shared, true
}

// siblingTypes are the types of the branches of an if, match or rescue that have
// one of their own. An empty array or map literal in another branch takes the one
// array or map type among them.
type siblingTypes []valType

func (s *siblingTypes) add(typ valType) { *s = append(*s, typ) }

// openEmptyLiteral reports an empty array or map literal without a type yet
// where nothing is expected.
func (g *gen) openEmptyLiteral(expr ast.Expression) bool {
	return !g.hinted && g.untypedEmptyLiteral(expr)
}

func (g *gen) untypedEmptyLiteral(expr ast.Expression) bool {
	switch literal := expr.(type) {
	case *ast.ArrayLiteral:
		if len(literal.Elements) != 0 {
			return false
		}
	case *ast.MapLiteral:
		if len(literal.Elements) != 0 || len(literal.TypeArguments) != 0 {
			return false
		}
	default:
		return false
	}
	_, typed := g.comparedLiterals[expr]
	return !typed
}

// adoptSiblingType gives literal the type of its siblings. A map literal passed
// over by the scan is planned now.
func (g *gen) adoptSiblingType(literal ast.Expression, siblings siblingTypes) error {
	_, array := literal.(*ast.ArrayLiteral)
	var context valType
	for _, sibling := range siblings {
		candidate := valType{}
		switch sibling.kind {
		case kindArray, kindStruct, kindInterface, kindOption, kindResult, kindUnion:
			if !array {
				if candidate = g.mapLiteralContext(sibling); candidate.kind == kindVoid {
					continue
				}
				if _, ok := g.mapValueArgs(candidate); !ok {
					continue
				}
			} else if found, ok := arrayLiteralContext(sibling); ok && sibling.kind != kindInterface {
				candidate = found
			} else {
				continue
			}
		default:
			continue
		}
		if context.kind != kindVoid && !context.same(candidate) {
			return nil
		}
		context = candidate
	}
	if context.kind == kindVoid {
		return nil
	}
	g.typeComparedLiteral(literal, context)
	if literal, ok := literal.(*ast.MapLiteral); ok {
		return g.scanMapLiteral(literal)
	}
	return nil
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
		(!arithmetic(expr.Operator) || countOperator(expr.Operator) || typechecker.UntypedNumericExpression(expr) || g.hint.numeric() && typechecker.OpenArithmetic(expr) || g.ownsPlaceholder(expr)) {
		return func() {}
	}
	previous, hinted := g.hint, g.hinted
	g.hint, g.hinted = g.divModOperandContext(expr)
	return func() { g.hint, g.hinted = previous, hinted }
}

// divModOperandContext is the T that an expected `DivMod T` gives the literals
// of a `/%`.
func (g *gen) divModOperandContext(expr *ast.BinaryExpression) (valType, bool) {
	if !typechecker.UntypedDivMod(expr) {
		return valType{}, false
	}
	var class string
	var operand valType
	for _, want := range patternAlternatives(g.hint) {
		layout := g.layoutByClass(want.class)
		if want.kind != kindStruct || layout == nil || layout.template == nil || layout.template != primitiveDivModTemplate {
			continue
		}
		if class != "" && class != want.class {
			return valType{}, false
		}
		class, operand = want.class, layout.subst["T"]
	}
	return operand, class != "" && operand.integer()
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
