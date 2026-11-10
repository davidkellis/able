package typechecker

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

const namespaceConstructorParameter = "$SelfConstructor"
const appliedSelfConstructorSubstitution = "$AppliedSelfConstructor"
const namespaceInterfaceParameterPrefix = "$Interface."

func interfaceConstructorArity(iface InterfaceType) int {
	pattern, ok := iface.SelfTypePattern.(*ast.GenericTypeExpression)
	if !ok {
		return 0
	}
	arity := 0
	for _, argument := range pattern.Arguments {
		_, hole := argument.(*ast.WildcardTypeExpression)
		if simple, ok := argument.(*ast.SimpleTypeExpression); ok && identifierName(simple.Name) == "_" {
			hole = true
		}
		if hole {
			arity++
		} else if arity != 0 {
			return 0
		}
	}
	return arity
}

// A constructor is derived only from an explicit interface self pattern.
// Retain any already-bound prefix of an ordinary nominal application.
func (c *Checker) interfaceSelfConstructor(self Type, arity int) (Type, []Type, bool) {
	info, ok := structInfoFromType(self)
	if !ok || arity == 0 || len(info.args) < arity {
		return nil, nil, false
	}
	constructor := c.selfTypeConstructor(self)
	prefix := len(info.args) - arity
	if prefix > 0 {
		constructor = AppliedType{Base: constructor, Arguments: append([]Type(nil), info.args[:prefix]...)}
	}
	return constructor, info.args[prefix:], true
}

func (c *Checker) interfaceConstructorReceiver(iface InterfaceType, parameter Type) bool {
	applied, ok := parameter.(AppliedType)
	if !ok || interfaceConstructorArity(iface) == 0 {
		return false
	}
	base, ok := applied.Base.(TypeParameterType)
	if !ok {
		return false
	}
	_, found := c.collectSelfPatternConstructorPlaceholders(iface)[base.ParameterName]
	return found
}

func namespaceParameterLabel(name string) string {
	if name == "$Self" || name == namespaceConstructorParameter {
		return "Self"
	}
	return strings.TrimPrefix(name, namespaceInterfaceParameterPrefix)
}
