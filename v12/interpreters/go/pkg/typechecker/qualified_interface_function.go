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
		if i < len(args) && args[i] != nil {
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
