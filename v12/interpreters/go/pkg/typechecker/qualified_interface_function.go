package typechecker

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Namespace references are unbound functions. Their Self binder participates
// in ordinary inference and proof checking without changing source generic arity.
func (c *Checker) qualifiedInterfaceFunction(iface InterfaceType, args []Type, method FunctionType, aliasVariables ...GenericParamSpec) FunctionType {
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
	inferred := aliasVariables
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
		// What the call left open is Unknown while an implementation is sought.
		bound, undetermined := cloneTypeMap(subst), map[string]bool{}
		for _, parameter := range fn.TypeParams {
			if strings.HasPrefix(parameter.Name, namespaceInterfaceParameterPrefix) &&
				(subst[parameter.Name] == nil || isUnknownType(subst[parameter.Name]) || isPendingIntegerLiteral(subst[parameter.Name])) {
				undetermined[parameter.Name] = true
				bound[parameter.Name] = UnknownType{}
			}
		}
		known := make([]Type, len(declared))
		open := false
		for i, argument := range declared {
			known[i] = substituteType(argument, bound)
			open = open || typeMentionsParameters(argument, undetermined)
		}
		if !open {
			continue
		}
		matches, _ := c.collectImplementationMatches(typeWithoutLiteralMetadata(receiver), iface, known)
		if len(matches) != 1 {
			continue
		}
		for i, argument := range declared {
			if i >= len(matches[0].actualArgs) || !typeMentionsParameters(argument, undetermined) {
				continue
			}
			found := map[string]Type{}
			c.inferTypeArguments(argument, matches[0].actualArgs[i], found, nil, -1)
			for name, typ := range found {
				if undetermined[name] {
					subst[name] = typ
				}
			}
		}
	}
}

// openAliasQualifier reads an alias with parameters used as a qualifier
// (`type FromInt B = Conv i32 B; FromInt.conv(p, 1)`): the parameters are
// inferred like the arguments an interface name leaves open. It returns them
// and the interface arguments the alias writes, or nil for anything else.
func (c *Checker) openAliasQualifier(env *Environment, object ast.Expression) ([]GenericParamSpec, []Type) {
	var typ Type
	switch value := object.(type) {
	case *ast.Identifier:
		typ, _ = env.Lookup(value.Name)
	case *ast.MemberAccessExpression:
		pkg, _ := value.Object.(*ast.Identifier)
		member, _ := value.Member.(*ast.Identifier)
		if pkg != nil && member != nil {
			found, _ := env.Lookup(pkg.Name)
			if exports, ok := found.(PackageType); ok {
				typ = exports.Symbols[member.Name]
			}
		}
	}
	alias, ok := typ.(AliasType)
	if !ok || len(alias.TypeParams) == 0 {
		return nil, nil
	}
	variables := make([]GenericParamSpec, len(alias.TypeParams))
	arguments := make([]Type, len(alias.TypeParams))
	for i, param := range alias.TypeParams {
		variables[i] = GenericParamSpec{Name: namespaceInterfaceParameterPrefix + alias.AliasName + " " + param.Name}
		arguments[i] = TypeParameterType{ParameterName: variables[i].Name}
	}
	target, _ := instantiateAlias(alias, arguments)
	_, args, ok := resolveInterfaceDecl(target, nil)
	if !ok {
		return nil, nil
	}
	return variables, args
}
