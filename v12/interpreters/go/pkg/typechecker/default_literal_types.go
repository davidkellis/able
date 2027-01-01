package typechecker

import (
	"math/big"

	"able/interpreter-go/pkg/ast"
)

// defaultLiteralMisfits reports the unsuffixed whole numbers that no context
// gave a type and that do not fit the default i32 (spec 6.1.1). Literals that
// a diagnostic in earlier names are reported already.
func (c *Checker) defaultLiteralMisfits(module *ast.Module, earlier []Diagnostic) []Diagnostic {
	if !c.wideLiterals {
		return nil
	}
	reported := map[ast.Node]bool{}
	for _, diag := range earlier {
		reported[diag.Node] = true
	}
	var diags []Diagnostic
	check := func(node ast.Node, literal *ast.IntegerLiteral, value *big.Int) {
		typ, known := c.infer.get(literal)
		if integer, ok := typ.(IntegerType); !known || !ok || integer.Explicit || reported[literal] {
			return
		}
		if at, text := integerLiteralFit(node, value, typ); at != nil {
			diags = append(diags, Diagnostic{Message: "typechecker: " + text, Node: at})
		}
	}
	var visit func(ast.Node) bool
	visit = func(node ast.Node) bool {
		if reported[node] {
			return false
		}
		switch n := node.(type) {
		case *ast.AssignmentExpression:
			if name, ok := n.Left.(*ast.Identifier); ok && c.numbersDecidedLater(name) {
				return false // checked with that type
			}
		case *ast.FunctionCall:
			// The call checked these arguments against its parameters.
			ast.Walk(n.Callee, visit)
			anyValue := (openValueFlow{c: c}).builtin(n.Callee) // print has no parameter type
			for _, argument := range n.Arguments {
				if anyValue {
					ast.Walk(argument, visit)
					continue
				}
				switch argument.(type) {
				case *ast.BlockExpression, *ast.IfExpression, *ast.MatchExpression:
					continue // their last expressions are the argument
				}
				if !untypedNumericExpression(argument) {
					ast.Walk(argument, visit)
				}
			}
			return false
		case *ast.BinaryExpression:
			typ, _ := c.infer.get(n)
			if _, float := typ.(FloatType); float && untypedNumericExpression(n) {
				return false // `3000000000 * 1.5`
			}
		case *ast.RangeExpression:
			return false // one bound takes the type of the other (spec 8.2.5)
		case *ast.IndexExpression:
			if untypedNumericExpression(n.Index) { // an index is an i64
				ast.Walk(n.Object, visit)
				return false
			}
		case *ast.UnaryExpression:
			if literal, ok := n.Operand.(*ast.IntegerLiteral); ok && n.Operator == ast.UnaryOperatorNegate && literal.IntegerType == nil && literal.Value != nil {
				check(n, literal, new(big.Int).Neg(literal.Value))
				return false
			}
		case *ast.IntegerLiteral:
			if n.IntegerType == nil && n.Value != nil {
				check(n, n, n.Value)
			}
		}
		return true
	}
	ast.Walk(module, visit)
	return diags
}

// numbersDecidedLater reports a variable whose literal value took its type
// from a later use.
func (c *Checker) numbersDecidedLater(name *ast.Identifier) bool {
	_, adopted := c.literalTypes[name]
	_, later := c.laterUseTypes[name]
	return adopted || later
}
