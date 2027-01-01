package typechecker

import (
	"fmt"
	"math/big"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func (c *Checker) checkUnaryExpression(env *Environment, expr *ast.UnaryExpression) ([]Diagnostic, Type) {
	if expr == nil {
		return nil, UnknownType{}
	}
	c.markNegatedLiteral(expr)
	operandDiags, operandType := c.checkExpression(env, expr.Operand)
	var diags []Diagnostic
	diags = append(diags, operandDiags...)
	diags = append(diags, c.negatedSuffixedLiteralDiagnostics(expr)...)

	resultType := Type(UnknownType{})
	if expr.Operator != ast.UnaryOperatorNot && isNullableOperandType(operandType) {
		diags = append(diags, c.nullableOperandDiagnostic(string(expr.Operator), expr.Operand, operandType, expr))
		c.infer.set(expr, resultType)
		return diags, resultType
	}
	switch expr.Operator {
	case ast.UnaryOperatorNegate:
		if isUnknownType(operandType) {
			resultType = UnknownType{}
			break
		}
		if suffix, ok := integerSuffixForType(operandType); ok && !isSignedInteger(suffix) && !untypedNumericExpression(expr.Operand) {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: unary '-' is not defined for unsigned %s", suffix),
				Node:    expr,
			})
			resultType = UnknownType{}
			break
		}
		if !isNumericType(operandType) {
			if opType, ok := c.resolveUnaryOperatorInterface(operandType, "Neg", "neg"); ok {
				resultType = opType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: unary '%s' requires numeric operand (got %s)%s", expr.Operator, typeName(operandType), taskNote(expr.Operand, operandType)),
				Node:    expr,
			})
			resultType = UnknownType{}
			break
		}
		resultType = operandType
		if literal, ok := operandType.(IntegerType); ok && literal.Literal != nil {
			literal.Literal = new(big.Int).Neg(literal.Literal)
			resultType = literal
		}
	case ast.UnaryOperatorNot:
		diags = append(diags, c.checkCondition("!", expr.Operand, operandType)...)
		boolType := PrimitiveType{Kind: PrimitiveBool}
		resultType = boolType
	case ast.UnaryOperatorBitNot:
		if isUnknownType(operandType) {
			resultType = UnknownType{}
			break
		}
		if !isIntegerType(operandType) {
			if opType, ok := c.resolveUnaryOperatorInterface(operandType, "Not", "not"); ok {
				resultType = opType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: unary '%s' requires integer operand (got %s)%s", expr.Operator, typeName(operandType), taskNote(expr.Operand, operandType)),
				Node:    expr,
			})
			resultType = UnknownType{}
			break
		}
		resultType = operandType
	default:
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: unsupported unary operator %q", expr.Operator),
			Node:    expr,
		})
		resultType = UnknownType{}
	}

	c.infer.set(expr, resultType)
	return diags, resultType
}

func (c *Checker) checkPipe(env *Environment, expr *ast.BinaryExpression, expected Type) ([]Diagnostic, Type) {
	_, whole := c.placeholderLambdaPlan(env, expr.Right)
	if call, ok := expr.Right.(*ast.FunctionCall); ok && !whole {
		whole = c.completeCallOfCallable(env, call)
	}
	pipeCall := buildPipeCall(expr, whole)
	if pipeCall == nil {
		return []Diagnostic{{Message: "typechecker: invalid pipe expression", Node: expr}}, UnknownType{}
	}
	c.pipeCalls[expr] = pipeCall
	pipeDiags, pipeType := c.checkFunctionCallExpressionWithExpectedReturn(env, pipeCall, expected)
	if len(pipeCall.Using) != 0 {
		source := expr.Right.(*ast.FunctionCall)
		c.recordCallableSelection(source, c.callableSelections[pipeCall])
		c.infer.set(source, pipeType)
		if len(source.TypeArguments) == 0 {
			source.TypeArguments = pipeCall.TypeArguments
		}
	}
	c.infer.set(expr, pipeType)
	return pipeDiags, pipeType
}

