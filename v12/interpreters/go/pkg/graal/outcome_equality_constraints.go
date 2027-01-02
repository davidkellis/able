package graal

import "strings"

// Nullable, result and union types compare member by member (`==` lowers
// through emitOutcomeEquality), and arrays element by element, so they
// satisfy the kernel's PartialEq/Eq bound against themselves when every
// non-nil member (or the element type) does, as in the checker and the Go
// interpreter. They carry no dictionary: code specialized for such a type
// lowers `==` structurally (the kernel's Array impls are not lowered).
func outcomeHasStructuralEquality(got valType, class string, structs map[string]*structLayout) bool {
	members := patternAlternatives(got)
	if got.kind == kindArray && got.elem != nil {
		members = []valType{*got.elem}
	} else if got.openValue {
		members = nil // compared when it is known, at run time
	} else if !comparisonOutcome(got) {
		return false
	}
	iface := allIfaces[class]
	if iface == nil || iface.home == nil || iface.home.full != kernelPackage {
		return false
	}
	if iface.name == "Hash" && got.kind == kindArray && got.elem != nil {
		// Arrays hash through the package's helper (nativeArrayInterfaceCall).
		return typeImplementsClass(*got.elem, class, structs)
	}
	if iface.name != "PartialEq" && iface.name != "Eq" {
		return false
	}
	for _, arg := range iface.args {
		if !arg.same(got) {
			return false
		}
	}
	// `union Json = String | Array Json` compares if its members do, given that
	// it does itself.
	goal := equalityGoal{typeKey(got), iface.name}
	if assumedEqualities[goal] {
		return true
	}
	defer assumeEquality(goal)()
	for _, member := range members {
		if member.kind == kindNil || provingEquality(member, iface.name) {
			continue
		}
		applied := memberInterface(iface, member, structs)
		if applied == nil || !typeImplementsClass(member, applied.className, structs) {
			return false
		}
	}
	return true
}

type equalityGoal struct{ typ, iface string }

// assumedEqualities are the goals being proven by outcomeHasStructuralEquality
// and bound by bindStructuralEquality.
var assumedEqualities map[equalityGoal]bool

func assumeEquality(goal equalityGoal) (forget func()) {
	if assumedEqualities == nil {
		assumedEqualities = map[equalityGoal]bool{}
	}
	assumedEqualities[goal] = true
	return func() { delete(assumedEqualities, goal) }
}

// provingEquality reports that value's own implementation is being applied: a
// recursive union has a member, such as `HashMap String Json`, whose bounds ask
// for the union in turn.
func provingEquality(value valType, iface string) bool {
	if value.kind != kindStruct {
		return false
	}
	typ := typeKey(value)
	for _, template := range interfaceImplTemplates {
		if template.iface == nil || template.iface.name != iface || len(template.definition.GenericParams) == 0 {
			continue
		}
		for key := range template.resolving {
			// The guard names the type and then the evidence it carries.
			rest, found := strings.CutPrefix(strings.TrimPrefix(key, "target:"), typ)
			if found && (rest == "" || strings.HasPrefix(rest, "_dict_") || strings.HasPrefix(rest, ":")) {
				implementationTransients++
				return true
			}
		}
	}
	return false
}

// memberInterface applies a kernel comparison interface to a union member or
// element type.
func memberInterface(iface *ifaceLayout, member valType, structs map[string]*structLayout) *ifaceLayout {
	template := iface
	if template.template != nil {
		template = template.template
	}
	args := make([]valType, len(template.typeParams))
	for i := range args {
		args[i] = member
	}
	applied, err := instantiateInterface("", template, args, structs, template.home.ifaces)
	if err != nil {
		return nil
	}
	return applied
}

// bindStructuralEquality records, on the members that a structural proof of
// iface compares, the implementations visible where the bound is satisfied.
// The specialized code may belong to a package that does not see them.
func bindStructuralEquality(value valType, iface *ifaceLayout, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (valType, error) {
	goal := equalityGoal{typeKey(value), "bind " + iface.className}
	if assumedEqualities[goal] {
		return value, nil // A recursive union's evidence is that of its outer level.
	}
	defer assumeEquality(goal)()
	bind := func(member valType) (valType, error) {
		if member.kind != kindStruct && member.kind != kindArray && !comparisonOutcome(member) {
			return member, nil // The kernel's primitive implementations are visible everywhere.
		}
		applied := memberInterface(iface, member, structs)
		if applied == nil || provingEquality(member, iface.name) {
			return member, nil
		}
		return bindConstraintDictionaries(member, []string{applied.className}, structs, ifaces)
	}
	if value.kind == kindUnion {
		layout := unionValueLayout(value)
		if layout == nil {
			return value, nil
		}
		value.variants = append([]valType(nil), layout.variants...)
		for i, variant := range value.variants {
			bound, err := bind(variant)
			if err != nil {
				return valType{}, err
			}
			value.variants[i] = bound
		}
		return value, nil
	}
	if value.elem == nil {
		return value, nil
	}
	bound, err := bind(*value.elem)
	if err != nil {
		return valType{}, err
	}
	value.elem = &bound
	return value, nil
}
