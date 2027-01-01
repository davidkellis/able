package typechecker

import (
	"fmt"
	"slices"
	"strings"
)

// Syntax uses visible nominal protocol evidence, including the substitutions
// and constraints used for ordinary implementation selection.
func (c *Checker) checkedIterableElement(t Type) (Type, bool, string) {
	if element, ok := iterableElementType(t); ok && !c.stringWithoutOneIteration(t) {
		return element, true, ""
	}
	if element, ok := c.boundedIterationElement(t); ok {
		return element, true, ""
	}
	for _, name := range []string{"Iterator", "Iterable"} {
		// Imported implementations retain their declaration even when the
		// protocol's local name was renamed or is hidden by another binding.
		iface := InterfaceType{InterfaceName: name}
		for _, spec := range c.implementations {
			if spec.InterfaceName == name && spec.Interface.InterfaceName != "" {
				iface = spec.Interface
				break
			}
		}
		matches := c.iterationImplementationMatches(t, name)
		if len(matches) == 0 {
			continue
		}
		if ok, detail := c.selectMostSpecificImplementationMatch(matches, iface, t); !ok {
			if !iterationElementsAgree(matches) {
				return UnknownType{}, false, detail
			}
		}
		best := matches[0]
		for _, candidate := range matches[1:] {
			if compareImplementationMatches(candidate, best) > 0 {
				best = candidate
			}
		}
		return argumentOrUnknown(best.actualArgs, 0), true, ""
	}
	if element, ok := c.unionIterableElement(t); ok {
		return element, true, ""
	}
	return UnknownType{}, false, ""
}

// unionIterableElement is the element of a union whose members are all
// Iterable, or all Iterator, with the same one (§10.2.8).
func (c *Checker) unionIterableElement(t Type) (Type, bool) {
	var element Type
	for _, member := range c.followedMembers(t) {
		own, ok, _ := c.checkedIterableElement(member)
		if native, known := iterableElementType(member); !ok || known && isUnknownType(native) {
			return nil, false
		}
		if element == nil && !isUnknownType(own) {
			element = own
		}
	}
	if element == nil {
		return nil, false
	}
	for _, name := range []string{"Iterable", "Iterator"} {
		for _, spec := range c.implementations {
			if spec.InterfaceName == name && spec.Interface.InterfaceName != "" {
				if c.unionFollowsMembers(t, spec.Interface, []Type{element}) {
					return element, true
				}
				break
			}
		}
	}
	return nil, false
}

// differingElementsNote explains why a union of iterable members is none.
func (c *Checker) differingElementsNote(t Type) string {
	var elements []string
	for _, member := range c.followedMembers(t) {
		element, ok, _ := c.checkedIterableElement(member)
		if !ok {
			return ""
		}
		if name := typeName(element); !slices.Contains(elements, name) {
			elements = append(elements, name)
		}
	}
	if len(elements) < 2 {
		return ""
	}
	return "; its members have different elements: " + strings.Join(elements, ", ") + " (use `match`, or annotate one type for all)"
}

// stringWithoutOneIteration reports a String where no implementation of Iterable
// for it is in scope: its implementations come from able.text.string.
func (c *Checker) stringWithoutOneIteration(t Type) bool {
	text, ok := t.(PrimitiveType)
	if !ok || text.Kind != PrimitiveString {
		return false
	}
	matches := c.iterationImplementationMatches(t, "Iterable")
	return len(matches) == 0 || !iterationElementsAgree(matches)
}

// severalIterationsMessage says that a value has items of several types, so that
// a loop over it has to name them.
func (c *Checker) severalIterationsMessage(t Type) string {
	matches := c.iterationImplementationMatches(t, "Iterable")
	if len(matches) < 2 || iterationElementsAgree(matches) {
		return ""
	}
	var items []string
	for _, match := range matches {
		if item := typeName(argumentOrUnknown(match.actualArgs, 0)); !slices.Contains(items, item) {
			items = append(items, item)
		}
	}
	slices.Sort(items)
	advice := "call the method that gives the ones you mean"
	if isStringType(t) {
		advice = "write `text.chars()`, `text.bytes()` or `text.graphemes()`"
	}
	return fmt.Sprintf("typechecker: the items of a %s may be %s: %s", typeName(t), strings.Join(items, ", "), advice)
}

