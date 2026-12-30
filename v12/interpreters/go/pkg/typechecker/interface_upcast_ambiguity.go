package typechecker

import (
	"fmt"
	"strings"
)

func isAmbiguousImplementationDetail(detail string) bool {
	return strings.HasPrefix(strings.TrimSpace(detail), "ambiguous implementations of ")
}

func (c *Checker) staticInterfaceUpcastAmbiguity(actual, expected Type) string {
	if c == nil || actual == nil || expected == nil || isUnknownType(actual) || isUnknownType(expected) {
		return ""
	}
	iface, args, ok := interfaceFromType(expected)
	if !ok {
		// The elements of an array literal upcast one by one.
		element, array := arrayElementType(normalizeSpecialType(actual))
		target, expectsArray := arrayElementType(normalizeSpecialType(expected))
		if array && expectsArray {
			return c.staticInterfaceUpcastAmbiguity(element, target)
		}
		return ""
	}
	return c.interfaceUpcastAmbiguityForSubject(actual, iface, args)
}

func (c *Checker) interfaceUpcastAmbiguityForSubject(subject Type, iface InterfaceType, args []Type) string {
	if subject == nil || isUnknownType(subject) || isTypeParameter(subject) {
		return ""
	}
	if _, detail := c.implementationProvidesInterface(subject, iface, args); isAmbiguousImplementationDetail(detail) {
		return detail
	}
	switch value := subject.(type) {
	case AliasType:
		return c.interfaceUpcastAmbiguityForSubject(value.Target, iface, args)
	case NullableType:
		return c.interfaceUpcastAmbiguityForSubject(value.Inner, iface, args)
	case UnionLiteralType:
		for _, member := range value.Members {
			if detail := c.interfaceUpcastAmbiguityForSubject(member, iface, args); detail != "" {
				return detail
			}
		}
	case UnionType:
		for _, member := range value.Variants {
			if detail := c.interfaceUpcastAmbiguityForSubject(member, iface, args); detail != "" {
				return detail
			}
		}
	}
	return ""
}

// ambiguityNote ends a type mismatch message with the candidates of an
// ambiguous upcast, or with the packages whose import would provide the
// missing implementation, when that is what went wrong (§10.2.5, §13.5).
func (c *Checker) ambiguityNote(actual, expected Type) string {
	if detail := c.staticInterfaceUpcastAmbiguity(actual, expected); detail != "" {
		return ": " + detail
	}
	if note := c.sameSpellingNote(actual, expected); note != "" {
		return note
	}
	return c.hiddenAssignmentNote(actual, expected)
}

// sameSpellingNote tells two different types with one name apart: a name that
// no visible type has is a type parameter (§7.1.5), and a program may declare a
// type named String.
func (c *Checker) sameSpellingNote(actual, expected Type) string {
	if typeName(actual) != typeName(expected) {
		return ""
	}
	for _, name := range typeParameterNames(expected) {
		if c.typeParamInScope(name) {
			return fmt.Sprintf(" (here %s is a type parameter, since no type of that name is visible)", name)
		}
	}
	if isPrimitiveStringType(actual) != isPrimitiveStringType(expected) {
		return " (one of them is this program's own type String, the other the built-in one)"
	}
	return ""
}
