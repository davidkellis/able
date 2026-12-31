package typechecker

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// FloatLiteralSiblings applies the rule of spec 6.1.1 for unsuffixed literals
// and literal-only expressions among siblings: beside one that is a float, the
// whole numbers are floats too. The siblings may also be array literals of such
// values (`[[1.5], [2]]`). It returns the numeric expressions, which all have
// type f64, and how many array literals deep they lie. A sibling that is neither
// hinders the rule unless aside says that its value is no number and no array.
// Compilers apply the rule themselves.
func FloatLiteralSiblings(siblings []ast.Expression, aside func(int) bool) (numbers []ast.Expression, depth int, ok bool) {
	for ; ; depth++ {
		var elements []ast.Expression
		arrays, floats := 0, false
		numbers = nil
		for i, expr := range siblings {
			if array, isArray := expr.(*ast.ArrayLiteral); isArray {
				arrays++
				elements = append(elements, array.Elements...)
			} else if untypedNumericExpression(expr) {
				numbers = append(numbers, expr)
				floats = floats || untypedFloatExpression(expr)
			} else if depth != 0 || !aside(i) {
				return nil, 0, false
			}
		}
		if arrays == 0 {
			return numbers, depth, floats
		}
		if len(numbers) != 0 {
			return nil, 0, false
		}
		siblings = elements
	}
}

// FloatLiteralSibling reports an expression that FloatLiteralSiblings types.
func FloatLiteralSibling(expr ast.Expression) bool {
	_, array := expr.(*ast.ArrayLiteral)
	return array || untypedNumericExpression(expr)
}

// UntypedNumericLiterals reports a literal-only numeric expression, or an array
// literal of nothing else.
func UntypedNumericLiterals(expr ast.Expression) bool {
	numbers, _, _ := FloatLiteralSiblings([]ast.Expression{expr}, func(int) bool { return false })
	return len(numbers) != 0
}

// untypedFloatExpression reports a literal-only expression that has a float
// type by itself.
func untypedFloatExpression(expr ast.Expression) bool {
	switch e := expr.(type) {
	case *ast.FloatLiteral:
		return true
	case *ast.UnaryExpression:
		return untypedFloatExpression(e.Operand)
	case *ast.BinaryExpression:
		return e.Operator == "/" || untypedFloatExpression(e.Left) || !untypedCountOperator(e.Operator) && untypedFloatExpression(e.Right)
	}
	return false
}

// adoptFloatLiteralSiblings gives siblings the type f64 by that rule. types are
// their types so far; it returns the new ones.
func (c *Checker) adoptFloatLiteralSiblings(siblings []ast.Expression, types []Type) ([]Type, bool) {
	if len(siblings) > len(types) {
		return types, false
	}
	numbers, depth, ok := FloatLiteralSiblings(siblings, func(i int) bool {
		if siblings[i] == nil && (types[i] == nil || isUnknownType(types[i])) {
			return true // a branch that ends otherwise
		}
		return !slices.ContainsFunc(c.valueAlternatives(types[i], nil, 0), func(typ Type) bool {
			_, number := primitiveNumericTarget(typ)
			_, array := arrayElementType(typ)
			return number || array || typ == nil || isUnknownType(typ) || isTypeParameter(typ)
		})
	})
	if !ok {
		return types, false
	}
	for _, number := range numbers {
		c.adoptUntypedNumeric(number, FloatType{Suffix: "f64"})
	}
	adopted := slices.Clone(types)
	for i, expr := range siblings {
		if FloatLiteralSibling(expr) {
			adopted[i] = c.floatLiteralType(expr, depth)
		}
	}
	return adopted, true
}

// floatLiteralType is the type of an adopted sibling with depth array levels.
func (c *Checker) floatLiteralType(expr ast.Expression, depth int) Type {
	array, ok := expr.(*ast.ArrayLiteral)
	if !ok {
		typ, _ := c.infer.get(expr)
		return typ
	}
	var typ Type = FloatType{Suffix: "f64"}
	for range depth {
		typ = ArrayType{Element: typ}
	}
	for _, element := range array.Elements {
		c.floatLiteralType(element, depth-1)
	}
	c.infer.set(expr, typ)
	return typ
}
