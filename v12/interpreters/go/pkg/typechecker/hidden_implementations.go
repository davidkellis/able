package typechecker

import (
	"fmt"
	"strings"
)

// An implementation in a package the module does not import is not used
// (§13.5). These functions find it to say which import would provide it.

// hiddenProviders returns the packages whose import would make provided true,
// among those with a relevant implementation. When no single one does, all of
// them together may.
func (c *Checker) hiddenProviders(relevant func(ImplementationSpec) bool, provided func() bool) []string {
	var packages []string
	for _, spec := range c.hiddenImplementations {
		if relevant(spec) {
			packages = append(packages, spec.Package)
		}
	}
	if packages = uniqueSortedStrings(packages); len(packages) == 0 {
		return nil
	}
	implementations, hidden, using := c.implementations, c.hiddenImplementations, c.callUsing
	proofs, stack, selection := c.constraintProofs, c.constraintProofStack, c.lastMethodSelection
	defer func() {
		c.implementations, c.hiddenImplementations, c.callUsing = implementations, hidden, using
		c.constraintProofs, c.constraintProofStack, c.lastMethodSelection = proofs, stack, selection
	}()
	c.hiddenImplementations, c.callUsing = nil, nil
	try := func(imported func(string) bool) bool {
		c.constraintProofs, c.constraintProofStack = nil, nil
		c.implementations = implementations[:len(implementations):len(implementations)]
		for _, spec := range hidden {
			if imported(spec.Package) {
				c.implementations = append(c.implementations, spec)
			}
		}
		return provided()
	}
	var providers []string
	for _, pkg := range packages {
		if try(func(name string) bool { return name == pkg }) {
			providers = append(providers, pkg)
		}
	}
	if len(providers) == 0 && try(func(string) bool { return true }) {
		return packages
	}
	return providers
}

// hiddenImplementationHint names the packages that implement iface for subject.
func (c *Checker) hiddenImplementationHint(subject Type, iface InterfaceType, args []Type) string {
	if len(c.hiddenImplementations) == 0 || subject == nil || isUnknownType(subject) {
		return ""
	}
	packages := c.hiddenProviders(func(spec ImplementationSpec) bool {
		if spec.InterfaceName != iface.InterfaceName {
			return false
		}
		_, _, matched := matchMethodTarget(subject, spec.Target, spec.TypeParams)
		return matched
	}, func() bool {
		ok, detail := c.implementationProvidesInterface(subject, iface, args)
		return ok || isAmbiguousImplementationDetail(detail)
	})
	if len(packages) == 0 {
		return ""
	}
	return "no implementation is in scope here; " + importSuggestion(packages)
}

// hiddenNote is hiddenImplementationHint as an addition to a message about
// subject, for the first of the interfaces that a package not imported
// provides.
func (c *Checker) hiddenNote(subject Type, args []Type, interfaces ...string) string {
	for _, name := range interfaces {
		for _, spec := range c.hiddenImplementations {
			if spec.InterfaceName != name || spec.Interface.InterfaceName == "" {
				continue
			}
			if hint := c.hiddenImplementationHint(subject, spec.Interface, args); hint != "" {
				return "; " + formatType(subject) + " does not implement " + name + " here: " + hint
			}
			break
		}
	}
	return ""
}

// hiddenAssignmentNote is hiddenNote for a value of type actual that does not
// fit the interface type expected.
func (c *Checker) hiddenAssignmentNote(actual, expected Type) string {
	if nullable, ok := expected.(NullableType); ok {
		expected = nullable.Inner
	}
	iface, args, ok := interfaceFromType(expected)
	if !ok {
		return ""
	}
	return c.hiddenNote(actual, args, iface.InterfaceName)
}

// primitiveOperatorMethods are the usual methods of other numbers for the
// operators that no interface provides (spec 14.1.4).
var primitiveOperatorMethods = map[string]string{"//": "div_mod", "/%": "div_mod", "^": "pow"}

