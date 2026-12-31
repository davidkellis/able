package graal

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// Integer width is a language property, independent of the JVM carrier.
// Small integer arithmetic uses primitive longs with exact range checks.
func integerType(bits int, unsigned bool) valType {
	if bits > 64 {
		return valType{kind: kindWide, class: wideClass, integerBits: bits, unsigned: unsigned}
	}
	if bits == 64 && !unsigned {
		return longType()
	}
	return valType{kind: kindLong, integerBits: bits, unsigned: unsigned}
}

func (t valType) bits() int {
	if t.integerBits == 0 {
		return 64
	}
	return t.integerBits
}

func (t valType) integerName() string {
	if t.character {
		return "char"
	}
	prefix := "i"
	if t.unsigned {
		prefix = "u"
	}
	return prefix + strconv.Itoa(t.bits())
}

func primitiveInteger(name string) (valType, bool) {
	if len(name) < 2 || (name[0] != 'i' && name[0] != 'u') {
		return valType{}, false
	}
	bits, err := strconv.Atoi(name[1:])
	if err != nil || (bits != 8 && bits != 16 && bits != 32 && bits != 64 && bits != 128) {
		return valType{}, false
	}
	return integerType(bits, name[0] == 'u'), true
}

func integerFits(value *big.Int, typ valType) bool {
	if typ.unsigned {
		return value.Sign() >= 0 && value.BitLen() <= typ.bits()
	}
	min := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), uint(typ.bits()-1)))
	max := new(big.Int).Sub(new(big.Int).Neg(min), big.NewInt(1))
	return value.Cmp(min) >= 0 && value.Cmp(max) <= 0
}

func primitiveWidening(got, want valType) bool {
	return integerWidening(got, want) || got.kind == kindFloat && want.kind == kindDouble
}

func integerWidening(got, want valType) bool {
	return got.integer() && want.integer() &&
		((got.unsigned == want.unsigned && got.bits() <= want.bits()) ||
			(got.unsigned && !want.unsigned && got.bits() < want.bits()))
}

func (g *gen) integerLiteralType(lit *ast.IntegerLiteral) (valType, error) {
	if lit.IntegerType != nil {
		if typ, ok := primitiveInteger(string(*lit.IntegerType)); ok {
			return typ, nil
		}
		return valType{}, g.fail(lit, "integer type %s is not lowered yet", *lit.IntegerType)
	}
	if g.hinted {
		if typ, ok := contextualNumericLiteralType(g.hint); ok {
			return typ, nil
		}
	}
	if typ, ok := g.adoptedLiterals[lit]; ok {
		return typ, nil
	}
	return integerType(32, false), nil
}

func (g *gen) emitIntegerLiteral(lit *ast.IntegerLiteral, negative bool) (valType, error) {
	typ, err := g.integerLiteralType(lit)
	if err != nil {
		return valType{}, err
	}
	if lit.Value == nil {
		return valType{}, g.fail(lit, "integer literal is missing its value")
	}
	value := new(big.Int).Set(lit.Value)
	if typ.floating() {
		precise := new(big.Float).SetInt(value)
		var rounded float64
		if typ.kind == kindFloat {
			single, _ := precise.Float32()
			rounded = float64(single)
		} else {
			rounded, _ = precise.Float64()
		}
		if negative {
			rounded = -rounded
		}
		g.a.floatConst(rounded, typ.vinfo())
		return typ, nil
	}
	if negative {
		value.Neg(value)
	}
	if !integerFits(value, typ) {
		return valType{}, g.fail(lit, "literal %s does not fit in %s", value, typ.integerName())
	}
	if typ.kind == kindWide {
		g.a.lconst(new(big.Int).Rsh(new(big.Int).Set(value), 64).Int64())
		g.a.lconst(value.Int64())
		g.a.invoke(0xb8, wideClass, "of", "(JJ)"+typ.descriptor(), false)
	} else {
		g.a.lconst(value.Int64()) // unsigned 64-bit values retain their low 64 bits.
	}
	return typ, nil
}

