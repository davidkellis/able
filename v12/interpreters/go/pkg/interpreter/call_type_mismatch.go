package interpreter

import (
	"fmt"
	"math/big"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Spec 5.1: dynamic code is not checked statically, so a dynamic function's
// parameters and return type are checked at run time by the rule a typed
// binding write uses (§5.3: widening conversions only), raising MatchError at
// the call, before the body runs, or at the return. Untyped literals written
// against a numeric annotation take that type (§6.1.1), as the checker gives
// them in static code.

func (i *Interpreter) callTypeMismatch(message string) error {
	return i.matchErrorSignal(message)
}

func (i *Interpreter) returnTypeMismatch(expected, actual string) error {
	return i.callTypeMismatch(fmt.Sprintf("Return type mismatch: expected %s, got %s", expected, actual))
}

// registerDynamicModule records runtime-defined functions and adopts the
// literals of typed declarations and numeric returns.
func (i *Interpreter) registerDynamicModule(module *ast.Module) {
	ast.Walk(module, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FunctionDefinition:
			i.dynamicDecls.Store(n, struct{}{})
			i.adoptReturnLiterals(n)
		case *ast.AssignmentExpression:
			if typed, ok := n.Left.(*ast.TypedPattern); ok && typed != nil {
				i.noteDynamicArrayLiteralType(n.Right, typed.TypeAnnotation)
				if literal, ok := adoptableLiteral(n.Right, typed.TypeAnnotation); ok {
					kind := ast.IntegerType(cachedSimpleTypeName(typed.TypeAnnotation))
					literal.IntegerType = &kind
				}
			}
		}
		return true
	})
}

func (i *Interpreter) isDynamicFunction(fn *runtime.FunctionValue) bool {
	if i == nil || fn == nil {
		return false
	}
	decl, ok := fn.Declaration.(*ast.FunctionDefinition)
	if !ok || decl == nil {
		return false
	}
	_, found := i.dynamicDecls.Load(decl)
	return found
}

func (i *Interpreter) adoptReturnLiterals(fn *ast.FunctionDefinition) {
	if fn == nil || fn.ReturnType == nil || fn.Body == nil {
		return
	}
	adopt := func(expr ast.Expression) {
		i.noteDynamicArrayLiteralType(expr, fn.ReturnType)
		if literal, ok := adoptableLiteral(expr, fn.ReturnType); ok {
			kind := ast.IntegerType(cachedSimpleTypeName(fn.ReturnType))
			literal.IntegerType = &kind
		}
	}
	ast.Walk(fn.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression:
			return false
		case *ast.ReturnStatement:
			adopt(n.Argument)
		}
		return true
	})
	if count := len(fn.Body.Body); count > 0 {
		if tail, ok := fn.Body.Body[count-1].(ast.Expression); ok {
			adopt(tail)
		}
	}
}

// adoptableLiteral is an unsuffixed integer literal, or its negation, whose
// value fits the simple integer type target.
func adoptableLiteral(expr ast.Expression, target ast.TypeExpression) (*ast.IntegerLiteral, bool) {
	value, literal := untypedLiteralValue(expr)
	if literal == nil || !integerValueWithinRange(literal.Value, runtime.IntegerType(cachedSimpleTypeName(target))) {
		return nil, false
	}
	return literal, integerValueWithinRange(value, runtime.IntegerType(cachedSimpleTypeName(target)))
}

func untypedLiteralValue(expr ast.Expression) (*big.Int, *ast.IntegerLiteral) {
	negative := false
	if unary, ok := expr.(*ast.UnaryExpression); ok && unary != nil && unary.Operator == "-" {
		expr, negative = unary.Operand, true
	}
	literal, ok := expr.(*ast.IntegerLiteral)
	if !ok || literal == nil || literal.IntegerType != nil || literal.Value == nil {
		return nil, nil
	}
	value := new(big.Int).Set(literal.Value)
	if negative {
		value.Neg(value)
	}
	return value, literal
}

// callArgumentLiteral finds the untyped literal written for parameter idx (with
// or without an injected receiver) whose value is the argument's value.
func callArgumentLiteral(call *ast.FunctionCall, idx int, value runtime.Value) *big.Int {
	if call == nil {
		return nil
	}
	actual, ok := value.(runtime.IntegerValue)
	if !ok {
		return nil
	}
	for _, at := range []int{idx, idx - 1} {
		if at < 0 || at >= len(call.Arguments) {
			continue
		}
		if written, literal := untypedLiteralValue(call.Arguments[at]); literal != nil && written.Cmp(actual.BigInt()) == 0 {
			return written
		}
	}
	return nil
}

// dynamicTypeSkipped leaves generic and Self-relative types to binding.
func dynamicTypeSkipped(fn *runtime.FunctionValue, decl *ast.FunctionDefinition, declared ast.TypeExpression, resolved ast.TypeExpression) bool {
	generics := genericNameSet(decl.GenericParams)
	for name := range genericNameSet(decl.InferredGenericParams) {
		generics[name] = struct{}{}
	}
	generics["Self"] = struct{}{}
	if fn.MethodSet != nil {
		for name := range genericNameSet(fn.MethodSet.GenericParams) {
			generics[name] = struct{}{}
		}
	}
	return typeExpressionUsesGenerics(declared, generics) || typeExpressionUsesGenerics(resolved, generics)
}