// Select through the declared protocol application, keeping the original
// implementation's constraints and specificity. A derived interface's first
// argument need not be the element type, and its bases may apply it further.
func (c *Checker) iterationImplementationMatches(subject Type, protocol string) []implementationMatch {
	seen := make(map[string]bool)
	var result []implementationMatch
	for _, spec := range c.implementations {
		iface := spec.Interface
		if iface.InterfaceName == "" || seen[iface.InterfaceName] {
			continue
		}
		seen[iface.InterfaceName] = true
		if _, ok := interfaceIterationElement(iface, protocol, map[string]bool{}); !ok {
			continue
		}
		matches, _ := c.collectImplementationMatches(subject, iface, nil)
		for _, match := range matches {
			application := AppliedType{Base: iface, Arguments: match.actualArgs}
			if element, ok := interfaceIterationElement(application, protocol, map[string]bool{}); ok {
				// Bases may mention the implementing Self recursively, including
				// an explicitly higher-kinded Self application. The element is
				// already in the caller's terms, so only Self is substituted:
				// the implementation's and interface's own parameter names may
				// coincide with the caller's (`T` in both).
				substitution := map[string]Type{}
				if self, ok := match.substitution["Self"]; ok {
					substitution["Self"] = self
				}
				c.applySelfPatternConstructorSubstitution(substitution, iface, subject)
				match.actualArgs = []Type{substituteType(element, substitution)}
				result = append(result, match)
			}
		}
	}
	return result
}

// iterationElementsAgree reports whether every match yields the same element
// type, in which case the choice between them cannot change the program.
func iterationElementsAgree(matches []implementationMatch) bool {
	first := argumentOrUnknown(matches[0].actualArgs, 0)
	for _, match := range matches[1:] {
		if !typesEquivalentForSignature(first, argumentOrUnknown(match.actualArgs, 0)) {
			return false
		}
	}
	return true
}

// boundedIterationElement is the element of a value whose type is a type
// parameter bounded by an iteration protocol (`C: Iterable i32`), or a bounded
// constructor's application (`Self A` in a default of `for C _ : Iterable A`).
func (c *Checker) boundedIterationElement(t Type) (Type, bool) {
	parameter, ok := t.(TypeParameterType)
	if !ok {
		applied, isApplied := t.(AppliedType)
		if !isApplied {
			return nil, false
		}
		if parameter, ok = applied.Base.(TypeParameterType); !ok {
			return nil, false
		}
	}
	for _, bound := range c.typeParamConstraints(constraintSubjectKey(t)) {
		if element, ok := interfaceIterableElement(bound, map[string]bool{}); ok {
			return element, true
		}
	}
	for _, bound := range c.typeParamConstraints(parameter.ParameterName) {
		if applied, ok := t.(AppliedType); ok {
			bound = boundForConstructorApplication(bound, applied.Arguments)
		}
		if element, ok := interfaceIterableElement(bound, map[string]bool{}); ok {
			return element, true
		}
	}
	return nil, false
}

// boundForConstructorApplication restates a constructor interface's bound for
// one application: `F: Mappable A` says of `F B` what `Mappable B` does. The
// interface parameters its self pattern leaves to the holes come last, as in
// the implementations' own `impl Mappable A for Array`.
func boundForConstructorApplication(bound Type, args []Type) Type {
	iface, have, ok := resolveInterfaceDecl(bound, nil)
	arity := interfaceConstructorArity(iface)
	if !ok || arity == 0 || len(args) < arity || len(have) < arity {
		return bound
	}
	arguments := append([]Type(nil), have...)
	copy(arguments[len(arguments)-arity:], args[len(args)-arity:])
	return AppliedType{Base: iface, Arguments: arguments}
}
