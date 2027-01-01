package typechecker

import (
	"fmt"
	"slices"
)

// otherUnionNote explains a member or an interface that subject, a union,
// lacks while another union with the same members has it: a named union is a
// type of its own (spec 10.2.5). provides tells whether an implementation
// gives what is missing.
func (c *Checker) otherUnionNote(subject Type, provides func(ImplementationSpec) bool) string {
	members := equalityUnionMembers(subject)
	if len(members) < 2 {
		return ""
	}
	for _, spec := range append(slices.Clone(c.implementations), c.hiddenImplementations...) {
		if spec.Definition == nil || spec.ImplName != "" || !provides(spec) {
			continue
		}
		others := equalityUnionMembers(spec.Target)
		if len(others) != len(members) || sameType(spec.Target, subject) || slices.ContainsFunc(members, func(member Type) bool {
			return !slices.ContainsFunc(others, func(other Type) bool { return unionMembersEquivalent(member, other) })
		}) {
			continue
		}
		name := formatInterfaceApplication(spec.Interface, spec.InterfaceArgs)
		return fmt.Sprintf("; `impl %s for %s` is not for %s: write `impl %s for %s`", name, formatType(spec.Target), formatType(subject), name, formatType(subject))
	}
	return ""
}

// otherUnionMemberNote is otherUnionNote for a member.
func (c *Checker) otherUnionMemberNote(object Type, member string) string {
	return c.otherUnionNote(object, func(spec ImplementationSpec) bool {
		_, written := spec.Methods[member]
		return written || spec.Interface.DefaultMethods[member]
	})
}

// otherUnionInterfaceNote is otherUnionNote for an interface.
func (c *Checker) otherUnionInterfaceNote(subject Type, iface string) string {
	return c.otherUnionNote(subject, func(spec ImplementationSpec) bool { return spec.InterfaceName == iface })
}
