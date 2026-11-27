package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func minArgsForOverloads(overloads []*runtime.FunctionValue) int {
	min := -1
	for _, fn := range overloads {
		if fn == nil {
			continue
		}
		req := minArgsForFunctionValue(fn)
		if req < 0 {
			continue
		}
		if min < 0 || req < min {
			min = req
		}
	}
	if min < 0 {
		return 0
	}
	return min
}

func minArgsForFunctionValue(fn *runtime.FunctionValue) int {
	if fn == nil || fn.Declaration == nil {
		return 0
	}
	switch decl := fn.Declaration.(type) {
	case *ast.FunctionDefinition:
		paramCount := len(decl.Params)
		expected := paramCount
		if decl.IsMethodShorthand {
			expected++
		}
		if paramCount > 0 && isNullableParam(decl.Params[paramCount-1]) {
			expected--
		}
		if expected < 0 {
			return 0
		}
		return expected
	case *ast.LambdaExpression:
		paramCount := len(decl.Params)
		if paramCount > 0 && isNullableParam(decl.Params[paramCount-1]) {
			paramCount--
		}
		if paramCount < 0 {
			return 0
		}
		return paramCount
	default:
		return 0
	}
}

func overloadName(call *ast.FunctionCall) string {
	if call == nil {
		return "(function)"
	}
	switch cal := call.Callee.(type) {
	case *ast.Identifier:
		return cal.Name
	case *ast.MemberAccessExpression:
		if id, ok := cal.Member.(*ast.Identifier); ok {
			return id.Name
		}
	}
	return "(function)"
}

func parameterSpecificity(typeExpr ast.TypeExpression, generics map[string]struct{}) int {
	switch t := typeExpr.(type) {
	case *ast.WildcardTypeExpression:
		return 0
	case *ast.SimpleTypeExpression:
		if t.Name == nil {
			return 0
		}
		if _, ok := generics[t.Name.Name]; ok {
			return 1
		}
		return 3
	case *ast.NullableTypeExpression:
		return 1 + parameterSpecificity(t.InnerType, generics)
	case *ast.GenericTypeExpression:
		score := 2 + parameterSpecificity(t.Base, generics)
		for _, arg := range t.Arguments {
			score += parameterSpecificity(arg, generics)
		}
		return score
	case *ast.FunctionTypeExpression, *ast.UnionTypeExpression:
		return 2
	default:
		return 1
	}
}

func functionGenericNameSet(fn *runtime.FunctionValue, decl *ast.FunctionDefinition) map[string]struct{} {
	if fn != nil {
		return fn.GenericNameSet(decl)
	}
	if decl == nil {
		return nil
	}
	names := make(map[string]struct{}, len(decl.GenericParams))
	for _, gp := range decl.GenericParams {
		if gp == nil || gp.Name == nil {
			continue
		}
		names[gp.Name.Name] = struct{}{}
	}
	if len(names) == 0 {
		return nil
	}
	return names
}

func arityMatchesRuntime(expected, actual int, optionalLast bool) bool {
	return actual == expected || (optionalLast && actual == expected-1)
}

func isNullableParam(param *ast.FunctionParameter) bool {
	if param == nil {
		return false
	}
	if param.ParamType == nil {
		return false
	}
	_, ok := param.ParamType.(*ast.NullableTypeExpression)
	return ok
}

func paramUsesGeneric(typeExpr ast.TypeExpression, generics map[string]struct{}) bool {
	return typeExprUsesGeneric(typeExpr, generics)
}

func typeExprUsesGeneric(typeExpr ast.TypeExpression, generics map[string]struct{}) bool {
	if typeExpr == nil || len(generics) == 0 {
		return false
	}
	switch t := typeExpr.(type) {
	case *ast.SimpleTypeExpression:
		if t == nil || t.Name == nil {
			return false
		}
		_, ok := generics[t.Name.Name]
		return ok
	case *ast.GenericTypeExpression:
		if typeExprUsesGeneric(t.Base, generics) {
			return true
		}
		for _, arg := range t.Arguments {
			if typeExprUsesGeneric(arg, generics) {
				return true
			}
		}
		return false
	case *ast.NullableTypeExpression:
		return typeExprUsesGeneric(t.InnerType, generics)
	case *ast.ResultTypeExpression:
		return typeExprUsesGeneric(t.InnerType, generics)
	case *ast.UnionTypeExpression:
		for _, member := range t.Members {
			if typeExprUsesGeneric(member, generics) {
				return true
			}
		}
		return false
	case *ast.FunctionTypeExpression:
		for _, param := range t.ParamTypes {
			if typeExprUsesGeneric(param, generics) {
				return true
			}
		}
		return typeExprUsesGeneric(t.ReturnType, generics)
	default:
		return false
	}
}