func (g *gen) inferNumericOperands(expr *ast.BinaryExpression) (valType, valType, error) {
	left, err := g.inferType(expr.Left)
	if err != nil {
		return valType{}, valType{}, err
	}
	count := countOperator(expr.Operator)
	previous, hinted := g.hint, g.hinted
	if count {
		// A count takes its type from its own context (spec §6.1.1).
		g.hinted = false
	}
	right, err := g.inferComparedOperand(expr, left)
	g.hint, g.hinted = previous, hinted
	if err != nil {
		return valType{}, valType{}, err
	}
	left, right = g.dynamicOperatorType(left), g.dynamicOperatorType(right)
	if count {
		return left, right, nil
	}
	if left.integer() && right.integer() {
		if untypedInteger(expr.Left) {
			left = right
		}
		if untypedInteger(expr.Right) {
			right = left
		}
	}
	left, right = adoptLiteralOperands(expr, left, right)
	if left.numeric() && right.numeric() && !left.same(right) {
		right = g.openOperandType(expr.Right, right, left)
		left = g.openOperandType(expr.Left, left, right)
	}
	return left, right, nil
}

// Spec 6.1.1: a literal-only operand adopts the other operand's primitive
// number type; a float literal adopts only float types.
func adoptLiteralOperands(expr *ast.BinaryExpression, left, right valType) (valType, valType) {
	leftUntyped := typechecker.UntypedNumericExpression(expr.Left)
	rightUntyped := typechecker.UntypedNumericExpression(expr.Right)
	if left.numeric() && right.numeric() && leftUntyped != rightUntyped {
		if leftUntyped && literalAdopts(right, expr.Left) {
			left = right
		}
		if rightUntyped && literalAdopts(left, expr.Right) {
			right = left
		}
	}
	return left, right
}

func literalAdopts(target valType, literal ast.Expression) bool {
	if target.floating() {
		return true
	}
	return target.integer() && !typechecker.UntypedFloatExpression(literal)
}

func untypedInteger(expr ast.Expression) bool {
	if unary, ok := expr.(*ast.UnaryExpression); ok && unary.Operator == ast.UnaryOperatorNegate {
		expr = unary.Operand
	}
	lit, ok := expr.(*ast.IntegerLiteral)
	return ok && lit.IntegerType == nil
}

func untypedNumber(expr ast.Expression) bool { return untypedInteger(expr) || untypedFloat(expr) }

func untypedFloat(expr ast.Expression) bool {
	if unary, ok := expr.(*ast.UnaryExpression); ok && unary.Operator == ast.UnaryOperatorNegate {
		expr = unary.Operand
	}
	lit, ok := expr.(*ast.FloatLiteral)
	return ok && lit.FloatType == nil
}

func integerLiteralValue(expr ast.Expression) *big.Int {
	negative := false
	if unary, ok := expr.(*ast.UnaryExpression); ok && unary.Operator == ast.UnaryOperatorNegate {
		expr, negative = unary.Operand, true
	}
	lit, ok := expr.(*ast.IntegerLiteral)
	if !ok || lit.Value == nil {
		return nil
	}
	value := new(big.Int).Set(lit.Value)
	if negative {
		value.Neg(value)
	}
	return value
}

func allIntegers(types []valType) bool {
	for _, typ := range types {
		if !typ.integer() {
			return false
		}
	}
	return len(types) > 0
}

func (g *gen) emitExpected(expr ast.Expression, want valType) (valType, error) {
	got, err := g.emitExpectedRaw(expr, want)
	if err == nil && (got.kind == kindResult || got.kind == kindOption) && g.inDynamicRealm() && want.kind != kindResult && want.kind != kindOption && want.kind != kindFieldValue {
		if assignableType(g.dynamicOperatorType(got), want, g.structs) {
			err = g.coerce(got, want, expr)
			got = want
		}
	}
	return got, err
}

