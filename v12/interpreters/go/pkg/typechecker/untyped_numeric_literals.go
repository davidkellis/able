package typechecker

import (
	"fmt"
	"math"
	"math/big"
	"strconv"

	"able/interpreter-go/pkg/ast"
)

// Spec 6.1.1 rule 3: an unsuffixed literal, or an expression built only from
// unsuffixed literals, unary minus and arithmetic/bitwise operators, takes the
// type of the operand next to it, of an expected numeric type, or of its typed
// if/match/array/map siblings. Each literal inside adopts the type as an
// operand would; arithmetic on the adopted literals is ordinary typed
// arithmetic of that type.

// untypedValueOperators are the operators whose operands are values of one
// type. Shift and power operators carry a count on the right (see
// untypedCountOperator).
var untypedValueOperators = map[string]bool{
	"+": true, "-": true, "*": true, "/": true, "//": true, "%": true,
	".&": true, ".|": true, ".^": true, "&": true, "|": true,
}

// adoptingComparisonOperators also let a literal operand adopt the other
// operand's type, but their result is not numeric.
var adoptingOperandOperators = map[string]bool{
	"+": true, "-": true, "*": true, "/": true, "//": true, "%": true, "/%": true,
	".&": true, ".|": true, ".^": true, "&": true, "|": true,
	"==": true, "!=": true, "<": true, "<=": true, ">": true, ">=": true,
	"..": true, "...": true,
}

func untypedCountOperator(op string) bool {
	switch op {
	case ".<<", ".>>", "<<", ">>", "^":
		return true
	}
	return false
}

// untypedNumericExpression reports whether expr is a literal-only numeric
// expression (spec 6.1.1).
func untypedNumericExpression(expr ast.Expression) bool {
	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		return e != nil && e.IntegerType == nil
	case *ast.FloatLiteral:
		return e != nil && e.FloatType == nil
	case *ast.UnaryExpression:
		return e != nil && e.Operator == ast.UnaryOperatorNegate && untypedNumericExpression(e.Operand)
	case *ast.BinaryExpression:
		if e == nil {
			return false
		}
		if untypedValueOperators[e.Operator] {
			return untypedNumericExpression(e.Left) && untypedNumericExpression(e.Right)
		}
		if untypedCountOperator(e.Operator) {
			return untypedNumericExpression(e.Left)
		}
	}
	return false
}

// primitiveNumericTarget returns the primitive numeric type a literal can
// adopt from t, without any literal provenance.
func primitiveNumericTarget(t Type) (Type, bool) {
	switch v := normalizeSpecialType(t).(type) {
	case IntegerType:
		if _, ok := integerBounds[v.Suffix]; ok {
			return IntegerType{Suffix: v.Suffix}, true
		}
	case FloatType:
		if v.Suffix == "f32" || v.Suffix == "f64" {
			return FloatType{Suffix: v.Suffix}, true
		}
	}
	return nil, false
}

func floatLiteralFitDiagnostics(literal *ast.FloatLiteral, target Type) []Diagnostic {
	if f, ok := target.(FloatType); ok && f.Suffix == "f32" && !floatLiteralFitsF32(literal.Value) {
		return []Diagnostic{{Message: fmt.Sprintf("typechecker: literal %s does not fit in f32", strconv.FormatFloat(literal.Value, 'g', -1, 64)), Node: literal}}
	}
	return nil
}

// untypedLiteralFit reports the first literal in expr that cannot take target,
// as a diagnostic message. Float literals never take an integer type; they
// keep f64 and are not a misfit.
func untypedLiteralFit(expr ast.Expression, target Type) (ast.Node, string) {
	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		return integerLiteralFit(e, e.Value, target)
	case *ast.FloatLiteral:
		if f, ok := target.(FloatType); ok && f.Suffix == "f32" && !floatLiteralFitsF32(e.Value) {
			return e, fmt.Sprintf("literal %s does not fit in f32", strconv.FormatFloat(e.Value, 'g', -1, 64))
		}
		return nil, ""
	case *ast.UnaryExpression:
		if literal, ok := e.Operand.(*ast.IntegerLiteral); ok && literal != nil && literal.Value != nil {
			return integerLiteralFit(e, new(big.Int).Neg(literal.Value), target)
		}
		if integer, ok := target.(IntegerType); ok && !isSignedInteger(integer.Suffix) {
			return e, fmt.Sprintf("unary '-' is not defined for unsigned %s", integer.Suffix)
		}
		return untypedLiteralFit(e.Operand, target)
	case *ast.BinaryExpression:
		if node, msg := untypedLiteralFit(e.Left, target); msg != "" {
			return node, msg
		}
		if untypedValueOperators[e.Operator] {
			return untypedLiteralFit(e.Right, target)
		}
	}
	return nil, ""
}