// hiddenOperatorNote is hiddenNote for the interface behind an operator.
func (c *Checker) hiddenOperatorNote(operator string, left, right Type) string {
	if note := c.tiedOperandNote(operator, left, right); note != "" {
		return note
	}
	switch operator {
	case "<", "<=", ">", ">=":
		if note := c.hiddenNote(left, []Type{right}, "PartialOrd"); note != "" {
			return note
		}
		return c.hiddenNote(left, nil, "Ord")
	}
	if method := primitiveOperatorMethods[operator]; method != "" {
		if _, ok, _ := c.lookupMethod(left, method, true, true); ok {
			return fmt.Sprintf("; `%s` is for primitive numbers alone, use `a.%s(b)`", operator, method)
		}
		return ""
	}
	if iface, ok := operatorInterfaces[operator]; ok {
		return c.hiddenNote(left, []Type{right, UnknownType{}}, iface[0])
	}
	return ""
}

// hiddenMethodHint explains a method that only implementations of packages
// the module does not import declare for object.
func (c *Checker) hiddenMethodHint(object Type, name string) string {
	if len(c.hiddenImplementations) == 0 || object == nil || isUnknownType(object) {
		return ""
	}
	var interfaces []string
	packages := c.hiddenProviders(func(spec ImplementationSpec) bool {
		if _, written := spec.Methods[name]; !written && !spec.Interface.DefaultMethods[name] {
			return false
		}
		if _, _, matched := matchMethodTarget(object, spec.Target, spec.TypeParams); !matched {
			return false
		}
		interfaces = append(interfaces, spec.InterfaceName)
		return true
	}, func() bool {
		_, _, ok, detail := c.lookupMethodInImplementations(object, name, true)
		return ok || isAmbiguousImplementationDetail(detail) || strings.HasPrefix(detail, "ambiguous method ")
	})
	if len(packages) == 0 {
		return ""
	}
	if inherent := c.hiddenMethodSetPackages(object, name); len(inherent) != 0 {
		return fmt.Sprintf("%s has no method '%s' here; %s", formatType(object), name, importSuggestion(uniqueSortedStrings(append(inherent, packages...))))
	}
	return fmt.Sprintf("%s does not implement %s here, which declares method '%s'; %s",
		formatType(object), strings.Join(uniqueSortedStrings(interfaces), " or "), name, importSuggestion(packages))
}

// hiddenMemberNote is an addition to a message about a missing member of
// object: the imports that provide a method of that name, or else the similar
// names that object has.
func (c *Checker) hiddenMemberNote(object Type, name string) string {
	packages := c.hiddenMethodSetPackages(object, name)
	if len(packages) == 0 {
		if note := c.otherUnionMemberNote(object, name); note != "" {
			return note
		}
		if note := c.functionForNote(object, name); note != "" {
			return note
		}
		if note := c.otherNameNote(object, name); note != "" {
			return note
		}
		return c.similarMemberNote(object, name)
	}
	return "; " + importSuggestion(packages) + " for the method"
}

// functionForNote names the functions called name that take object first and
// are not imported here: `import able.math.{sqrt}` permits `x.sqrt()` (spec 9.4).
func (c *Checker) functionForNote(object Type, name string) string {
	if c.declaring == nil || c.declaration == nil {
		return ""
	}
	var forms []string
	for _, pkg := range c.declaring(name) {
		fn, ok := c.declaration(pkg, name).(FunctionType)
		if !ok || len(fn.Params) == 0 || fn.Params[0] == nil {
			continue
		}
		if _, _, fits := matchMethodTarget(object, fn.Params[0], fn.TypeParams); fits && !isTypeParameter(fn.Params[0]) || typeAssignable(object, fn.Params[0]) && !isTypeParameter(fn.Params[0]) {
			forms = append(forms, fmt.Sprintf("`import %s.{%s}`", pkg, name))
		}
	}
	if len(forms) == 0 || len(forms) > 3 {
		return ""
	}
	return fmt.Sprintf("; `%s` is a function: add %s", name, strings.Join(forms, " or "))
}

// hiddenMethodSetPackages lists the packages whose method sets give object
// the method.
func (c *Checker) hiddenMethodSetPackages(object Type, name string) []string {
	var packages []string
	for _, spec := range c.hiddenMethodSets {
		if _, declared := spec.Methods[name]; !declared {
			continue
		}
		if _, _, matched := matchMethodTarget(object, spec.Target, spec.TypeParams); matched {
			packages = append(packages, spec.Package)
		}
	}
	return uniqueSortedStrings(packages)
}

func importSuggestion(packages []string) string {
	imports := make([]string, len(packages))
	for i, pkg := range packages {
		imports[i] = "`import " + pkg + "`"
	}
	return "add " + strings.Join(imports, " or ")
}