func (g *gen) emitExpectedRaw(expr ast.Expression, want valType) (valType, error) {
	defer g.expectFutureValue(want)()
	g.noteExpectedChannel(expr, want)
	raw := g.rawFuture
	g.rawFuture = keepsFutureHandle(want) || want.kind == kindFieldValue
	defer func() { g.rawFuture = raw }()
	previous, hinted := g.hint, g.hinted
	switch expr.(type) {
	case *ast.MapLiteral, *ast.RangeExpression:
		g.hint, g.hinted = want, true
	case *ast.FunctionCall, *ast.IfExpression, *ast.BlockExpression, *ast.MatchExpression,
		*ast.RescueExpression, *ast.EnsureExpression, *ast.OrElseExpression,
		*ast.BinaryExpression, *ast.UnaryExpression, *ast.SpawnExpression:
		g.hint, g.hinted = want, true
	case *ast.PropagationExpression, *ast.UnwrapExpression:
		// A success value is never itself an outcome.
		if success, err := g.outcomeSuccessType(want); err == nil && success.kind != kindNever {
			g.hint, g.hinted = success, true
		}
	case *ast.Identifier, *ast.MemberAccessExpression:
		if callable, ok := g.callableContext(want); ok {
			g.hint, g.hinted = callable, true
		}
	}
	_, iterator := iteratorElement(want)
	if _, callable := g.applyContext(want); want.kind == kindFunc || iterator || callable && containsPlaceholder(expr) {
		g.hint, g.hinted = want, true
	}
	if untypedInteger(expr) {
		// A parameter of an interface type says nothing about the width, and
		// neither does what an enclosing call is expected to give.
		_, numericContext := contextualNumericLiteralType(want)
		g.hint, g.hinted = want, numericContext
	}
	if untypedFloat(expr) {
		// The expected type alone decides the literal's width (spec 6.1.2).
		g.hint, g.hinted = want, true
	}
	if _, literal := expr.(*ast.ArrayLiteral); literal {
		// `xs.zip(["a"])` given `Iterable B`: the literal's elements take the
		// iterable's element type. What an enclosing call or array is expected
		// to give does not apply: an array that may be of several types is
		// typed by its elements.
		g.hinted = false
		if array, found := arrayLiteralContext(want); found {
			g.hint, g.hinted = array, true
		} else if want.kind == kindInterface {
			if elem, found := iterableElementContext(want); found {
				g.hint, g.hinted = arrayType(elem), true
			}
		}
	}
	if literal, ok := expr.(*ast.StructLiteral); ok {
		if want.kind == kindStruct {
			g.hint, g.hinted = want, true
		} else if _, member := g.returnedStructContext(literal, want); member.kind == kindStruct {
			// `?Box i64`, `!Box i64` or a union with one Box.
			g.hint, g.hinted = member, true
		}
	}
	got, err := g.emitExpr(expr)
	g.hint, g.hinted = previous, hinted
	return got, err
}

func (g *gen) emitIntegerBinary(expr *ast.BinaryExpression, left, right valType) (valType, error) {
	if (left.character || right.character) && (!left.same(right) || !isComparison(expr.Operator)) {
		return valType{}, g.fail(expr, "char values support comparison, not integer arithmetic")
	}
	if expr.Operator == "^" {
		return g.emitIntegerPower(expr, left, right)
	}
	typ := numericPromotion(left, right, expr.Operator)
	if result, handled, err := g.emitLoopRemainder(expr, left, right, typ); handled || err != nil {
		return result, err
	}
	if result, handled, err := g.emitPowerOfTwoRemainder(expr, left, right, typ); handled || err != nil {
		return result, err
	}
	if typ.kind == kindWide || left.kind == kindWide || right.kind == kindWide ||
		(expr.Operator == "/%" && !typ.same(longType())) {
		return g.emitWideBinary(expr, left, right, typ)
	}
	if typ.bits() > 64 {
		return valType{}, g.fail(expr, "integer promotion requires %s, which is not lowered yet", typ.integerName())
	}
	// Checked doubling has the same width and overflow semantics as x*2, but
	// exposes an exact addition to the JIT. The nonconstant operand runs once.
	if expr.Operator == "*" {
		var operand ast.Expression
		want := left
		isTwo := func(value ast.Expression) bool {
			literal, ok := value.(*ast.IntegerLiteral)
			return ok && literal.Value != nil && literal.Value.IsInt64() && literal.Value.Int64() == 2
		}
		if isTwo(expr.Right) {
			operand = expr.Left
		} else if isTwo(expr.Left) {
			operand, want = expr.Right, right
		}
		if operand != nil {
			if _, err := g.emitExpected(operand, want); err != nil {
				return valType{}, err
			}
			g.a.dup2()
			return g.emitLoadedInteger("+", typ, expr)
		}
	}
	for i, operand := range []ast.Expression{expr.Left, expr.Right} {
		want := left
		if i == 1 {
			want = right
		}
		if _, err := g.emitExpected(operand, want); err != nil {
			return valType{}, err
		}
	}
	return g.emitLoadedInteger(expr.Operator, typ, expr)
}

