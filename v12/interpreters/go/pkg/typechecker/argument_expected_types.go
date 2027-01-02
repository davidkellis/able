package typechecker

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Argument-position expected types (§7.1.4). A generic call passed as an
// argument is inferred against the enclosing callee's parameter type once
// that type is fully known: after substituting the call's explicit type
// arguments, its receiver's type arguments, and the bindings of earlier
// arguments. Overloaded callees supply an expected type only when every
// arity-compatible candidate has the same parameter type at that position.

// argumentNeedsExpectedType limits the rule to generic call arguments, array
// literals (whose elements upcast to an expected interface element type,
// `total([Sq {..}])` for `total(xs: Array Shape)`) and struct literals (whose
// omitted type arguments the expected type helps infer, §6.1.8); other
// argument forms keep their existing contextual rules (lambdas, literals).
func argumentNeedsExpectedType(arg ast.Expression) bool {
	switch v := arg.(type) {
	case *ast.FunctionCall:
		return v != nil
	case *ast.ArrayLiteral:
		return v != nil
	case *ast.StructLiteral:
		return v != nil
	case *ast.MapLiteral:
		return v != nil
	case *ast.PropagationExpression:
		return argumentNeedsExpectedType(v.Expression)
	case *ast.UnwrapExpression:
		return argumentNeedsExpectedType(v.Expression)
	case *ast.OrElseExpression, *ast.MatchExpression, *ast.BlockExpression,
		*ast.RescueExpression, *ast.EnsureExpression:
		return true
	case *ast.IfExpression:
		return v != nil && v.ElseBody != nil
	case *ast.MemberAccessExpression:
		return OpenReceiver(v.Object)
	}
	return false
}

func (c *Checker) argumentExpectedType(callee Type, call *ast.FunctionCall, index int, prior []Type, outer Type) Type {
	switch fn := callee.(type) {
	case FunctionType:
		return c.functionArgumentExpectedType(fn, call, index, prior, outer)
	case FunctionOverloadType:
		var agreed Type
		for _, overload := range fn.Overloads {
			if !overloadArityAccepts(overload, len(call.Arguments)) {
				continue
			}
			expected := c.functionArgumentExpectedType(overload, call, index, prior, nil)
			if expected == nil {
				return nil
			}
			if agreed == nil {
				agreed = expected
			} else if !typesEquivalentForSignature(agreed, expected) {
				return nil
			}
		}
		return agreed
	default:
		return nil
	}
}

// arityEligibleCallee drops the overloads that a call's argument and explicit
// type argument counts rule out (§7.7 step 2). A single one left is called like
// a function that is not overloaded, so its parameters type the arguments.
func arityEligibleCallee(callee FunctionOverloadType, call *ast.FunctionCall) Type {
	var eligible []FunctionType
	for _, overload := range callee.Overloads {
		if len(call.TypeArguments) > 0 && len(sourceCallTypeParameters(overload)) != len(call.TypeArguments) {
			continue
		}
		if overloadArityAccepts(overload, len(call.Arguments)) {
			eligible = append(eligible, overload)
		}
	}
	if fitting := literalEligible(eligible, call); len(fitting) != 0 {
		eligible = fitting
	}
	switch len(eligible) {
	case 0:
		return callee // a partial application, or no match
	case 1:
		return eligible[0]
	}
	return FunctionOverloadType{Overloads: eligible}
}

// arrayLiteralTypes are the types that are no union and take an array literal.
var arrayLiteralTypes = []string{"Array", "Iterator", "Map"}

// literalEligible drops the overloads whose parameter is a type that the form
// of an argument rules out: an array literal is no struct but Array.
func literalEligible(overloads []FunctionType, call *ast.FunctionCall) []FunctionType {
	var fitting []FunctionType
	for _, overload := range overloads {
		fits := true
		for i, arg := range call.Arguments {
			if _, array := arg.(*ast.ArrayLiteral); array && i < len(overload.Params) {
				info, isStruct := structInfoFromType(overload.Params[i])
				fits = fits && (!isStruct || info.isUnion || info.isNullable || slices.Contains(arrayLiteralTypes, info.name))
			}
		}
		if fits {
			fitting = append(fitting, overload)
		}
	}
	return fitting
}

func isLambda(arg ast.Expression) bool {
	lambda, ok := arg.(*ast.LambdaExpression)
	return ok && lambda != nil
}

func overloadArityAccepts(fn FunctionType, args int) bool {
	params := len(fn.Params)
	if params == args {
		return true
	}
	return params-1 == args && hasOptionalLastParam(fn.Params)
}

