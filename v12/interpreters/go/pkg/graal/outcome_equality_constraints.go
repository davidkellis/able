package graal

// Nullable, result and union types compare member by member (`==` lowers
// through emitOutcomeEquality), so they satisfy the kernel's PartialEq/Eq
// bound against themselves when every non-nil member does, as in the checker
// and the Go interpreter. They carry no dictionary: code specialized for
// such a type lowers `==` structurally.
func outcomeHasStructuralEquality(got valType, class string, structs map[string]*structLayout) bool {
	if !comparisonOutcome(got) {
		return false
	}
	iface := allIfaces[class]
	if iface == nil || iface.home == nil || iface.home.full != kernelPackage {
		return false
	}
	if iface.name != "PartialEq" && iface.name != "Eq" {
		return false
	}
	for _, arg := range iface.args {
		if !arg.same(got) {
			return false
		}
	}
	template := iface
	if template.template != nil {
		template = template.template
	}
	for _, member := range patternAlternatives(got) {
		if member.kind == kindNil {
			continue
		}
		args := make([]valType, len(template.typeParams))
		for i := range args {
			args[i] = member
		}
		applied, err := instantiateInterface("", template, args, structs, template.home.ifaces)
		if err != nil || !typeImplementsClass(member, applied.className, structs) {
			return false
		}
	}
	return true
}
