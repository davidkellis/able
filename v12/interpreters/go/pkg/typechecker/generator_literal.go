package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// generatorElementKey prefixes the environment entry that holds the element
// type a generator driver's `yield` accepts. No identifier starts with it.
const generatorElementKey = "$yield:"

// iteratorElementContext is the element type a generator literal takes from
// the type its context expects (spec 6.7), or unknown.
func iteratorElementContext(expected Type) Type {
	if success, ok := resultSuccessType(expandAliasForUnion(expected)); ok {
		expected = success
	}
	switch t := expected.(type) {
	case NullableType:
		return iteratorElementContext(t.Inner)
	case IteratorType:
		return t.Element
	case AppliedType:
		if iface, ok := t.Base.(InterfaceType); ok && iface.InterfaceName == "Iterator" && len(t.Arguments) == 1 {
			return t.Arguments[0]
		}
	}
	return UnknownType{}
}

// checkGeneratorYieldCall checks `gen.yield(value)` where the element type is
// known. Other uses of the driver keep the ordinary dynamic checks.
func (c *Checker) checkGeneratorYieldCall(env *Environment, call *ast.FunctionCall) ([]Diagnostic, bool) {
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Safe || len(call.Arguments) != 1 || env == nil {
		return nil, false
	}
	driver, ok := member.Object.(*ast.Identifier)
	method, named := member.Member.(*ast.Identifier)
	if !ok || !named || method.Name != "yield" {
		return nil, false
	}
	if bound, found := env.Lookup(driver.Name); !found || !isUnknownType(bound) {
		return nil, false
	}
	expected, found := env.Lookup(generatorElementKey + driver.Name)
	if !found {
		return nil, false
	}
	value := call.Arguments[0]
	diags, actual := c.checkExpressionWithExpectedType(env, value, expected)
	if adopted, ok := c.adoptNumericLiteralContext(value, actual, expected); ok {
		actual = adopted
	}
	c.infer.set(call, StructType{StructName: "void"})
	if len(diags) != 0 || c.typeAssignableInExpectedContext(actual, expected) || c.typeAssignableToExpectedInterfaceMember(actual, expected) {
		return diags, true
	}
	message := fmt.Sprintf("typechecker: generator yields %s, got %s", typeName(expected), typeName(actual))
	if text, ok := literalMismatchMessage(actual, expected); ok {
		message = "typechecker: " + text
	}
	return append(diags, Diagnostic{Message: message, Node: value}), true
}

func (c *Checker) checkIteratorLiteral(env *Environment, lit *ast.IteratorLiteral, context ...Type) ([]Diagnostic, Type) {
	if lit == nil {
		return nil, IteratorType{Element: UnknownType{}}
	}
	c.taskBodyDepth++
	defer func() { c.taskBodyDepth-- }()
	defer c.enterFunctionBody()()
	outer := c.generatorFrame
	c.generatorFrame = len(c.returnTypeStack) + 1
	defer func() { c.generatorFrame = outer }()
	var expected Type = UnknownType{}
	if lit.ElementType != nil {
		expected = c.resolveTypeReference(lit.ElementType)
		if expected == nil {
			expected = UnknownType{}
		}
	} else if len(context) != 0 {
		expected = iteratorElementContext(context[0])
	}
	bodyEnv := env
	if bodyEnv == nil {
		bodyEnv = c.global.Extend()
	} else {
		bodyEnv = env.Extend()
	}
	driver := "gen"
	if lit.Binding != nil && lit.Binding.Name != "" {
		driver = lit.Binding.Name
	}
	bodyEnv.Define("gen", UnknownType{})
	bodyEnv.Define(driver, UnknownType{})
	if !isUnknownType(expected) {
		bodyEnv.Define(generatorElementKey+driver, expected)
	}
	var inferred Type = UnknownType{}
	var diags []Diagnostic
	for _, stmt := range lit.Body {
		if stmt == nil {
			continue
		}
		if yieldStmt, ok := stmt.(*ast.YieldStatement); ok {
			yieldDiags, yieldType := c.checkIteratorYield(bodyEnv, yieldStmt, expected)
			diags = append(diags, yieldDiags...)
			inferred = mergeIteratorElementType(inferred, yieldType)
			continue
		}
		diags = append(diags, c.checkStatement(bodyEnv, stmt)...)
		if value, ok := stmt.(ast.Expression); ok {
			diags = append(diags, c.unusedError(value)...)
		}
	}
	diags = append(diags, c.driverMembers(bodyEnv, lit, expected)...)
	elementType := expected
	if elementType == nil || isUnknownType(elementType) {
		elementType = inferred
	}
	if elementType == nil {
		elementType = UnknownType{}
	}
	return diags, IteratorType{Element: elementType}
}

func (c *Checker) checkIteratorYield(env *Environment, stmt *ast.YieldStatement, expected Type) ([]Diagnostic, Type) {
	var diags []Diagnostic
	valueType := Type(PrimitiveType{Kind: PrimitiveNil})
	if stmt.Expression != nil {
		exprDiags, exprType := c.checkExpression(env, stmt.Expression)
		diags = append(diags, exprDiags...)
		if exprType != nil {
			valueType = exprType
		} else {
			valueType = UnknownType{}
		}
	}
	if expected == nil || isUnknownType(expected) {
		return diags, valueType
	}
	if adopted, ok := c.adoptNumericLiteralContext(stmt.Expression, valueType, expected); ok {
		valueType = adopted
	}
	if typeAssignable(valueType, expected) {
		return diags, valueType
	}
	actual := typeName(valueType)
	if actual == "" {
		actual = "unknown"
	}
	message := fmt.Sprintf(
		"typechecker: iterator annotation expects elements of type %s, got %s",
		typeName(expected),
		actual,
	)
	if msg, ok := literalMismatchMessage(valueType, expected); ok {
		message = fmt.Sprintf("typechecker: %s", msg)
	}
	diags = append(diags, Diagnostic{
		Message: message,
		Node:    stmt,
	})
	return diags, valueType
}
