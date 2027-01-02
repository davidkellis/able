package typechecker

import (
	"fmt"
	"slices"
)

// A union value has the interfaces and methods that all its members have
// (§10.2.8): a call goes to the one of the member that is held. What a type
// parameter's bound demands follows in the same way.

// followedMembers lists the members of a union whose interfaces its values
// have. `?T` and `!T` have none: nil and errors are handled first.
func (c *Checker) followedMembers(object Type) []Type {
	var members []Type
	var add func(Type) bool
	add = func(member Type) bool {
		if nested := equalityUnionMembers(member); len(nested) != 0 {
			for _, inner := range nested {
				if !add(inner) {
					return false
				}
			}
			return len(members) <= 64
		}
		if member == nil || isUnknownType(member) || isNilType(member) || isTypeParameter(member) {
			return false
		}
		if iface, _, ok := interfaceFromType(member); ok && extendsKernelError(iface, 0) {
			return false
		}
		members = append(members, member)
		return true
	}
	if !add(object) || len(members) < 2 {
		return nil
	}
	return members
}

// interfaceFollowsMembers reports an interface whose methods all have Self
// only as their receiver and as their whole result: what a member gives as
// its Self is a value of the union as well. Equality, order and Error have their own rules for
// unions (§14.1.5, §11.2).
func interfaceFollowsMembers(iface InterfaceType) bool {
	switch iface.InterfaceName {
	case "PartialEq", "PartialOrd", "Eq", "Ord":
		return false // the kernel's: a program's own is `Ord$own` here (package shadow)
	}
	if extendsKernelError(iface, 0) {
		return false
	}
	if iface.Composite || len(iface.Methods) == 0 || interfaceConstructorArity(iface) != 0 {
		return false
	}
	for _, method := range iface.Methods {
		if safe, _ := interfaceMethodDynamicSafety(method); !safe || !isExactSelfType(method.Params[0]) || typeContainsSelf(method.Return) && !isExactSelfType(method.Return) {
			return false
		}
	}
	return true
}

// extendsKernelError reports the kernel's Error, or an interface built on it.
func extendsKernelError(iface InterfaceType, depth int) bool {
	if iface.InterfaceName == "Error" {
		return true
	}
	return depth < 8 && slices.ContainsFunc(iface.Bases, func(base Type) bool {
		decl, _, ok := resolveInterfaceDecl(base, nil)
		return ok && extendsKernelError(decl, depth+1)
	})
}

func (c *Checker) unionFollowsMembers(object Type, iface InterfaceType, args []Type) bool {
	if written := interfaceExplicitParamCountFromType(iface); len(args) > written {
		args = args[:written] // the rest is Self: here the union, there the member
	}
	if !interfaceFollowsMembers(iface) || slices.ContainsFunc(args, isUnknownType) {
		return false
	}
	members := c.followedMembers(object)
	for _, member := range members {
		if ok, _ := c.typeImplementsInterface(member, iface, args); !ok {
			return false
		}
	}
	return members != nil
}

// followedMethod is the method that a union value has through its members.
func (c *Checker) followedMethod(object Type, name string) (FunctionType, bool, string) {
	members := c.followedMembers(object)
	if members == nil {
		return FunctionType{}, false, ""
	}
	previous := c.lastMethodSelection
	defer func() { c.lastMethodSelection = previous }()
	if method, ok := c.followedOwnMethod(members, name); ok {
		return method, true, ""
	}
	var found []interfaceResolution
	candidates := slices.DeleteFunc(c.interfacesWithMethod(members[0], name), func(candidate interfaceResolution) bool {
		return !c.unionFollowsMembers(object, candidate.iface, candidate.args)
	})
	if len(candidates) == 0 {
		for _, candidate := range c.interfacesWithMethod(members[0], name) {
			candidates = append(candidates, c.followedBases(object, members[0], candidate, name, 0)...)
		}
	}
	for _, candidate := range candidates {
		if !slices.ContainsFunc(found, func(known interfaceResolution) bool {
			return known.name == candidate.name && sameTypes(known.args, candidate.args)
		}) {
			found = append(found, candidate)
		}
	}
	found = slices.DeleteFunc(slices.Clone(found), func(owner interfaceResolution) bool {
		return slices.ContainsFunc(found, func(other interfaceResolution) bool {
			return other.name != owner.name && interfaceHasBase(owner.iface, other.name, 0)
		})
	})
	switch len(found) {
	case 0:
		return FunctionType{}, false, ""
	case 1:
		method, ok := c.interfaceMemberFunction(found[0].iface, found[0].args, object, name)
		return method, ok, ""
	}
	return FunctionType{}, false, fmt.Sprintf("the members of %s have '%s' from both %s and %s; call it as %s.%s(...)",
		typeName(object), name, found[0].name, found[1].name, found[0].name, name)
}