func (c *Checker) checkBinaryExpression(env *Environment, expr *ast.BinaryExpression) ([]Diagnostic, Type) {
	if expr == nil {
		return nil, UnknownType{}
	}

	if expr.Operator == "|>" || expr.Operator == "|>>" {
		return c.checkPipe(env, expr, nil)
	}

	leftDiags, leftType := c.checkExpression(env, expr.Left)

	var diags []Diagnostic
	diags = append(diags, leftDiags...)

	rightDiags, rightType := c.checkExpression(env, expr.Right)
	if typ, ok := c.comparedLiteralType(env, expr, expr.Right, leftType); ok {
		rightDiags, rightType = nil, typ
	} else if typ, ok := c.comparedLiteralType(env, expr, expr.Left, rightType); ok {
		diags, leftType = nil, typ
	}
	diags = append(diags, rightDiags...)

	operatorDiags, resultType := c.checkBinaryOperator(expr, leftType, rightType)
	diags = append(diags, operatorDiags...)
	c.infer.set(expr, resultType)
	return diags, resultType
}

// checkBinaryOperator types a binary operator whose operands are already
// checked. Compound assignments reuse it with the target's type on the left.
func (c *Checker) checkBinaryOperator(expr *ast.BinaryExpression, leftType, rightType Type) ([]Diagnostic, Type) {
	diags, result := c.binaryOperatorResult(expr, leftType, rightType)
	if len(diags) != 0 || expr.Operator == "==" || expr.Operator == "!=" {
		// An implementation may take a task; otherwise say how to get its result.
		if taskDiags := c.taskOperands(expr, leftType, rightType); len(taskDiags) != 0 {
			return taskDiags, UnknownType{}
		}
		if note := placeholderCallNote(expr.Left) + placeholderCallNote(expr.Right); note != "" && len(diags) != 0 {
			diags[0].Message += note
		} else if len(diags) != 0 && expr.Operator != "&&" && expr.Operator != "||" && !strings.Contains(diags[0].Message, "; add `import") {
			diags[0].Message += c.operandAdvice(expr, leftType, rightType)
		}
	}
	return diags, result
}

