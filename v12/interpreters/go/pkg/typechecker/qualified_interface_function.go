package typechecker

import "strings"

// Namespace references are unbound functions. Their Self binder participates
// in ordinary inference and proof checking without changing source generic arity.
func (c *Checker) qualifiedInterfaceFunction(iface InterfaceType, args []Type, method FunctionType) FunctionType {
	receiver := "$Self"
	if interfaceConstructorArity(iface) > 0 {
		receiver = namespaceConstructorParameter
	}
	safe, _ := interfaceMethodDynamicSafety(method)
	subst := map[string]Type{"Self": TypeParameterType{ParameterName: receiver}}
	if receiver == namespaceConstructorParameter {
		for name := range c.collectSelfPatternConstructorPlaceholders(iface) {
			subst[name] = TypeParameterType{ParameterName: receiver}
		}
	}
	var inferred []GenericParamSpec
	arguments := make([]Type, len(iface.TypeParams))
	for i, parameter := range iface.TypeParams {
		var argument Type = TypeParameterType{ParameterName: namespaceInterfaceParameterPrefix + parameter.Name}
		if i < len(args) && args[i] != nil && !isUnknownType(args[i]) {
			argument = args[i]
		} else {
			inferred = append(inferred, GenericParamSpec{Name: namespaceInterfaceParameterPrefix + parameter.Name})
		}
		subst[parameter.Name] = argument
		arguments[i] = argument
	}
	method = substituteFunctionScope(method, subst)
	method.receiverParam = receiver
	method.receiverConcrete = !safe
	constraint := Type(iface)
	if len(arguments) != 0 {
		constraint = AppliedType{Base: iface, Arguments: arguments}
	}
	method.TypeParams = append(append([]GenericParamSpec(nil), method.TypeParams...), inferred...)
	method.TypeParams = append(append([]GenericParamSpec(nil), method.TypeParams...), GenericParamSpec{Name: receiver, Constraints: []Type{constraint}})
	subject := Type(TypeParameterType{ParameterName: receiver})
	if receiver == namespaceConstructorParameter && len(method.Params) > 0 {
		subject = method.Params[0]
	}
	method.Obligations = append(append([]ConstraintObligation(nil), method.Obligations...), ConstraintObligation{
		Owner: iface.InterfaceName + " receiver", TypeParam: "Self",
		Subject: subject, Constraint: constraint,
	})
	method.Obligations = append(method.Obligations, substituteObligations(obligationsFromSpecs(iface.InterfaceName+" namespace", iface.TypeParams, iface.Where, nil), subst)...)
	return method
}

func sourceCallTypeParameters(fn FunctionType) []GenericParamSpec {
	if fn.receiverParam == "" {
		return fn.TypeParams
	}
	parameters := make([]GenericParamSpec, 0, len(fn.TypeParams))
	for _, parameter := range fn.TypeParams {
		if parameter.Name != fn.receiverParam && !strings.HasPrefix(parameter.Name, namespaceInterfaceParameterPrefix) {
			parameters = append(parameters, parameter)
		}
	}
	return parameters
}

func interfaceSelfReceiver(typ Type) bool {
	switch value := typ.(type) {
	case TypeParameterType:
		return value.ParameterName == "Self"
	case AppliedType:
		return interfaceSelfReceiver(value.Base)
	}
	return false
}

// inferQualifiedInterfaceArguments completes the interface arguments that a
// call such as `Mul.mul(v, 2_i64)` does not mention, here Output, from the
// one implementation for the receiver that agrees with the known ones.
func (c *Checker) inferQualifiedInterfaceArguments(fn FunctionType, subst map[string]Type) {
	receiver := subst[fn.receiverParam]
	if fn.receiverParam == "" || receiver == nil || isUnknownType(receiver) {
		return
	}
	for _, obligation := range fn.Obligations {
		parameter, ok := obligation.Subject.(TypeParameterType)
		if !ok || parameter.ParameterName != fn.receiverParam {
			continue
		}
		iface, declared, ok := interfaceFromType(obligation.Constraint)
		if !ok || len(declared) == 0 {
			continue
		}
		known := make([]Type, len(declared))
		open := false
		for i, argument := range declared {
			known[i] = substituteType(argument, subst)
			if name, ok := argument.(TypeParameterType); ok && (subst[name.ParameterName] == nil || isPendingIntegerLiteral(subst[name.ParameterName])) {
				known[i], open = UnknownType{}, true
			}
		}
		if !open {
			continue
		}
		matches, _ := c.collectImplementationMatches(typeWithoutLiteralMetadata(receiver), iface, known)
		if len(matches) != 1 {
			continue
		}
		for i, argument := range declared {
			if name, ok := argument.(TypeParameterType); ok && isUnknownType(known[i]) && i < len(matches[0].actualArgs) {
				subst[name.ParameterName] = matches[0].actualArgs[i]
			}
		}
	}
}
