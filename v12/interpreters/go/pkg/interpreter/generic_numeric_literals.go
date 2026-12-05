package interpreter

import (
	"fmt"
	"math/big"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// genericNumericLiteralValue builds an unsuffixed literal that adopts a type
// parameter (spec 6.1.1 rule 4) in the type that parameter is bound to for
// this call. It reports false when the literal does not adopt a parameter or
// the binding is unavailable, leaving the ordinary literal typing.
func (i *Interpreter) genericNumericLiteralValue(node ast.Node, env *runtime.Environment) (runtime.Value, bool, error) {
	param, ok := i.checkedTypeParameter(node)
	if !ok || env == nil {
		return nil, false, nil
	}
	bound, err := env.Get(param + "_type")
	if err != nil {
		return nil, false, nil
	}
	var typeName string
	switch name := bound.(type) {
	case runtime.StringValue:
		typeName = name.Val
	case *runtime.StringValue:
		if name != nil {
			typeName = name.Val
		}
	}
	switch lit := node.(type) {
	case *ast.IntegerLiteral:
		if lit.Value == nil {
			return nil, false, nil
		}
		if typeName == string(runtime.FloatF32) || typeName == string(runtime.FloatF64) {
			precise := new(big.Float).SetInt(lit.Value)
			value, _ := precise.Float64()
			return runtime.FloatValue{Val: normalizeFloat(runtime.FloatType(typeName), value), TypeSuffix: runtime.FloatType(typeName)}, true, nil
		}
		kind := runtime.IntegerType(typeName)
		info, err := getIntegerInfo(kind)
		if err != nil {
			return nil, false, nil
		}
		value := new(big.Int).Set(lit.Value)
		if value.Cmp(info.min) < 0 || value.Cmp(info.max) > 0 {
			return nil, true, fmt.Errorf("literal %s does not fit in %s", value.String(), typeName)
		}
		return runtime.NewBigIntValue(value, kind), true, nil
	case *ast.FloatLiteral:
		if typeName == string(runtime.FloatF32) || typeName == string(runtime.FloatF64) {
			return runtime.FloatValue{Val: normalizeFloat(runtime.FloatType(typeName), lit.Value), TypeSuffix: runtime.FloatType(typeName)}, true, nil
		}
		if _, err := getIntegerInfo(runtime.IntegerType(typeName)); err == nil {
			return nil, true, fmt.Errorf("literal %v does not fit in %s", lit.Value, typeName)
		}
	}
	return nil, false, nil
}

// genericLiteralInstructionValue evaluates a GenericLiteral instruction: the
// literal in its type parameter's bound type, or its ordinary default type
// when the binding is unavailable.
func (i *Interpreter) genericLiteralInstructionValue(node ast.Node, env *runtime.Environment) (runtime.Value, error) {
	if value, ok, err := i.genericNumericLiteralValue(node, env); ok {
		return value, err
	}
	switch lit := node.(type) {
	case *ast.IntegerLiteral:
		value := new(big.Int)
		if lit.Value != nil {
			value.Set(lit.Value)
		}
		info, err := getIntegerInfo(runtime.IntegerI32)
		if err != nil {
			return nil, err
		}
		if err := ensureFitsInteger(info, value); err != nil {
			return nil, err
		}
		return runtime.NewBigIntValue(value, runtime.IntegerI32), nil
	case *ast.FloatLiteral:
		return runtime.FloatValue{Val: lit.Value, TypeSuffix: runtime.FloatF64}, nil
	}
	return nil, fmt.Errorf("generic literal instruction without a literal")
}