func (c *Checker) binaryOperatorResult(expr *ast.BinaryExpression, leftType, rightType Type) ([]Diagnostic, Type) {
	var diags []Diagnostic
	leftType, rightType, adoptDiags := c.adoptBinaryOperands(expr, leftType, rightType)
	diags = append(diags, adoptDiags...)
	if literalDiags := c.unboundedLiteralOperand(expr, leftType, rightType); len(literalDiags) != 0 {
		return append(diags, literalDiags...), UnknownType{}
	}
	rightType, adoptDiags = c.adoptOperatorImplOperand(expr, leftType, rightType)
	diags = append(diags, adoptDiags...)
	if nullableDiags := c.nullableBinaryOperandDiagnostics(expr, leftType, rightType); len(nullableDiags) > 0 {
		return append(diags, nullableDiags...), UnknownType{}
	}
	// Numeric's same-type arithmetic: `T op T` is T (spec 14.1.4).
	switch expr.Operator {
	case "+", "-", "*":
		if param, ok := c.numericTypeParameter(leftType); ok {
			if other, same := normalizeSpecialType(rightType).(TypeParameterType); same && other.ParameterName == param.ParameterName {
				return diags, param
			}
		}
	}

	if result, handled, paramDiags := c.typeParameterOperator(expr, leftType, rightType); handled {
		return append(diags, paramDiags...), result
	}

	resultType := Type(UnknownType{})
	boolType := PrimitiveType{Kind: PrimitiveBool}

	if expr.Operator == "^" && (isRatioType(leftType) || isRatioType(rightType)) {
		diags = append(diags, Diagnostic{
			Message: "typechecker: '^' does not support Ratio operands",
			Node:    expr,
		})
		return diags, UnknownType{}
	}

	switch expr.Operator {
	case "&&", "||":
		diags = append(diags, c.checkCondition(expr.Operator, expr.Left, leftType)...)
		resultType = c.logicalResultType(expr, leftType, rightType)
	case "+": // string concatenation or numeric addition
		switch {
		case isStringType(leftType) && isStringType(rightType):
			resultType = PrimitiveType{Kind: PrimitiveString}
		default:
			resType, err := resolveNumericBinaryType(leftType, rightType)
			if err != "" {
				if opType, ok := c.resolveBinaryOperatorInterface(leftType, rightType, "Add", "add"); ok {
					resultType = opType
				} else {
					diags = append(diags, Diagnostic{
						Message: fmt.Sprintf("typechecker: '+' %s%s", err, c.hiddenOperatorNote("+", leftType, rightType)),
						Node:    binaryDiagnosticNode(expr),
					})
					resultType = UnknownType{}
				}
			} else {
				resultType = resType
			}
		}
	case "-":
		resType, err := resolveNumericBinaryType(leftType, rightType)
		if err != "" {
			if opType, ok := c.resolveBinaryOperatorInterface(leftType, rightType, "Sub", "sub"); ok {
				resultType = opType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = resType
	case "*":
		resType, err := resolveNumericBinaryType(leftType, rightType)
		if err != "" {
			if opType, ok := c.resolveBinaryOperatorInterface(leftType, rightType, "Mul", "mul"); ok {
				resultType = opType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = resType
	case "^":
		resType, err := resolveUnionAwareBinaryType(leftType, rightType, powerResultType)
		if err != "" {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = resType
	case "/":
		resType, err := resolveDivisionBinaryType(leftType, rightType)
		if err != "" {
			if opType, ok := c.resolveBinaryOperatorInterface(leftType, rightType, "Div", "div"); ok {
				resultType = opType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = resType
	case "//":
		intType, err := resolveIntegerBinaryType(leftType, rightType)
		if err != "" {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = intType
	case "%":
		intType, err := resolveIntegerBinaryType(leftType, rightType)
		if err != "" {
			if opType, ok := c.resolveBinaryOperatorInterface(leftType, rightType, "Rem", "rem"); ok {
				resultType = opType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = intType
	case "/%":
		intType, err := resolveIntegerBinaryType(leftType, rightType)
		if err != "" {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = divModOf(intType)
	case ">", "<", ">=", "<=":
		if isUnknownType(leftType) || isUnknownType(rightType) {
			resultType = boolType
			break
		}
		if isStringType(leftType) && isStringType(rightType) {
			resultType = boolType
			break
		}
		// Integers of any widths compare by value (spec 6.3.2).
		_, err := resolveUnionAwareBinaryType(leftType, rightType, comparisonOperandType)
		if err != "" && !(isUnknownType(leftType) || isUnknownType(rightType)) {
			if c.supportsComparisonInterface(leftType, rightType) {
				resultType = boolType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
		}
		resultType = boolType
	case "==", "!=":
		diags = append(diags, c.equalityDiagnostics(expr, leftType, rightType)...)
		resultType = boolType
	case ".&", "&":
		intType, err := resolveIntegerBinaryType(leftType, rightType)
		if err != "" {
			if opType, ok := c.resolveBinaryOperatorInterface(leftType, rightType, "BitAnd", "bit_and"); ok {
				resultType = opType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = intType
	case ".|", "|":
		intType, err := resolveIntegerBinaryType(leftType, rightType)
		if err != "" {
			if opType, ok := c.resolveBinaryOperatorInterface(leftType, rightType, "BitOr", "bit_or"); ok {
				resultType = opType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = intType
	case ".^":
		intType, err := resolveIntegerBinaryType(leftType, rightType)
		if err != "" {
			if opType, ok := c.resolveBinaryOperatorInterface(leftType, rightType, "BitXor", "bit_xor"); ok {
				resultType = opType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = intType
	case ".<<", "<<":
		intType, err := shiftResultType(leftType, rightType)
		if err != "" {
			if opType, ok := c.resolveBinaryOperatorInterface(leftType, rightType, "Shl", "shl"); ok {
				resultType = opType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = intType
	case ".>>", ">>":
		intType, err := shiftResultType(leftType, rightType)
		if err != "" {
			if opType, ok := c.resolveBinaryOperatorInterface(leftType, rightType, "Shr", "shr"); ok {
				resultType = opType
				break
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, err, c.hiddenOperatorNote(expr.Operator, leftType, rightType)),
				Node:    binaryDiagnosticNode(expr),
			})
			resultType = UnknownType{}
			break
		}
		resultType = intType
	case "|>", "|>>":
		// Pipe expressions are desugared by the interpreter; the checker currently
		// treats them as opaque and propagates the right-hand side type.
		resultType = rightType
	default:
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: unsupported binary operator %q", expr.Operator),
			Node:    expr,
		})
		resultType = UnknownType{}
	}
	return diags, resultType
}

func (c *Checker) resolveBinaryOperatorInterface(leftType, rightType Type, ifaceName, methodName string) (Type, bool) {
	if leftType == nil || isUnknownType(leftType) {
		return UnknownType{}, false
	}
	iface := InterfaceType{InterfaceName: ifaceName}
	args := []Type{rightType, UnknownType{}}
	if ok, _ := c.typeImplementsInterface(leftType, iface, args); !ok {
		converted, _, ok := c.convertedOperand(leftType, rightType, ifaceName, methodName)
		return converted.Return, ok
	}
	fnType, ok := c.protocolMethod(leftType, ifaceName, methodName, []Type{rightType})
	if !ok {
		fnType, ok, _ = c.lookupMethod(leftType, methodName, true, true)
	}
	if !ok {
		return UnknownType{}, true
	}
	if len(fnType.Params) > 0 {
		expected := fnType.Params[0]
		if rightType != nil && !isUnknownType(rightType) && expected != nil && !isUnknownType(expected) && !typeAssignable(rightType, expected) {
			return UnknownType{}, false
		}
	}
	if fnType.Return == nil {
		return UnknownType{}, true
	}
	return fnType.Return, true
}

func (c *Checker) resolveUnaryOperatorInterface(operandType Type, ifaceName, methodName string) (Type, bool) {
	if operandType == nil || isUnknownType(operandType) {
		return UnknownType{}, false
	}
	if parameter, ok := operandType.(TypeParameterType); ok {
		for _, constraint := range c.typeParamConstraints(parameter.ParameterName) {
			decl := c.resolveConstraintInterfaceType(constraint)
			if decl.err != "" || decl.iface.InterfaceName != ifaceName {
				continue
			}
			if method, found := c.methodFromConstraint(parameter.ParameterName, constraint, methodName); found {
				return method.Return, true
			}
		}
		return UnknownType{}, false
	}
	iface := InterfaceType{InterfaceName: ifaceName}
	if ok, _ := c.typeImplementsInterface(operandType, iface, []Type{UnknownType{}}); !ok {
		return UnknownType{}, false
	}
	fnType, ok, _ := c.lookupMethod(operandType, methodName, true, true)
	if !ok {
		return UnknownType{}, true
	}
	if fnType.Return == nil {
		return UnknownType{}, true
	}
	return fnType.Return, true
}

func (c *Checker) supportsComparisonInterface(leftType, rightType Type) bool {
	if leftType == nil || rightType == nil {
		return false
	}
	if ok, _ := c.typeImplementsInterface(leftType, InterfaceType{InterfaceName: "PartialOrd"}, []Type{rightType}); ok {
		return true
	}
	if ok, _ := c.typeImplementsInterface(leftType, InterfaceType{InterfaceName: "Ord"}, nil); ok {
		if typeAssignable(leftType, rightType) && typeAssignable(rightType, leftType) {
			return true
		}
	}
	_, _, partial := c.convertedOperand(leftType, rightType, "PartialOrd", "partial_cmp")
	_, _, total := c.convertedOperand(leftType, rightType, "Ord", "cmp")
	return partial || total
}

func binaryDiagnosticNode(expr *ast.BinaryExpression) ast.Node {
	if expr == nil {
		return nil
	}
	current := expr.Left
	for {
		if bin, ok := current.(*ast.BinaryExpression); ok {
			current = bin.Right
			continue
		}
		if node, ok := current.(ast.Node); ok {
			return node
		}
		return expr
	}
}

func resolveNumericBinaryType(left, right Type) (Type, string) {
	return resolveUnionAwareBinaryType(left, right, resolveNumericBinaryTypeConcrete)
}

func resolveNumericBinaryTypeConcrete(left, right Type) (Type, string) {
	if isUnknownType(left) || isUnknownType(right) {
		return UnknownType{}, ""
	}
	if isTypeParameter(left) || isTypeParameter(right) {
		return UnknownType{}, ""
	}
	if isRatioType(left) || isRatioType(right) {
		// Ratio arithmetic comes from implementations (spec 6.12.3, 14.1.4).
		return UnknownType{}, noImplementationMessage(left, right)
	}
	if isFloatType(left) || isFloatType(right) {
		if !isNumericType(left) || !isNumericType(right) {
			return UnknownType{}, noImplementationMessage(left, right)
		}
		return resolveFloatBinaryType(left, right)
	}
	if !isNumericType(left) || !isNumericType(right) {
		return UnknownType{}, noImplementationMessage(left, right)
	}
	return resolveIntegerBinaryTypeConcrete(left, right)
}

func noImplementationMessage(left, right Type) string {
	return fmt.Sprintf("has no implementation for %s and %s", typeName(left), typeName(right))
}

func resolveDivisionBinaryType(left, right Type) (Type, string) {
	return resolveUnionAwareBinaryType(left, right, resolveDivisionBinaryTypeConcrete)
}

func resolveDivisionBinaryTypeConcrete(left, right Type) (Type, string) {
	if isUnknownType(left) || isUnknownType(right) {
		return UnknownType{}, ""
	}
	if isTypeParameter(left) || isTypeParameter(right) {
		return UnknownType{}, ""
	}
	if isRatioType(left) || isRatioType(right) {
		// Ratio arithmetic comes from implementations (spec 6.12.3, 14.1.4).
		return UnknownType{}, noImplementationMessage(left, right)
	}
	if isFloatType(left) || isFloatType(right) {
		if !isNumericType(left) || !isNumericType(right) {
			return UnknownType{}, noImplementationMessage(left, right)
		}
		return resolveFloatBinaryType(left, right)
	}
	if !isNumericType(left) || !isNumericType(right) {
		return UnknownType{}, noImplementationMessage(left, right)
	}
	return FloatType{Suffix: "f64"}, ""
}

func resolveFloatBinaryType(left, right Type) (Type, string) {
	result := "f32"
	if lFloat, ok := left.(FloatType); ok && lFloat.Suffix == "f64" {
		result = "f64"
	}
	if rFloat, ok := right.(FloatType); ok && rFloat.Suffix == "f64" {
		result = "f64"
	}
	return FloatType{Suffix: result}, ""
}

func resolveIntegerBinaryType(left, right Type) (Type, string) {
	return resolveUnionAwareBinaryType(left, right, resolveIntegerBinaryTypeConcrete)
}

func resolveIntegerBinaryTypeConcrete(left, right Type) (Type, string) {
	if isUnknownType(left) || isUnknownType(right) {
		return UnknownType{}, ""
	}
	if isTypeParameter(left) || isTypeParameter(right) {
		return UnknownType{}, ""
	}
	leftSuffix, ok := integerSuffixForType(left)
	if !ok {
		return UnknownType{}, fmt.Sprintf("requires integer operands (got %s and %s)", typeName(left), typeName(right))
	}
	rightSuffix, ok := integerSuffixForType(right)
	if !ok {
		return UnknownType{}, fmt.Sprintf("requires integer operands (got %s and %s)", typeName(left), typeName(right))
	}
	if suffix, ok := preserveIntegerLiteralResult(left, right, leftSuffix, rightSuffix); ok {
		return IntegerType{Suffix: suffix}, ""
	}
	resultSuffix, errMsg := promoteIntegerSuffixes(leftSuffix, rightSuffix)
	if errMsg != "" {
		return UnknownType{}, errMsg
	}
	return IntegerType{Suffix: resultSuffix}, ""
}

func resolveUnionAwareBinaryType(left, right Type, resolver func(Type, Type) (Type, string)) (Type, string) {
	if isUnknownType(left) || isUnknownType(right) {
		return UnknownType{}, ""
	}
	if isTypeParameter(left) || isTypeParameter(right) {
		return UnknownType{}, ""
	}
	leftVariants := unionVariantsFromType(expandAliasForUnion(left))
	rightVariants := unionVariantsFromType(expandAliasForUnion(right))
	if len(leftVariants) == 1 && len(rightVariants) == 1 {
		return resolver(leftVariants[0], rightVariants[0])
	}
	results := make([]Type, 0, len(leftVariants)*len(rightVariants))
	for _, leftVariant := range leftVariants {
		for _, rightVariant := range rightVariants {
			result, err := resolver(leftVariant, rightVariant)
			if err != "" {
				return UnknownType{}, err
			}
			if isUnknownType(result) {
				return UnknownType{}, ""
			}
			results = append(results, result)
		}
	}
	return normalizeUnionTypes(results), ""
}

func integerSuffixForType(t Type) (string, bool) {
	switch val := t.(type) {
	case IntegerType:
		if val.Suffix != "" {
			return val.Suffix, true
		}
		return "i32", true
	case PrimitiveType:
		if val.Kind == PrimitiveInt {
			return "i32", true
		}
	}
	return "", false
}

func preserveIntegerLiteralResult(left, right Type, leftSuffix, rightSuffix string) (string, bool) {
	if integerLiteralFitsTarget(right, leftSuffix) {
		return leftSuffix, true
	}
	if integerLiteralFitsTarget(left, rightSuffix) {
		return rightSuffix, true
	}
	return "", false
}

func integerLiteralFitsTarget(t Type, target string) bool {
	lit, ok := t.(IntegerType)
	if !ok || lit.Explicit || lit.Literal == nil {
		return false
	}
	info, ok := integerInfo(target)
	if !ok {
		return false
	}
	if info.signed {
		return lit.Literal.Cmp(info.min) >= 0 && lit.Literal.Cmp(info.max) <= 0
	}
	if lit.Literal.Sign() < 0 {
		return false
	}
	return lit.Literal.Cmp(info.max) <= 0
}

func promoteIntegerSuffixes(left, right string) (string, string) {
	leftInfo, ok := integerInfo(left)
	if !ok {
		return "", fmt.Sprintf("requires integer operands, got %s", left)
	}
	rightInfo, ok := integerInfo(right)
	if !ok {
		return "", fmt.Sprintf("requires integer operands, got %s", right)
	}
	bits, signed := PromotedInteger(leftInfo.bits, leftInfo.signed, rightInfo.bits, rightInfo.signed)
	pointerSized, smallest := "usize", smallestUnsignedFor
	if signed {
		pointerSized, smallest = "isize", smallestSignedFor
	}
	if bits == 64 && (left == pointerSized || right == pointerSized) {
		return pointerSized, ""
	}
	if suffix, ok := smallest(bits); ok {
		return suffix, ""
	}
	// The unsigned type is no answer: it does not hold the negative values.
	return "", fmt.Sprintf("has no result type for %s and %s: it needs %d bits; cast an operand with `as` (spec 6.3.2)", left, right, bits)
}

func comparisonOperandType(left, right Type) (Type, string) {
	if isIntegerType(left) && isIntegerType(right) {
		return IntegerType{Suffix: "i32"}, ""
	}
	return resolveNumericBinaryTypeConcrete(left, right)
}

// powerResultType types `base ^ exponent`: the exponent is a count, so the
// result has the base's type (spec 6.3.2).
func powerResultType(left, right Type) (Type, string) {
	return resolveUnionAwareBinaryType(left, right, powerResultTypeConcrete)
}

func powerResultTypeConcrete(left, right Type) (Type, string) {
	if isUnknownType(left) || isUnknownType(right) || isTypeParameter(left) || isTypeParameter(right) {
		return UnknownType{}, ""
	}
	if !isNumericType(left) || !isNumericType(right) {
		return UnknownType{}, noImplementationMessage(left, right)
	}
	if suffix, ok := integerSuffixForType(left); ok {
		if _, ok := integerSuffixForType(right); !ok {
			return UnknownType{}, fmt.Sprintf("requires an integer exponent for an integer base (got %s and %s)", typeName(left), typeName(right))
		}
		return IntegerType{Suffix: suffix}, ""
	}
	return left, ""
}

// shiftResultType types a shift: the count may be any integer type and the
// result has the shifted operand's type; neither operand is promoted (spec
// 6.3.2).
func shiftResultType(left, right Type) (Type, string) {
	return resolveUnionAwareBinaryType(left, right, shiftResultTypeConcrete)
}

func shiftResultTypeConcrete(left, right Type) (Type, string) {
	if isUnknownType(left) || isUnknownType(right) || isTypeParameter(left) || isTypeParameter(right) {
		return UnknownType{}, ""
	}
	leftSuffix, ok := integerSuffixForType(left)
	if !ok {
		return UnknownType{}, fmt.Sprintf("requires integer operands (got %s and %s)", typeName(left), typeName(right))
	}
	if _, ok := integerSuffixForType(right); !ok {
		return UnknownType{}, fmt.Sprintf("requires integer operands (got %s and %s)", typeName(left), typeName(right))
	}
	return IntegerType{Suffix: leftSuffix}, ""
}

// divModOf is the type of `/%` for a promoted operand type. A union operand
// promotes member by member, and so does its result (spec 6.3.2).
func divModOf(integer Type) Type {
	union, ok := normalizeSpecialType(expandAliasForUnion(integer)).(UnionLiteralType)
	if !ok {
		return AppliedType{Base: builtinDivModType(), Arguments: []Type{integer}}
	}
	members := make([]Type, len(union.Members))
	for i, member := range union.Members {
		members[i] = divModOf(member)
	}
	return buildUnionType(members...)
}
