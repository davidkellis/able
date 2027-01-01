package typechecker

import (
	"math/big"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// A lambda in a local binding takes its parameter types from its first use
// (spec 7.2.2). The type of a number literal without a suffix is open there:
// its surroundings are the body, so `k := { s => f(s) }; k(3)` gives s the type
// that f asks for (spec 6.1.1).
//
// openNumber is the type of such a parameter while the body is looked through.
type openNumber struct{ needed Type }

// need notes that a value of type source was accepted only as a literal. The
// first such use decides.
func (n *openNumber) need(source, target Type) {
	if n == nil || n.needed != nil {
		return
	}
	switch number := source.(type) {
	case IntegerType:
		source = IntegerType{Suffix: number.Suffix}
	case FloatType:
		source = FloatType{Suffix: number.Suffix}
	}
	if !typeAssignable(source, target) {
		n.needed = target
	}
}

// openLambdaNumbers decides the types of the number literals in arguments, those
// of a call of a local lambda, and puts them into types. The first call decides
// for the later ones.
func (c *Checker) openLambdaNumbers(binding *localLambdaBinding, arguments []ast.Expression, types []Type) {
	adopt := func(i int, typ Type) bool {
		if _, number := primitiveNumericTarget(typ); !number {
			return false
		}
		if misfit, _ := untypedLiteralFit(arguments[i], typ); misfit != nil {
			return false
		}
		types[i] = typ
		c.infer.set(arguments[i], typ)
		return true
	}
	if binding.signature != nil {
		for i, argument := range arguments {
			if untypedNumericExpression(argument) {
				adopt(i, binding.signature.Params[i])
			}
		}
		return
	}
	open := map[int]*openNumber{}
	trial := slices.Clone(types)
	for i, argument := range arguments {
		param := binding.expression.Params[i]
		if param == nil || param.ParamType != nil || !untypedNumericExpression(argument) {
			continue
		}
		switch number := types[i].(type) {
		case IntegerType:
			if number.Literal == nil { // `k(1 + 2)`
				number.Literal = new(big.Int)
			}
			open[i] = &openNumber{}
			number.open = open[i]
			trial[i] = number
		case FloatType:
			open[i] = &openNumber{}
			number.open = open[i]
			trial[i] = number
		}
	}
	if len(open) == 0 {
		return
	}
	spec := c.speculativeChecker()
	saved := saveCallAnnotations(binding.expression)
	spec.checkLambdaExpressionWithExpectedType(binding.declarationEnv, binding.expression, &FunctionType{Params: trial, Return: UnknownType{}})
	saved.restore()
	for i, number := range open {
		if number.needed == nil || !adopt(i, number.needed) {
			continue
		}
		if name, ok := binding.expression.Params[i].Name.(*ast.Identifier); ok && c.literalTypes != nil {
			c.literalTypes[name] = LiteralType{File: c.nodeOrigins[name], Type: number.needed}
		}
	}
}
