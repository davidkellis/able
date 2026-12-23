package graal

import "able/interpreter-go/pkg/ast"

// openArgument is one argument of an interface that a qualifier names without
// applying it fully. An alias may fix some of them (`type FromInt B = Conv i32
// B`, `type FromInt = Conv i32`, `type ToText = Conv _ String`) and use a
// parameter more than once; the receiver's implementation supplies the rest.
type openArgument struct {
	typ  valType            // a fixed argument
	expr ast.TypeExpression // one that applies a constructor to alias parameters
	home *pkgScope          // where expr's names resolve
	vars map[string]*openArgument
}

// openInterfaceNamed finds an interface used as a qualifier without all of
// its arguments. The result of a fixing alias is a copy that records them.
func openInterfaceNamed(name string, ifaces map[string]*ifaceLayout, structs map[string]*structLayout) *ifaceLayout {
	defer currentTypes().activate()
	return openInterface(name, nil, ifaces, structs, 16)
}

func openInterface(name string, arguments []*openArgument, ifaces map[string]*ifaceLayout, structs map[string]*structLayout, depth int) *ifaceLayout {
	if iface := ifaceNamed(name, ifaces, structs); iface != nil {
		if len(arguments) == 0 || len(arguments) > len(iface.typeParams) {
			return iface
		}
		applied := *iface
		applied.openArguments = arguments
		return &applied
	}
	params, target, home := []string(nil), typeAliases[name], aliasHomes[name]
	if template := aliasTemplates[name]; template != nil {
		params, target, home = template.params, template.target, template.home
	}
	if target == nil || depth == 0 || len(arguments) > len(params) {
		return nil
	}
	if home != nil {
		home.types.activate()
		ifaces, structs = home.ifaces, home.structs
	}
	vars := map[string]*openArgument{}
	for i, param := range params {
		vars[param] = &openArgument{}
		if i < len(arguments) {
			vars[param] = arguments[i]
		}
	}
	var passed []*openArgument
	if applied, ok := target.(*ast.GenericTypeExpression); ok {
		target = applied.Base
		for _, argument := range applied.Arguments {
			open := openAliasArgument(argument, vars, home, ifaces, structs)
			if open == nil {
				return nil
			}
			passed = append(passed, open)
		}
	}
	base, ok := typeNameOf(target)
	if !ok {
		return nil
	}
	return openInterface(base, passed, ifaces, structs, depth-1)
}

func openAliasArgument(argument ast.TypeExpression, vars map[string]*openArgument, home *pkgScope, ifaces map[string]*ifaceLayout, structs map[string]*structLayout) *openArgument {
	if constructorHole(argument) {
		return &openArgument{}
	}
	if name, ok := typeNameOf(argument); ok && vars[name] != nil {
		return vars[name]
	}
	for name := range vars {
		if typeMentions(argument, name) {
			return &openArgument{expr: argument, home: home, vars: vars}
		}
	}
	typ, err := resolveTypeEnv(argument, structs, ifaces, nil)
	if err != nil {
		return nil
	}
	return &openArgument{typ: typ}
}

// matchOpenArguments reports whether an application agrees with the
// arguments a qualifier fixes.
func matchOpenArguments(arguments []*openArgument, iface *ifaceLayout) bool {
	if len(arguments) == 0 {
		return true
	}
	if iface == nil || len(iface.args) < len(arguments) {
		return false
	}
	chosen := map[*openArgument]valType{}
	for i, argument := range arguments {
		if !argument.matches(iface.args[i], chosen) {
			return false
		}
	}
	return true
}

func (argument *openArgument) matches(actual valType, chosen map[*openArgument]valType) bool {
	if argument.expr != nil {
		params, bound := map[string]bool{}, map[string]valType{}
		for name := range argument.vars {
			params[name] = true
		}
		structs, ifaces := allStructs, allIfaces
		if argument.home != nil {
			defer currentTypes().activate()
			argument.home.types.activate()
			structs, ifaces = argument.home.structs, argument.home.ifaces
		}
		if bindTypeExpr(argument.expr, actual, bound, params, structs, ifaces, nil) != nil {
			return false
		}
		for name, typ := range bound {
			if params[name] && !argument.vars[name].matches(typ, chosen) {
				return false
			}
		}
		return true
	}
	if argument.typ.kind != kindVoid || argument.typ.class != "" {
		return argument.typ.same(actual)
	}
	if known, ok := chosen[argument]; ok {
		return known.same(actual)
	}
	chosen[argument] = actual
	return true
}