// followedBases lists the nearest bases of an interface that have the method and
// that all members of the union implement, each perhaps through another
// interface built on it (§10.1.5).
func (c *Checker) followedBases(object, member Type, derived interfaceResolution, name string, depth int) []interfaceResolution {
	if depth > maxParameterProofDepth {
		return nil
	}
	var found []interfaceResolution
	subst := interfaceBaseSubstitution(derived.iface, derived.args, member)
	for _, base := range derived.iface.Bases {
		iface, args, ok := interfaceFromType(base)
		if !ok {
			continue
		}
		if decl, _, known := resolveInterfaceDecl(base, nil); known {
			iface = decl
		}
		args = substituteTypes(args, subst)
		if written := interfaceExplicitParamCountFromType(iface); len(args) > written {
			args = args[:written]
		}
		candidate := interfaceResolution{iface: iface, args: args, name: iface.InterfaceName}
		if _, has := iface.Methods[name]; has && c.unionFollowsMembers(object, iface, args) {
			found = append(found, candidate)
			continue
		}
		found = append(found, c.followedBases(object, member, candidate, name, depth+1)...)
	}
	return found
}

func sameTypes(a, b []Type) bool {
	return slices.EqualFunc(a, b, sameType)
}

// followedOwnMethod is the method that every member has in its own `methods`
// block, with the same signature. Overloads and methods with type parameters
// do not count.
func (c *Checker) followedOwnMethod(members []Type, name string) (FunctionType, bool) {
	var first FunctionType
	var obligations []ConstraintObligation
	for i, member := range members {
		method, _, ok, _ := c.lookupMethodInMethodSets(member, name, true, false)
		if !ok || len(c.lastMethodSelection.Overloads) != 1 || len(method.TypeParams) != 0 || isUnknownType(method.Return) {
			return FunctionType{}, false
		}
		obligations = append(obligations, method.Obligations...)
		if i == 0 {
			first = method
		} else if !sameTypes(first.Params, method.Params) || !sameType(first.Return, method.Return) {
			return FunctionType{}, false
		}
	}
	return FunctionType{Params: first.Params, Return: first.Return, Obligations: obligations}, true
}

// interfacesWithMethod lists the interfaces, with their arguments, through
// which a value of type object has the method.
func (c *Checker) interfacesWithMethod(object Type, name string) []interfaceResolution {
	if iface, args, ok := interfaceFromType(object); ok {
		if _, has := iface.Methods[name]; has {
			return []interfaceResolution{{iface: iface, args: args, name: iface.InterfaceName}}
		}
	}
	var found []interfaceResolution
	for _, spec := range c.implementations {
		build, _, ok, _ := c.buildImplementationMethodCandidate(&spec, object, name)
		if !ok {
			continue
		}
		iface := spec.Interface
		if len(iface.Methods) == 0 {
			if known := c.interfaceFromName(spec.InterfaceName); known.err == "" {
				iface = known.iface
			}
		}
		args := build.actualArgs
		if written := interfaceExplicitParamCountFromType(iface); len(args) > written {
			args = args[:written]
		}
		found = append(found, interfaceResolution{iface: iface, args: args, name: iface.InterfaceName})
	}
	return found
}

// missingMemberMethodNote says why a union does not have a method that some of
// its members have.
func (c *Checker) missingMemberMethodNote(object Type, name string) string {
	members := c.followedMembers(object)
	previous := c.lastMethodSelection
	defer func() { c.lastMethodSelection = previous }()
	missing, found := "", 0
	for _, member := range members {
		if _, ok, _ := c.lookupMethod(member, name, true, false); ok {
			found++
		} else if missing == "" {
			missing = formatType(member)
		}
	}
	switch {
	case found == 0:
		return ""
	case missing != "":
		return fmt.Sprintf(": its member %s does not have it", missing)
	}
	return ": its members do not have it from the same interface, or with one signature that uses Self only for the receiver and the result"
}