func (c *Checker) functionArgumentExpectedType(fn FunctionType, call *ast.FunctionCall, index int, prior []Type, outer Type) Type {
	if isUnknownFunctionSignature(fn) || index >= len(fn.Params) {
		return nil
	}
	param := fn.Params[index]
	if param == nil || isUnknownType(param) {
		return nil
	}
	names := make(map[string]bool, len(fn.TypeParams))
	for _, spec := range fn.TypeParams {
		if spec.Name != "" {
			names[spec.Name] = true
		}
	}
	if len(names) == 0 {
		if typeMentionsUnknown(param) {
			return nil
		}
		return param
	}
	subst := make(map[string]Type)
	sourceParams := sourceCallTypeParameters(fn)
	if call != nil {
		for i, typeArg := range call.TypeArguments {
			if i >= len(sourceParams) || typeArg == nil || sourceParams[i].Name == "" {
				continue
			}
			if resolved := c.resolveCallTypeArgument(typeArg, sourceParams[i].Places); resolved != nil {
				subst[sourceParams[i].Name] = resolved
			}
		}
	}
	for _, receiver := range fn.boundReceivers {
		_ = c.inferTypeArguments(receiver.parameter, receiver.value, subst, nil, -1)
	}
	for i := 0; i < index && i < len(prior) && i < len(fn.Params); i++ {
		if prior[i] == nil || isUnknownType(prior[i]) || c.openCollectionArgument(call, i) != nil {
			continue
		}
		_ = c.inferTypeArguments(fn.Params[i], prior[i], subst, nil, i)
	}
	for name, bound := range subst {
		if bound == nil || isUnknownType(bound) || isPendingIntegerLiteral(bound) {
			delete(subst, name)
		}
	}
	expected := substituteType(param, subst)
	if typeMentionsParameters(expected, names) && outer != nil && !typeMentionsUnknown(outer) {
		// What the arguments leave open, the call's own expected type may give:
		// so it reaches the 1 in `b: Box u8 := same(box(1))`.
		c.bindExpectedReturn(fn, call, subst, outer)
		expected = substituteType(param, subst)
	}
	if typeMentionsParameters(expected, names) || typeMentionsUnknown(expected) {
		return nil
	}
	return expected
}

// typeMentionsParameters reports whether t still refers to one of the named
// type parameters, or to any with anyParameter among the names.
func typeMentionsParameters(t Type, names map[string]bool) bool {
	switch v := t.(type) {
	case TypeParameterType:
		return names[v.ParameterName] || names[anyParameter]
	case AppliedType:
		if typeMentionsParameters(v.Base, names) {
			return true
		}
		for _, arg := range v.Arguments {
			if typeMentionsParameters(arg, names) {
				return true
			}
		}
	case NullableType:
		return typeMentionsParameters(v.Inner, names)
	case UnionType:
		for _, arg := range v.arguments {
			if typeMentionsParameters(arg, names) {
				return true
			}
		}
	case UnionLiteralType:
		for _, member := range v.Members {
			if typeMentionsParameters(member, names) {
				return true
			}
		}
	case FunctionType:
		for _, param := range v.Params {
			if typeMentionsParameters(param, names) {
				return true
			}
		}
		return typeMentionsParameters(v.Return, names)
	case ArrayType:
		return typeMentionsParameters(v.Element, names)
	case IteratorType:
		return typeMentionsParameters(v.Element, names)
	case RangeType:
		return typeMentionsParameters(v.Element, names)
	case MapType:
		return typeMentionsParameters(v.Key, names) || typeMentionsParameters(v.Value, names)
	case FutureType:
		return typeMentionsParameters(v.Result, names)
	case StructInstanceType:
		for _, arg := range v.TypeArgs {
			if typeMentionsParameters(arg, names) {
				return true
			}
		}
	}
	return false
}

const anyParameter = "*"

func typeMentionsUnknown(t Type) bool {
	switch v := t.(type) {
	case nil:
		return true
	case UnknownType:
		return true
	case AppliedType:
		if typeMentionsUnknown(v.Base) {
			return true
		}
		for _, arg := range v.Arguments {
			if typeMentionsUnknown(arg) {
				return true
			}
		}
	case NullableType:
		return typeMentionsUnknown(v.Inner)
	case UnionLiteralType:
		for _, member := range v.Members {
			if typeMentionsUnknown(member) {
				return true
			}
		}
	case ArrayType:
		return typeMentionsUnknown(v.Element)
	}
	return false
}

func (c *Checker) callArgumentExpectedType(callee Type, call *ast.FunctionCall, index int, prior []Type, arg ast.Expression, outer Type) Type {
	if !argumentNeedsExpectedType(arg) {
		return nil
	}
	expected := c.argumentExpectedType(callee, call, index, prior, outer)
	switch arg.(type) {
	case *ast.IfExpression, *ast.MatchExpression, *ast.BlockExpression, *ast.RescueExpression, *ast.EnsureExpression:
		// The call itself makes the interface value, so that its `using` counts.
		if holdsInterface(expected) {
			return nil
		}
	}
	return expected
}

func holdsInterface(t Type) bool {
	switch v := t.(type) {
	case NullableType:
		return holdsInterface(v.Inner)
	case UnionLiteralType:
		return slices.ContainsFunc(v.Members, holdsInterface)
	}
	return isInterfaceLikeType(t)
}

// overloadedFunctionArgument is a bare name of an overloaded function passed
// as an argument (`call(1, pick)`): the parameter's function type selects the
// declaration, as in any callable context.
func overloadedFunctionArgument(env *Environment, arg ast.Expression) bool {
	ident, ok := arg.(*ast.Identifier)
	if !ok || ident == nil || env == nil {
		return false
	}
	typ, ok := env.Lookup(ident.Name)
	if !ok {
		return false
	}
	_, overloaded := typ.(FunctionOverloadType)
	return overloaded
}
