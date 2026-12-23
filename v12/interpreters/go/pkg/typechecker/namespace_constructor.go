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

// constructorHoleArguments are the interface arguments that fill the holes of
// a constructor self pattern, the last ones: `impl M K V for Two K` of
// `interface M K V for Two K _` implements it for `Two K V`.
func constructorHoleArguments(iface InterfaceType, args []Type) []Type {
	if arity := interfaceConstructorArity(iface); arity > 0 && len(args) > arity {
		return args[len(args)-arity:]
	}
	return args
}

// A constructor is derived only from an explicit interface self pattern.
// Retain any already-bound prefix of an ordinary nominal application.
func (c *Checker) interfaceSelfConstructor(self Type, arity int) (Type, []Type, bool) {
	if nullable, ok := self.(NullableType); ok && arity == 1 {
		return NullableType{Inner: UnknownType{}}, []Type{nullable.Inner}, true
	}
	info, ok := structInfoFromType(self)
	if union, instance := self.(UnionType); instance {
		info.args = c.unionInstanceArguments(union)
	}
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
	name = strings.TrimPrefix(name, namespaceInterfaceParameterPrefix)
	return name[strings.LastIndexByte(name, ' ')+1:] // an alias's parameter is "Alias Param"
}