// LiteralFitsInteger reports whether the whole numbers in a literal-only
// expression fit the integer type of that name.
func LiteralFitsInteger(expr ast.Expression, name string) bool {
	_, misfit := untypedLiteralFit(expr, IntegerType{Suffix: name})
	return misfit == ""
}

func integerLiteralFit(node ast.Node, value *big.Int, target Type) (ast.Node, string) {
	integer, ok := target.(IntegerType)
	if !ok || value == nil {
		return nil, ""
	}
	bounds, known := integerBounds[integer.Suffix]
	if !known || (value.Cmp(bounds.min) >= 0 && value.Cmp(bounds.max) <= 0) {
		return nil, ""
	}
	return node, fmt.Sprintf("literal %s does not fit in %s", value.String(), integer.Suffix)
}

func floatLiteralFitsF32(value float64) bool {
	if math.IsInf(value, 0) || math.IsNaN(value) {
		return true
	}
	return !math.IsInf(float64(float32(value)), 0)
}

// adoptUntypedNumeric records target as the type of every literal in the
// literal-only expression expr and recomputes the types of the expressions
// built from them. Callers check untypedLiteralFit first. It returns the
// expression's new type.
func (c *Checker) adoptUntypedNumeric(expr ast.Expression, target Type) Type {
	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		var adopted Type = target
		if integer, ok := target.(IntegerType); ok {
			literal := new(big.Int)
			if e.Value != nil {
				literal.Set(e.Value)
			}
			adopted = IntegerType{Suffix: integer.Suffix, Literal: literal}
		}
		c.infer.set(e, adopted)
		return adopted
	case *ast.FloatLiteral:
		if _, ok := target.(FloatType); !ok {
			current, _ := c.infer.get(e)
			if current == nil {
				current = FloatType{Suffix: "f64"}
			}
			return current
		}
		c.infer.set(e, target)
		return target
	case *ast.UnaryExpression:
		if literal, ok := e.Operand.(*ast.IntegerLiteral); ok && literal != nil {
			if integer, isInt := target.(IntegerType); isInt {
				negated := new(big.Int)
				if literal.Value != nil {
					negated.Neg(literal.Value)
				}
				adopted := IntegerType{Suffix: integer.Suffix, Literal: negated}
				c.infer.set(literal, adopted)
				c.infer.set(e, adopted)
				return adopted
			}
		}
		inner := c.adoptUntypedNumeric(e.Operand, target)
		c.infer.set(e, inner)
		return inner
	case *ast.BinaryExpression:
		left := c.adoptUntypedNumeric(e.Left, target)
		if untypedCountOperator(e.Operator) {
			c.infer.set(e, left)
			return left
		}
		right := c.adoptUntypedNumeric(e.Right, target)
		result := untypedBinaryResult(e.Operator, left, right)
		c.infer.set(e, result)
		return result
	}
	current, _ := c.infer.get(expr)
	return current
}

func untypedBinaryResult(op string, left, right Type) Type {
	var result Type
	var err string
	switch op {
	case "/":
		result, err = resolveDivisionBinaryType(left, right)
	case "//", "%", ".&", ".|", ".^", "&", "|":
		result, err = resolveIntegerBinaryType(left, right)
	default:
		result, err = resolveNumericBinaryType(left, right)
	}
	if err != "" || result == nil {
		return UnknownType{}
	}
	return result
}