func (g *gen) emitLoadedInteger(op string, typ valType, at ast.Node) (valType, error) {
	switch op {
	case "+", "-", "*":
		if typ.bits() < 64 && g.provenIntegerSteps[at] == provenNarrow+op {
			if op == "+" {
				g.a.ladd()
			} else {
				g.a.lsub()
			}
		} else if typ.same(longType()) {
			if plan, ok := g.boundedAdditions[at]; op == "+" && ok {
				g.emitBoundedAddition(plan)
				return typ, nil
			}
			if op == g.provenIntegerSteps[at] {
				if op == "+" {
					g.a.ladd()
				} else {
					g.a.lsub()
				}
				return typ, nil
			}
			if g.emitSmallSum(op, at) {
				return typ, nil
			}
			name := map[string]string{"+": "addExact", "-": "subtractExact", "*": "multiplyExact"}[op]
			g.a.invoke(0xb8, "java/lang/Math", name, "(JJ)J", false)
		} else {
			g.checkedArithmetic(map[string]string{"+": "add", "-": "subtract", "*": "multiply"}[op], typ)
		}
	case "//", "%", "/%":
		if op == "/%" && !typ.same(longType()) {
			return valType{}, g.fail(at, "typed DivMod<%s> is not lowered yet", typ.integerName())
		}
		if typ.unsigned && typ.bits() == 64 {
			if op == "/%" {
				return valType{}, g.fail(at, "unsigned 64-bit Euclidean division is not lowered yet")
			}
			g.emitUnsignedLongDivision(op)
			return typ, nil
		}
		mode := map[string]int{"//": euclidQuot, "%": euclidRem, "/%": euclidPair}[op]
		g.emitEuclid(mode, typ)
		if mode == euclidPair {
			return divModType(), nil
		}
		if mode == euclidQuot {
			g.checkIntegerRange(typ)
		}
	case ".&", ".|", ".^":
		if err := g.emitBitwise(op); err != nil {
			return valType{}, err
		}
	case ".<<", ".>>":
		g.emitWidthShift(op, typ)
	default:
		return valType{}, g.fail(at, "operator %s is not lowered for integers", op)
	}
	return typ, nil
}

func (g *gen) integerShape(typ valType) {
	g.a.iconst(typ.bits())
	if typ.unsigned {
		g.a.iconst(1)
	} else {
		g.a.iconst(0)
	}
}

func (g *gen) emitIntegerComparison(expr *ast.BinaryExpression) error {
	left, right, err := g.inferNumericOperands(expr)
	if err != nil {
		return err
	}
	typ := integerPromotion(left, right)
	if typ.kind == kindWide {
		return g.emitWideComparison(expr, left, right, typ)
	}
	if typ.bits() > 64 {
		return g.fail(expr, "comparison requires %s, which is not lowered yet", typ.integerName())
	}
	if handled, err := g.emitConstantDivisibility(expr, left, right); handled || err != nil {
		return err
	}
	if _, err := g.emitExpected(expr.Left, left); err != nil {
		return err
	}
	if _, err := g.emitExpected(expr.Right, right); err != nil {
		return err
	}
	if typ.unsigned {
		g.a.invoke(0xb8, "java/lang/Long", "compareUnsigned", "(JJ)I", false)
	} else {
		g.a.lcmp()
	}
	return g.emitBoolFromBranch(longTrueBranch[expr.Operator])
}

func (g *gen) checkIntegerRange(typ valType) {
	if typ.same(longType()) {
		return
	}
	if nativeImage && typ.bits() < 64 {
		g.checkNativeInteger(typ)
		return
	}
	g.integerShape(typ)
	g.a.invoke(0xb8, "able/prog/Numerics", "check", "(JIZ)J", false)
}

// integerPromotion has more than 128 bits when no integer type holds both.
func integerPromotion(left, right valType) valType {
	bits, signed := typechecker.PromotedInteger(left.bits(), !left.unsigned, right.bits(), !right.unsigned)
	return integerType(bits, !signed)
}

func integerLiteralExpected(got, want valType, at ast.Node) bool {
	expr, ok := at.(ast.Expression)
	if !ok {
		if ret, yes := at.(*ast.ReturnStatement); yes {
			expr, ok = ret.Argument, true
		}
	}
	return ok && want.integer() && got.integer() && untypedInteger(expr)
}

// String names the type as Able source does, for messages.
func (t valType) String() string { return patternTypeLabel(t) }

// carrierKey identifies the type's JVM carrier in generated names and metadata.
func (t valType) carrierKey() string {
	if t.kind == kindLong || t.kind == kindWide {
		return t.integerName()
	}
	if t.floating() {
		return strings.ToLower(variantKey(t))
	}
	return fmt.Sprint(t.descriptor())
}
