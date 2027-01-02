package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/shadow"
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
// missing implementation, when that is what went wrong (§10.2.5, §13.5). It also
// says so when only a nil or an error stands in the way.
func (c *Checker) ambiguityNote(actual, expected Type) string {
	if detail := c.staticInterfaceUpcastAmbiguity(actual, expected); detail != "" {
		return ": " + detail
	}
	if note := c.noOpenPlaceNote(actual, expected); note != "" {
		return note
	}
	if note := c.sameSpellingNote(actual, expected); note != "" {
		return note
	}
	if note := c.unhandledFailureNote(actual, expected); note != "" {
		return note
	}
	if note := c.hiddenAssignmentNote(actual, expected); note != "" {
		return note
	}
	if iface, _, ok := interfaceFromType(expected); ok {
		if note := c.otherUnionInterfaceNote(actual, iface.InterfaceName); note != "" {
			return note
		}
	}
	return c.unmetImplementationNote(actual, expected)
}

// unmetImplementationNote names the bound that keeps an implementation of the
// expected interface from applying: `impl Show for Box T where T: Show`.
func (c *Checker) unmetImplementationNote(actual, expected Type) string {
	iface, args, ok := interfaceFromType(expected)
	if !ok || actual == nil || isUnknownType(actual) {
		return ""
	}
	if met, detail := c.implementationProvidesInterface(actual, iface, args); !met && strings.Contains(detail, " does not implement ") {
		return ": " + detail
	}
	return ""
}

// sameSpellingNote tells two different types with one spelling apart: a name
// that no visible type has is a type parameter (§7.1.5), and a program may
// declare a type with the name of a built-in one (§6.12.0).
func (c *Checker) sameSpellingNote(actual, expected Type) string {
	from, to := typeName(actual), typeName(expected)
	if name, pkg, other := structOfTwoPackages(actual, expected); name != "" {
		return fmt.Sprintf(": `%s` is the struct of %s in the first and that of %s in the second", name, pkg, other)
	}
	if from != to {
		if shadow.SourceName(from) == shadow.SourceName(to) {
			return " (a type this program declares and a built-in type have the same name)"
		}
		return ""
	}
	for _, name := range typeParameterNames(expected) {
		if c.typeParamInScope(name) {
			return fmt.Sprintf(" (here %s is a type parameter, since no type of that name is visible)", name)
		}
	}
	return ""
}

// structOfTwoPackages finds a name that stands for a struct of one package in
// a and for one of another package in b.
func structOfTwoPackages(a, b Type) (name, pkg, other string) {
	packages := map[string]string{}
	walkType(a, func(part Type) {
		if name, pkg, ok := structIdentity(part); ok && pkg != "" {
			packages[name] = pkg
		}
	})
	walkType(b, func(part Type) {
		if found, home, ok := structIdentity(part); ok && home != "" && name == "" && packages[found] != "" && packages[found] != home {
			name, pkg, other = found, packages[found], home
		}
	})
	return name, pkg, other
}

// sameSpelling reports types that are written alike and may be one type.
func sameSpelling(a, b Type) bool {
	name, _, _ := structOfTwoPackages(a, b)
	return name == "" && typeName(a) == typeName(b)
}