func describeRuntimeValue(val runtime.Value) string {
	if kind, _, ok := bytecodeRawIntegerValueInfo(val); ok {
		return string(kind)
	}
	if _, kind, ok := bytecodeDirectRawFloatValue(val); ok {
		return string(kind)
	}
	switch v := val.(type) {
	case runtime.StringValue:
		return "String"
	case runtime.BoolValue:
		return "bool"
	case runtime.CharValue:
		return "char"
	case runtime.IntegerValue:
		return string(v.TypeSuffix)
	case *runtime.IntegerValue:
		if v == nil {
			return "nil"
		}
		return string(v.TypeSuffix)
	case runtime.FloatValue:
		return string(v.TypeSuffix)
	case *runtime.HostHandleValue:
		if v == nil {
			return "nil"
		}
		if v.HandleType != "" {
			return v.HandleType
		}
		return "host_handle"
	case *runtime.StructInstanceValue:
		if v == nil {
			return "nil"
		}
		if name := structTypeName(v); name != "" {
			return name
		}
		return "struct_instance"
	case runtime.NilValue:
		return "nil"
	}
	if val == nil {
		return "<nil>"
	}
	return val.Kind().String()
}

func prependReceiverCallArgs(receiver runtime.Value, args []runtime.Value, argsMutable bool) []runtime.Value {
	if argsMutable && cap(args) > len(args) {
		prevLen := len(args)
		args = args[:prevLen+1]
		copy(args[1:], args[:prevLen])
		args[0] = receiver
		return args
	}
	merged := make([]runtime.Value, len(args)+1)
	merged[0] = receiver
	copy(merged[1:], args)
	return merged
}

func (i *Interpreter) callResolvedFunctionValue(fn *runtime.FunctionValue, partialTarget runtime.Value, evalArgs []runtime.Value, env *runtime.Environment, call *ast.FunctionCall, argsMutable bool) (runtime.Value, error) {
	if fn == nil {
		return nil, fmt.Errorf("function is nil")
	}
	if partialTarget == nil {
		partialTarget = fn
	}
	minRequired := minArgsForFunctionValue(fn)
	if len(evalArgs) < minRequired {
		return makePartialFunctionValue(partialTarget, evalArgs, call), nil
	}
	if fn.TypeQualified {
		if mismatchErr := i.reportOverloadMismatch(fn, evalArgs, call); mismatchErr != nil {
			return nil, mismatchErr
		}
	}
	result, err := i.invokeFunction(fn, evalArgs, env, call, argsMutable)
	if err != nil {
		if _, raised := err.(raiseSignal); raised {
			return nil, err
		}
		if mismatchErr := i.reportOverloadMismatch(fn, evalArgs, call); mismatchErr != nil {
			return nil, mismatchErr
		}
		return nil, err
	}
	return result, nil
}

func (i *Interpreter) acquireNativeCallContext(env *runtime.Environment, state any) *runtime.NativeCallContext {
	if i == nil {
		return &runtime.NativeCallContext{Env: env, State: state}
	}
	raw := i.nativeCallContextPool.Get()
	ctx, _ := raw.(*runtime.NativeCallContext)
	if ctx == nil {
		ctx = &runtime.NativeCallContext{}
	}
	ctx.Env = env
	ctx.State = state
	return ctx
}

func (i *Interpreter) releaseNativeCallContext(ctx *runtime.NativeCallContext) {
	if i == nil || ctx == nil {
		return
	}
	ctx.Env = nil
	ctx.State = nil
	i.nativeCallContextPool.Put(ctx)
}

func (i *Interpreter) acquireNativeBorrowCallArgScratch() *nativeBorrowCallArgScratch {
	if i == nil {
		return &nativeBorrowCallArgScratch{}
	}
	raw := i.nativeBorrowCallArgScratchPool.Get()
	scratch, _ := raw.(*nativeBorrowCallArgScratch)
	if scratch == nil {
		scratch = &nativeBorrowCallArgScratch{}
	}
	return scratch
}

func (i *Interpreter) releaseNativeBorrowCallArgScratch(scratch *nativeBorrowCallArgScratch) {
	if scratch == nil {
		return
	}
	scratch.reset()
	if i == nil {
		return
	}
	i.nativeBorrowCallArgScratchPool.Put(scratch)
}

func (i *Interpreter) invokeNativeFunctionValue(native runtime.NativeFunctionValue, env *runtime.Environment, state any, args []runtime.Value) (runtime.Value, error) {
	if native.SkipContext {
		return native.Impl(nil, args)
	}
	ctx := i.acquireNativeCallContext(env, state)
	result, err := native.Impl(ctx, args)
	i.releaseNativeCallContext(ctx)
	return result, err
}