// adoptUntypedOperand lets a literal-only operand take the primitive numeric
// type of the other operand. It reports a diagnostic when a literal does not
// fit, and returns the operand's (possibly new) type.
func (c *Checker) adoptUntypedOperand(operand ast.Expression, operandType Type, other ast.Expression, otherType Type) (Type, []Diagnostic) {
	if _, call := operand.(*ast.FunctionCall); call && untypedLiteralResult(operandType) {
		if target, ok := primitiveNumericTarget(otherType); ok {
			return target, nil // a recursive result still being inferred
		}
	}
	if !untypedNumericExpression(operand) || untypedNumericExpression(other) {
		return operandType, nil
	}
	if param, generic := c.numericTypeParameter(otherType); generic {
		return c.adoptGenericLiteral(operand, param), nil
	}
	target, ok := primitiveNumericTarget(otherType)
	if !ok {
		return operandType, nil
	}
	if node, msg := untypedLiteralFit(operand, target); msg != "" {
		return operandType, []Diagnostic{{Message: "typechecker: " + msg, Node: node}}
	}
	return c.adoptUntypedNumeric(operand, target), nil
}

// adoptBinaryOperands applies the operand rule of spec 6.1.1 to a binary
// expression whose operands have been checked.
func (c *Checker) adoptBinaryOperands(expr *ast.BinaryExpression, leftType, rightType Type) (Type, Type, []Diagnostic) {
	if expr == nil || !adoptingOperandOperators[expr.Operator] {
		return leftType, rightType, nil
	}
	var diags []Diagnostic
	var more []Diagnostic
	leftType, more = c.adoptUntypedOperand(expr.Left, leftType, expr.Right, rightType)
	diags = append(diags, more...)
	rightType, more = c.adoptUntypedOperand(expr.Right, rightType, expr.Left, leftType)
	diags = append(diags, more...)
	return leftType, rightType, diags
}

// adoptUntypedExpected lets a literal-only expression take an expected
// primitive numeric type. It reports whether the expression adopted it; a
// literal that does not fit leaves the expression unchanged so ordinary
// assignability reports the mismatch.
func (c *Checker) adoptUntypedExpected(expr ast.Expression, expected Type) (Type, bool) {
	if !untypedNumericExpression(expr) {
		return nil, false
	}
	if param, generic := c.numericTypeParameter(expected); generic {
		return c.adoptGenericLiteral(expr, param), true
	}
	switch expr.(type) {
	case *ast.IntegerLiteral:
		return nil, false // single literals keep their established path
	}
	target, ok := primitiveNumericTarget(c.numericLiteralContext(expected))
	if !ok {
		return nil, false
	}
	if _, msg := untypedLiteralFit(expr, target); msg != "" {
		return nil, false
	}
	return c.adoptUntypedNumeric(expr, target), true
}

// adoptUntypedSiblings applies the sibling rule of spec 6.1.1 to array and map
// elements: adoptTypedSiblings, or when no sibling has a number type of its
// own, adoptFloatLiteralSiblings.
func (c *Checker) adoptUntypedSiblings(exprs []ast.Expression, types []Type) ([]Type, []Diagnostic) {
	types = c.adoptOpenCallSiblings(exprs, types)
	types, diags := c.adoptCollectionSiblings(exprs, types)
	if adopted, ok := c.adoptFloatLiteralSiblings(exprs, types); ok {
		return adopted, diags
	}
	types, more := c.adoptTypedSiblings(exprs, types)
	return types, append(diags, more...)
}

// adoptTypedSiblings is the rule for literals beside typed values: when every typed sibling has the same
// primitive numeric type, the literal-only siblings adopt it. It returns the
// sibling types after adoption.
func (c *Checker) adoptTypedSiblings(exprs []ast.Expression, types []Type) ([]Type, []Diagnostic) {
	var target Type
	untyped := 0
	for idx, expr := range exprs {
		if expr == nil || idx >= len(types) {
			continue
		}
		if untypedNumericExpression(expr) {
			untyped++
			continue
		}
		if types[idx] == nil || isUnknownType(types[idx]) {
			continue
		}
		candidate, ok := primitiveNumericTarget(types[idx])
		if !ok {
			return types, nil
		}
		if target != nil && !sameType(target, candidate) {
			return types, nil
		}
		target = candidate
	}
	if target == nil || untyped == 0 {
		return types, nil
	}
	if isFloatType(target) && HindersFloatSiblings(exprs) {
		return types, nil
	}
	result := append([]Type(nil), types...)
	var diags []Diagnostic
	for idx, expr := range exprs {
		if expr == nil || idx >= len(result) || !untypedNumericExpression(expr) {
			continue
		}
		if node, msg := untypedLiteralFit(expr, target); msg != "" {
			diags = append(diags, Diagnostic{Message: "typechecker: " + msg, Node: node})
			continue
		}
		result[idx] = c.adoptUntypedNumeric(expr, target)
	}
	return result, diags
}

