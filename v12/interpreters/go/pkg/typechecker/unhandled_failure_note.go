package typechecker

import "fmt"

// unhandledFailureNote ends a type mismatch message when the value would fit
// but for the nil or the error it may be.
//
//	n := counts.get(word)
//	total(n)               // ?i64 where i64 is expected
//
// It also ends one about a function whose result would fit: a call with fewer
// arguments than parameters gives a function (`xs.count()`).
func (c *Checker) unhandledFailureNote(actual, expected Type) string {
	if fn, ok := actual.(FunctionType); ok && expected != nil && !isUnknownType(expected) && !isUnknownType(fn.Return) {
		if _, function := expected.(FunctionType); !function && c.typeAssignableInExpectedContext(fn.Return, expected) {
			return " (it is a function: a call without all its arguments gives one that takes the rest)"
		}
		return ""
	}
	if future, ok := taskType(actual); ok && expected != nil && !isUnknownType(expected) {
		if _, task := taskType(expected); task {
			return ""
		}
		return " (" + taskAdvice(nil, future) + ")"
	}
	members, union := callArgumentMembers(c, normalizeSpecialType(expandAliasForUnion(actual)))
	if !union || expected == nil {
		return ""
	}
	if _, alternatives := callArgumentMembers(c, normalizeSpecialType(expandAliasForUnion(expected))); alternatives {
		return "" // the other type could take the nil or the error as well
	}
	failure, fits := "", false
	for _, member := range members {
		if inner, nested := callArgumentMembers(c, normalizeSpecialType(expandAliasForUnion(member))); nested && len(inner) > 0 {
			return ""
		}
		switch {
		case c.typeAssignableInExpectedContext(member, expected):
			fits = true
		case isNilType(member):
			failure = "nil"
		case isResultErrorVariant(member) && failure == "":
			failure = "an error"
		default:
			return ""
		}
	}
	if !fits || failure == "" {
		return ""
	}
	declared := "value"
	if failure != "nil" {
		declared += ": " + typeName(expected)
	}
	return fmt.Sprintf(" (it may be %s: take the value with `or { ... }`, `!`, `!!`, `match` or `if %s := ...`)", failure, declared)
}