// dynamicArgument converts an argument for a dynamic function's parameter.
func (i *Interpreter) dynamicArgument(fn *runtime.FunctionValue, idx int, paramType ast.TypeExpression, arg runtime.Value, call *ast.FunctionCall, env *runtime.Environment) (runtime.Value, error) {
	decl, _ := fn.Declaration.(*ast.FunctionDefinition)
	if decl == nil || paramType == nil {
		return arg, nil
	}
	if isVoidTypeExpr(paramType) {
		return i.coerceValueToTypeInEnv(paramType, arg, env)
	}
	var declared ast.TypeExpression
	name := fmt.Sprintf("param_%d", idx)
	if idx < len(decl.Params) && decl.Params[idx] != nil {
		declared = decl.Params[idx].ParamType
		if id, ok := decl.Params[idx].Name.(*ast.Identifier); ok && id != nil {
			name = id.Name
		}
	}
	resolved := paramType
	if fn.MethodSet != nil && fn.MethodSet.TargetType != nil {
		resolved = resolveSelfTypeExpr(paramType, fn.MethodSet.TargetType)
	}
	if dynamicTypeSkipped(fn, decl, declared, resolved) {
		return i.coerceValueToTypeInEnv(paramType, arg, env)
	}
	value := bytecodeMaterializeRawValue(bytecodeSlotReadValue(arg))
	target := runtime.IntegerType(cachedSimpleTypeName(resolved))
	if written := callArgumentLiteral(call, idx, value); written != nil && integerValueWithinRange(written, target) {
		value = runtime.NewBigIntValue(written, target)
	} else if literal, ok := value.(runtime.IntegerValue); ok && call == nil && literal.TypeSuffix == runtime.IntegerI32 && integerValueWithinRange(literal.BigInt(), target) {
		// Index and operator syntax has no argument list to inspect; an i32
		// there is taken to be its literal and converts when it fits.
		value = runtime.NewBigIntValue(literal.BigInt(), target)
	}
	converted, err := i.assignmentTypedPatternValue(resolved, value, env)
	if _, mismatch := asPatternMismatch(err); mismatch {
		return nil, i.callTypeMismatch(fmt.Sprintf("Parameter type mismatch for '%s': expected %s, got %s", name, ast.TypeLabel(resolved), i.runtimeTypeLabel(value)))
	}
	return i.boundaryValue(resolved, value, converted), err
}

// boundaryValue keeps a concrete value that the binding rule only viewed
// through an interface inside a union (`!i64` holding an Error struct), as
// an unchecked union parameter or return always has: dynamic code keeps
// reading its fields.
func (i *Interpreter) boundaryValue(target ast.TypeExpression, original, converted runtime.Value) runtime.Value {
	if !i.coerceValueToTypeWouldBeNoOp(target) {
		return converted
	}
	switch converted.(type) {
	case *runtime.InterfaceValue, runtime.InterfaceValue:
		switch original.(type) {
		case *runtime.InterfaceValue, runtime.InterfaceValue:
			return converted
		}
		return original
	}
	return converted
}

// dynamicReturnValue converts a dynamic function's returned value.
func (i *Interpreter) dynamicReturnValue(fn *runtime.FunctionValue, returnType ast.TypeExpression, value runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	decl, _ := fn.Declaration.(*ast.FunctionDefinition)
	if decl == nil || returnType == nil {
		return value, nil
	}
	if isVoidTypeExpr(returnType) {
		return runtime.VoidValue{}, nil
	}
	resolved := returnType
	if fn.MethodSet != nil && fn.MethodSet.TargetType != nil {
		resolved = resolveSelfTypeExpr(returnType, fn.MethodSet.TargetType)
	}
	if dynamicTypeSkipped(fn, decl, decl.ReturnType, resolved) {
		return i.coerceReturnValue(returnType, value, nil, env)
	}
	value = bytecodeMaterializeRawValue(bytecodeSlotReadValue(value))
	converted, err := i.assignmentTypedPatternValue(resolved, value, env)
	if _, mismatch := asPatternMismatch(err); mismatch {
		return nil, i.returnTypeMismatch(ast.TypeLabel(resolved), i.runtimeTypeLabel(value))
	}
	return i.boundaryValue(resolved, value, converted), err
}

func (i *Interpreter) runtimeTypeLabel(value runtime.Value) string {
	if isVoidValue(value) {
		return "void"
	}
	if expr := i.typeExpressionFromValue(value); expr != nil {
		return ast.TypeLabel(expr)
	}
	return describeRuntimeValue(value)
}

// coerceSlotParam converts an argument for a slot-layout parameter whose
// value is not already an exact match.
func (i *Interpreter) coerceSlotParam(fn *runtime.FunctionValue, idx int, simple string, paramType ast.TypeExpression, arg runtime.Value, call *ast.FunctionCall, env *runtime.Environment) (runtime.Value, error) {
	if i.isDynamicFunction(fn) {
		return i.dynamicArgument(fn, idx, paramType, arg, call, env)
	}
	if coerced, ok, err := inlineCoerceValueBySimpleType(simple, arg); err != nil || ok {
		return coerced, err
	}
	return i.coerceValueToTypeInEnv(paramType, arg, env)
}
