package typechecker

import "able/interpreter-go/pkg/ast"

// Method calls as later uses (spec §5.1.2): `xs.push(3)` gives xs the type
// under which the method's declaration takes the arguments.

// receiverSignature is a method as declared: its owner's type parameters, the
// receiver type they form, and the parameters after self.
type receiverSignature struct {
	owner  []GenericParamSpec
	target Type
	params []Type
	result Type
}

// narrowLocalFromMethodCall narrows a pending receiver from a call's arguments
// and expected result. again reports that the call must be checked once more:
// a callback was checked before its parameter types were known, or the receiver
// had another type, from unsuffixed numbers alone.
func (c *Checker) narrowLocalFromMethodCall(env *Environment, member *ast.MemberAccessExpression, args []ast.Expression, argTypes []Type, expectedReturn Type) (again bool) {
	if member == nil {
		return false
	}
	place := c.openPlaceOf(env, member.Object)
	if place == nil {
		return false
	}
	before := place.current
	selection, ok := c.methodSelections[member]
	if !ok {
		return false
	}
	signature, ok := c.methodSetSignature(selection)
	if !ok {
		signature, ok = c.implementationSignature(selection, member)
	}
	if !ok || len(signature.owner) == 0 {
		return false
	}
	c.pushConstraintScope(signature.owner, nil)
	defer c.popConstraintScope()
	subst, weak := c.solveReceiverParameters(signature.params, signature.result, args, argTypes, expectedReturn)
	found := 0
	for _, param := range signature.owner {
		if bound, ok := subst[param.Name]; !ok || bound == nil || typeMentionsUnknown(bound) {
			subst[param.Name] = UnknownType{}
		} else {
			found++
		}
	}
	if found == 0 || found < len(signature.owner) && place.pending.weak != nil {
		return false
	}
	narrowed := c.keepKnown(substituteType(signature.target, subst), before)
	if !c.narrowPlace(place, narrowed, weak) {
		return false
	}
	if !c.typeUndetermined(before) && !sameBindingType(before, narrowed) {
		return true
	}
	for i, typ := range argTypes {
		if fn, ok := typ.(FunctionType); ok && isLambda(args[i]) && typeMentionsUnknown(fn) {
			return true
		}
	}
	return false
}

// methodSetSignature is the signature of a method of a `methods` block.
func (c *Checker) methodSetSignature(selection MethodSelection) (receiverSignature, bool) {
	block, method := selection.MethodSet, selection.Function
	if block == nil || method == nil {
		return receiverSignature{}, false
	}
	target, ok := block.TargetType.(*ast.GenericTypeExpression)
	if !ok {
		return receiverSignature{}, false
	}
	var signature receiverSignature
	for _, param := range block.GenericParams {
		if param != nil && param.Name != nil {
			signature.owner = append(signature.owner, GenericParamSpec{Name: param.Name.Name})
		}
	}
	if len(signature.owner) == 0 {
		for _, arg := range target.Arguments {
			if simple, ok := arg.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
				signature.owner = append(signature.owner, GenericParamSpec{Name: simple.Name.Name})
			}
		}
	}
	c.pushConstraintScope(signature.owner, nil)
	defer c.popConstraintScope()
	params := method.Params
	if !method.IsMethodShorthand && len(params) > 0 {
		params = params[1:]
	}
	for _, param := range params {
		var typ Type
		if param != nil && param.ParamType != nil {
			typ = c.resolveForeignType(param.ParamType)
		}
		signature.params = append(signature.params, typ)
	}
	if method.ReturnType != nil {
		signature.result = c.resolveForeignType(method.ReturnType)
	}
	signature.target = c.resolveForeignType(block.TargetType)
	return signature, true
}

// implementationSignature is the signature of a method that an implementation
// has, written there or taken from the interface's default.
func (c *Checker) implementationSignature(selection MethodSelection, member *ast.MemberAccessExpression) (receiverSignature, bool) {
	name, ok := member.Member.(*ast.Identifier)
	spec := selection.spec
	if !ok || spec == nil || selection.InterfaceArguments {
		return receiverSignature{}, false
	}
	method, written := spec.Methods[name.Name]
	if !written {
		iface := spec.Interface
		if iface.InterfaceName == "" {
			iface = c.interfaceFromName(spec.InterfaceName).iface
		}
		scope := map[string]Type{"Self": spec.Target}
		bindInterfaceParams(scope, iface, spec.InterfaceArgs)
		if method, ok = iface.Methods[name.Name]; !ok {
			return receiverSignature{}, false
		}
		method = substituteFunctionScope(method, scope)
	}
	if shouldBindSelfParam(method, spec.Target) {
		method = bindMethodType(method)
	}
	return receiverSignature{owner: spec.TypeParams, target: spec.Target, params: method.Params, result: method.Return}, true
}

// solveReceiverParameters solves the type parameters in scope from a call's
// arguments and expected result. weak reports that only untyped integer
// literals determined one of them.
func (c *Checker) solveReceiverParameters(params []Type, result Type, args []ast.Expression, argTypes []Type, expectedReturn Type) (subst map[string]Type, weak bool) {
	subst = map[string]Type{}
	for _, strongPass := range []bool{true, false} {
		for i, argType := range argTypes {
			if i >= len(params) || params[i] == nil || argType == nil {
				continue
			}
			param := params[i]
			var value ast.Expression
			if i < len(args) {
				value = args[i]
			}
			if lambda, ok := value.(*ast.LambdaExpression); ok {
				// `update(key) { n => (n or { 0 }) + 1 }`: the result tells the
				// type even where the parameters still need it.
				callback, isCallback := normalizeSpecialType(param).(FunctionType)
				if fn, ok := argType.(FunctionType); ok && isCallback && (typeMentionsUnknown(fn) || UntypedNumericExpression(lambda.Body)) {
					param, argType, value = callback.Return, fn.Return, lambda.Body
				}
			}
			if param == nil || argType == nil || c.typeUndetermined(argType) {
				continue
			}
			// An argument built only from unsuffixed integer literals
			// determines a type argument with its default, i32.
			_, literal := argType.(IntegerType)
			literal = literal && value != nil && UntypedNumericExpression(value)
			if literal == strongPass {
				continue
			}
			before := len(subst)
			if literal {
				argType = IntegerType{Suffix: "i32"}
			}
			_ = c.inferTypeArguments(param, argType, subst, nil, i)
			if literal && len(subst) > before {
				weak = true
			}
		}
	}
	if expectedReturn != nil && result != nil && !c.typeUndetermined(expectedReturn) {
		_ = c.inferTypeArguments(result, expectedReturn, subst, nil, len(argTypes))
	}
	return subst, weak
}
