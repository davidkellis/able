package interpreter

import (
	"math"
	"math/big"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Literal provenance stays private to call preparation. A dynamic parameter can
// supply its carrier after every argument's effects have run in the caller.
type spawnIntegerArgument struct {
	number         *big.Int
	negativeZero   bool
	checkedCarrier string
}

func (*spawnIntegerArgument) Kind() runtime.Kind { return runtime.KindInteger }

func spawnIntegerSyntax(expression ast.Expression) *big.Int {
	if block, ok := expression.(*ast.BlockExpression); ok {
		if len(block.Body) == 0 {
			return nil
		}
		last, _ := block.Body[len(block.Body)-1].(ast.Expression)
		return spawnIntegerSyntax(last)
	}
	negative := false
	if unary, ok := expression.(*ast.UnaryExpression); ok && unary.Operator == "-" {
		expression, negative = unary.Operand, true
	}
	literal, ok := expression.(*ast.IntegerLiteral)
	if !ok || literal.IntegerType != nil || literal.Value == nil {
		return nil
	}
	number := new(big.Int).Set(literal.Value)
	if negative {
		number.Neg(number)
	}
	return number
}

func (i *Interpreter) evaluateSpawnArgument(expression ast.Expression, env *runtime.Environment) (runtime.Value, error) {
	number := spawnIntegerSyntax(expression)
	if number == nil || !i.spawnIntegerNeedsPreparation(expression) {
		return i.evaluateExpression(expression, env)
	}
	if block, ok := expression.(*ast.BlockExpression); ok {
		return i.evaluateBlockWithTail(block, env, func(last ast.Statement, scope *runtime.Environment) (runtime.Value, error) {
			return i.evaluateSpawnArgument(last.(ast.Expression), scope)
		})
	}
	return i.spawnIntegerValue(expression, number), nil
}

func emitSpawnArgument(ctx *bytecodeLoweringContext, i *Interpreter, expression ast.Expression) error {
	number := spawnIntegerSyntax(expression)
	if number == nil || !i.spawnIntegerNeedsPreparation(expression) {
		return emitExpression(ctx, i, expression)
	}
	if block, ok := expression.(*ast.BlockExpression); ok {
		return emitBlockWithTail(ctx, i, block, true, func(last ast.Statement) error {
			return emitSpawnArgument(ctx, i, last.(ast.Expression))
		})
	}
	ctx.emit(bytecodeInstruction{op: bytecodeOpConst, value: i.spawnIntegerValue(expression, number)})
	return nil
}

func (i *Interpreter) spawnIntegerNeedsPreparation(expression ast.Expression) bool {
	if block, ok := expression.(*ast.BlockExpression); ok {
		return i.spawnIntegerNeedsPreparation(block.Body[len(block.Body)-1].(ast.Expression))
	}
	if unary, ok := expression.(*ast.UnaryExpression); ok {
		expression = unary.Operand
	}
	literal := expression.(*ast.IntegerLiteral)
	if _, contextual, err := i.contextualNumericLiteralValue(literal); contextual {
		return err != nil
	}
	info, _ := getIntegerInfo(runtime.IntegerI32)
	return ensureFitsInteger(info, literal.Value) != nil
}

func (i *Interpreter) spawnIntegerValue(expression ast.Expression, number *big.Int) *spawnIntegerArgument {
	unary, negative := expression.(*ast.UnaryExpression)
	if negative {
		expression = unary.Operand
	}
	literal := expression.(*ast.IntegerLiteral)
	return &spawnIntegerArgument{number: number, negativeZero: negative && number.Sign() == 0,
		checkedCarrier: i.contextualNumericLiteralCarrier(literal)}
}

// Inference sees the literal's default integer candidate. The provisional
// carrier never reaches a body; preparation validates it against the selected
// parameter (or i32 when there is no numeric parameter context).
func spawnInferenceArguments(arguments []runtime.Value) []runtime.Value {
	var copy []runtime.Value
	for index, argument := range arguments {
		if literal, ok := argument.(*spawnIntegerArgument); ok {
			if copy == nil {
				copy = append([]runtime.Value(nil), arguments...)
			}
			copy[index] = runtime.NewBigIntValue(literal.number, runtime.IntegerI32)
		}
	}
	if copy != nil {
		return copy
	}
	return arguments
}

func materializeSpawnInteger(argument runtime.Value, typ ast.TypeExpression) (runtime.Value, error) {
	literal, ok := argument.(*spawnIntegerArgument)
	if !ok {
		return argument, nil
	}
	name := spawnNumericUnionCarrier(typ)
	if name == "" {
		name = literal.checkedCarrier
	}
	if name == "" {
		name = string(runtime.IntegerI32)
	}
	if name == "f32" || name == "f64" {
		number := bigIntToFloat(literal.number)
		if literal.negativeZero {
			number = math.Copysign(0, -1)
		}
		return runtime.FloatValue{Val: normalizeFloat(runtime.FloatType(name), number), TypeSuffix: runtime.FloatType(name)}, nil
	}
	kind := runtime.IntegerType(name)
	info, err := getIntegerInfo(kind)
	if err != nil {
		return nil, err
	}
	if err := ensureFitsInteger(info, literal.number); err != nil {
		return nil, err
	}
	return runtime.NewBigIntValue(literal.number, kind), nil
}

// Like checked literal context, a closed union with one integer carrier can
// supply that carrier. Open interfaces and multiple integer alternatives do
// not choose one. Shorthand spellings have the same members as explicit unions.
func spawnNumericUnionCarrier(typ ast.TypeExpression) string {
	integers, floats := map[string]bool{}, map[string]bool{}
	closed := true
	var visit func(ast.TypeExpression)
	visit = func(typ ast.TypeExpression) {
		switch value := typ.(type) {
		case *ast.NullableTypeExpression:
			visit(value.InnerType)
		case *ast.ResultTypeExpression:
			visit(value.InnerType)
		case *ast.UnionTypeExpression:
			for _, member := range value.Members {
				visit(member)
			}
		case *ast.SimpleTypeExpression:
			if value.Name == nil {
				closed = false
				return
			}
			name := normalizeKernelAliasName(value.Name.Name)
			if _, known := lookupIntegerInfo(runtime.IntegerType(name)); known {
				integers[name] = true
			} else if name == "f32" || name == "f64" {
				floats[name] = true
			} else if name != "Error" && name != "nil" && name != "void" && name != "bool" && name != "char" && name != "String" {
				closed = false
			}
		default:
			closed = false
		}
	}
	visit(typ)
	if !closed || len(integers) > 1 || len(integers) == 0 && len(floats) != 1 {
		return ""
	}
	for name := range integers {
		return name
	}
	for name := range floats {
		return name
	}
	return ""
}