// branchResult returns the expression that produces a branch's value: the
// branch itself, or the final expression of a block (nested blocks included),
// together with the blocks whose type is that expression's type.
func branchResult(expr ast.Expression) (ast.Expression, []*ast.BlockExpression) {
	var blocks []*ast.BlockExpression
	for {
		block, ok := expr.(*ast.BlockExpression)
		if !ok || block == nil {
			return expr, blocks
		}
		if len(block.Body) == 0 {
			return nil, nil
		}
		last, ok := block.Body[len(block.Body)-1].(ast.Expression)
		if !ok {
			return nil, nil
		}
		blocks = append(blocks, block)
		expr = last
	}
}

// adoptBranchSiblings applies the sibling rule to if/match branches with the
// expected type, if any.
func (c *Checker) adoptBranchSiblings(branches []ast.Expression, types []Type, expected Type) ([]Type, []Diagnostic) {
	results := make([]ast.Expression, len(branches))
	enclosing := make([][]*ast.BlockExpression, len(branches))
	for idx, branch := range branches {
		if branch == nil {
			continue
		}
		results[idx], enclosing[idx] = branchResult(branch)
	}
	adopt := c.adoptUntypedSiblings
	if expected != nil && !isUnknownType(expected) {
		adopt = c.adoptTypedSiblings // each literal has its context
	}
	adopted, diags := adopt(results, types)
	adopted = c.adoptEmptyLiteralSiblings(results, adopted)
	for idx := range adopted {
		if idx >= len(types) || adopted[idx] == nil || sameType(adopted[idx], types[idx]) {
			continue
		}
		for _, block := range enclosing[idx] {
			c.infer.set(block, adopted[idx])
		}
	}
	return adopted, diags
}

// adoptEmptyLiteralSiblings gives the empty array and map literals among branch
// results the type that the other branches agree on.
func (c *Checker) adoptEmptyLiteralSiblings(results []ast.Expression, types []Type) []Type {
	adopted := types
	for idx, result := range results {
		if idx >= len(types) || !emptyLiteral(result) || !containsUnknownType(types[idx]) {
			continue
		}
		target := siblingLiteralTarget(result, results, types)
		if target == nil {
			continue
		}
		if &adopted[0] == &types[0] {
			adopted = append([]Type(nil), types...)
		}
		adopted[idx] = target
		c.infer.set(result, target)
	}
	return adopted
}

func emptyLiteral(expr ast.Expression) bool {
	switch literal := expr.(type) {
	case *ast.ArrayLiteral:
		return len(literal.Elements) == 0
	case *ast.MapLiteral:
		return len(literal.Elements) == 0 && len(literal.TypeArguments) == 0
	}
	return false
}

// siblingLiteralTarget is the one type of literal's kind among the results that
// have a type of their own, or nil.
func siblingLiteralTarget(literal ast.Expression, results []ast.Expression, types []Type) Type {
	_, array := literal.(*ast.ArrayLiteral)
	var target Type
	for idx, result := range results {
		if result == nil || emptyLiteral(result) || idx >= len(types) {
			continue
		}
		var candidate Type
		if array {
			if element, ok := literalElementContext(normalizeSpecialType(types[idx])); ok {
				candidate = ArrayType{Element: element}
			}
		} else if key, value, ok := mapLiteralArguments(types[idx]); ok {
			candidate = StructInstanceType{StructName: "HashMap", TypeArgs: []Type{key, value}}
		}
		if candidate == nil {
			continue
		}
		if containsUnknownType(candidate) || target != nil && !sameType(target, candidate) {
			return nil
		}
		target = candidate
	}
	return target
}

// UntypedNumericExpression reports whether expr is an unsuffixed numeric
// literal or an expression built only from them (spec 6.1.1), for compilers
// that apply the literal-adoption rules themselves.
func UntypedNumericExpression(expr ast.Expression) bool {
	return untypedNumericExpression(expr)
}
