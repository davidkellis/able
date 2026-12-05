//go:build !(js && wasm)

package interpreter

import (
	"math/big"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
	"able/interpreter-go/pkg/typechecker"
)

func contextualLiteralUsesI32(facts bytecodeInferenceFacts, literal *ast.IntegerLiteral) bool {
	if literal == nil || literal.IntegerType != nil {
		return true
	}
	switch typ := facts[literal].(type) {
	case typechecker.IntegerType:
		return typ.Suffix == "" || typ.Suffix == string(runtime.IntegerI32)
	case typechecker.FloatType, typechecker.TypeParameterType:
		return false
	default:
		return true
	}
}

func (i *Interpreter) contextualNumericLiteralCarrier(literal *ast.IntegerLiteral) string {
	switch target := i.runtimeInferenceFactsSnapshot()[literal].(type) {
	case typechecker.IntegerType:
		return target.Suffix
	case typechecker.FloatType:
		return target.Suffix
	default:
		return ""
	}
}

func (i *Interpreter) contextualNumericLiteralValue(literal *ast.IntegerLiteral) (runtime.Value, bool, error) {
	if i == nil || literal == nil || literal.IntegerType != nil || literal.Value == nil {
		return nil, false, nil
	}
	inferred := i.runtimeInferenceFactsSnapshot()[literal]
	switch target := inferred.(type) {
	case typechecker.IntegerType:
		if target.Suffix == "" || target.Suffix == string(runtime.IntegerI32) {
			return nil, false, nil
		}
		kind := runtime.IntegerType(target.Suffix)
		info, err := getIntegerInfo(kind)
		if err != nil {
			return nil, true, err
		}
		value := new(big.Int).Set(literal.Value)
		if err := ensureFitsInteger(info, value); err != nil {
			return nil, true, err
		}
		return runtime.NewBigIntValue(value, kind), true, nil
	case typechecker.FloatType:
		precise := new(big.Float).SetInt(literal.Value)
		var value float64
		kind := runtime.FloatType(target.Suffix)
		if kind == runtime.FloatF32 {
			single, _ := precise.Float32()
			value = float64(single)
		} else {
			value, _ = precise.Float64()
		}
		return runtime.FloatValue{Val: value, TypeSuffix: kind}, true, nil
	default:
		return nil, false, nil
	}
}

// floatLiteralSuffix is the literal's suffix, else the float type the checker
// selected from context (spec 6.1.2: `g * 0.5` with `g: f32`), else f64.
func (i *Interpreter) floatLiteralSuffix(literal *ast.FloatLiteral) runtime.FloatType {
	if literal == nil {
		return runtime.FloatF64
	}
	if literal.FloatType != nil {
		return runtime.FloatType(*literal.FloatType)
	}
	if i != nil {
		if target, ok := i.runtimeInferenceFactsSnapshot()[literal].(typechecker.FloatType); ok && target.Suffix == string(runtime.FloatF32) {
			return runtime.FloatF32
		}
	}
	return runtime.FloatF64
}

// floatLiteralKind is the literal's float type for bytecode lowering: its
// suffix, else the f32 the checker selected from context, else f64.
func (ctx *bytecodeLoweringContext) floatLiteralKind(literal *ast.FloatLiteral) runtime.FloatType {
	if literal == nil {
		return runtime.FloatF64
	}
	if literal.FloatType != nil {
		return runtime.FloatType(*literal.FloatType)
	}
	if ctx != nil {
		if target, ok := ctx.inferenceFacts[literal].(typechecker.FloatType); ok && target.Suffix == string(runtime.FloatF32) {
			return runtime.FloatF32
		}
	}
	return runtime.FloatF64
}

// contextualIntegerCarrier reports a non-i32 type the checker selected for an
// unsuffixed integer literal: an integer suffix, or "" when it adopted a float
// type. It reports false when the literal stays i32.
func (ctx *bytecodeLoweringContext) contextualIntegerCarrier(literal *ast.IntegerLiteral) (string, bool) {
	if ctx == nil || literal == nil || literal.IntegerType != nil {
		return "", false
	}
	switch target := ctx.inferenceFacts[literal].(type) {
	case typechecker.IntegerType:
		if target.Suffix == "" || target.Suffix == string(runtime.IntegerI32) {
			return "", false
		}
		return target.Suffix, true
	case typechecker.FloatType, typechecker.TypeParameterType:
		return "", true
	}
	return "", false
}

// checkedTypeParameter reports the type parameter inferred for an expression.
func (i *Interpreter) checkedTypeParameter(node ast.Node) (string, bool) {
	if i == nil || node == nil {
		return "", false
	}
	param, ok := i.runtimeInferenceFactsSnapshot()[node].(typechecker.TypeParameterType)
	return param.ParameterName, ok && param.ParameterName != ""
}

func (ctx *bytecodeLoweringContext) binaryUsesTypeParameter(expr *ast.BinaryExpression) bool {
	_, ok := ctx.inferenceFacts[expr.Left].(typechecker.TypeParameterType)
	return ok
}

// callableUsesGenericLiterals reports whether a callable's body has literals
// that adopt one of its type parameters, which then must be bound at run time.
func (i *Interpreter) callableUsesGenericLiterals(node ast.Node) bool {
	facts := i.runtimeInferenceFactsSnapshot()
	if len(facts) == 0 || node == nil {
		return false
	}
	found := false
	ast.Walk(node, func(n ast.Node) bool {
		if found {
			return false
		}
		switch n.(type) {
		case *ast.IntegerLiteral, *ast.FloatLiteral:
			if _, ok := facts[n].(typechecker.TypeParameterType); ok {
				found = true
			}
		}
		return !found
	})
	return found
}

// literalAdoptsTypeParameter reports a literal whose type is a type parameter
// of the enclosing generic code; constant fast paths must not fold it.
func (ctx *bytecodeLoweringContext) literalAdoptsTypeParameter(literal ast.Node) bool {
	if ctx == nil || literal == nil {
		return false
	}
	_, ok := ctx.inferenceFacts[literal].(typechecker.TypeParameterType)
	return ok
}
