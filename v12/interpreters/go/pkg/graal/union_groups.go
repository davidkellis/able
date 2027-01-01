package graal

// A union lists its alternatives flat, so `Bad | Lev` and `Bad | A | B` share
// one carrier. The named unions written as members (`Lev`) stay with the type
// as groups: removing the failures of `Bad | Lev` leaves a Lev, with the
// methods of Lev, and not an anonymous `A | B`.

// unionGroups collects the named unions among written members.
func unionGroups(written []valType) []valType {
	var groups []valType
	var add func(valType)
	add = func(member valType) {
		if member.kind == kindOption && member.elem != nil {
			member = *member.elem // `?Lev | C`: the nil is a member of its own.
		}
		if member.kind != kindUnion {
			return
		}
		layout := unionValueLayout(member)
		if layout == nil {
			return
		}
		if layout.source == "" {
			for _, group := range layout.groups {
				add(group)
			}
			return
		}
		for _, known := range groups {
			if known.same(member) {
				return
			}
		}
		groups = append(groups, member)
	}
	for _, member := range written {
		add(member)
	}
	return groups
}

// withUnionGroups notes the groups of the written members on their union.
func withUnionGroups(union valType, written []valType) valType {
	if union.kind == kindOption && union.elem != nil {
		elem := withUnionGroups(*union.elem, written)
		union.elem = &elem
		return union
	}
	if union.kind != kindUnion {
		return union
	}
	for _, group := range unionGroups(written) {
		if !group.same(union) {
			union.groups = append(union.groups[:len(union.groups):len(union.groups)], group)
		}
	}
	return union
}

func sameUnionGroups(left, right []valType) bool {
	if len(left) != len(right) {
		return false
	}
	for i, group := range left {
		if !group.same(right[i]) {
			return false
		}
	}
	return true
}

// groupAlternatives puts alternatives of value together again: each named
// union whose members all remain takes their place, outer unions
// before the ones inside them.
func groupAlternatives(value valType, alternatives []valType) []valType {
	contains := func(members []valType) bool {
		for _, member := range members {
			if !containsType(alternatives, member) {
				return false
			}
		}
		return len(members) > 0
	}
	var out []valType
	visited := map[string]bool{}
	covered := func(member valType) bool {
		for _, group := range out {
			if unionTargetContains(group, member) {
				return true
			}
		}
		return false
	}
	var visit func(valType)
	visit = func(value valType) {
		if (value.kind == kindOption || value.kind == kindResult) && value.elem != nil {
			value = *value.elem
		}
		if value.kind != kindUnion {
			return
		}
		layout := unionValueLayout(value)
		if layout == nil {
			return
		}
		if layout.source != "" && (contains(layout.variants) || contains(patternAlternatives(value))) {
			if !covered(value) {
				out = append(out, value)
			}
			return
		}
		if visited[value.class] {
			return
		}
		visited[value.class] = true
		for _, group := range layout.groups {
			visit(group)
		}
	}
	visit(value)
	for _, alternative := range alternatives {
		if !covered(alternative) {
			out = append(out, alternative)
		}
	}
	return out
}

// unionMembers is a union as it was written: its named unions, then the
// alternatives that are in none of them.
func unionMembers(union valType) []valType {
	layout := unionValueLayout(union)
	members := layout.groups[:len(layout.groups):len(layout.groups)]
	for _, variant := range layout.variants {
		covered := false
		for _, group := range layout.groups {
			covered = covered || unionTargetContains(group, variant)
		}
		if !covered {
			members = append(members, variant)
		}
	}
	return members
}

func containsType(types []valType, wanted valType) bool {
	for _, typ := range types {
		if typ.same(wanted) {
			return true
		}
	}
	return false
}

// containingUnion finds a union among types that already has all the others'
// alternatives: joining a Lev and one of its members gives a Lev.
func containingUnion(types []valType) (valType, bool) {
	for _, candidate := range types {
		if candidate.kind != kindUnion {
			continue
		}
		whole := true
		for _, typ := range types {
			whole = whole && unionTargetContains(candidate, typ)
		}
		if whole {
			return candidate, true
		}
	}
	return valType{}, false
}

// assignableGroup finds the named union that a member of value came from, where
// only that union is assignable: in `if c { ab } else { 1 }` the value of ab
// is an Error through `impl Error for AB`, which its member has not.
func assignableGroup(value, member, want valType, structs map[string]*structLayout) (valType, bool) {
	layout := unionValueLayout(value)
	if layout == nil || len(layout.groups) == 0 || assignableType(member, want, structs) {
		return valType{}, false
	}
	for _, group := range layout.groups {
		if !group.same(value) && unionTargetContains(group, member) && assignableType(group, want, structs) {
			return group, true
		}
	}
	return valType{}, false
}
