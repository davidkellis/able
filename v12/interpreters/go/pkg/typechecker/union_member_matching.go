package typechecker

import (
	"maps"
	"slices"
)

// matchUnionMembers matches the members of two unions one to one, in any
// order: the order in which a union's variants are written means nothing
// (spec 4.6). Members in the same place are tried first.
func matchUnionMembers(actual, pattern []Type, subst map[string]Type) (bool, int) {
	if len(actual) != len(pattern) {
		return false, 0
	}
	used := make([]bool, len(actual))
	var match func(index int, bound map[string]Type) (map[string]Type, int, bool)
	match = func(index int, bound map[string]Type) (map[string]Type, int, bool) {
		if index == len(pattern) {
			return bound, 0, true
		}
		for step := range actual {
			at := (index + step) % len(actual)
			if used[at] {
				continue
			}
			trial := maps.Clone(bound)
			ok, score := matchTypeArgument(actual[at], pattern[index], trial)
			if !ok {
				continue
			}
			used[at] = true
			if result, rest, ok := match(index+1, trial); ok {
				return result, score + rest, true
			}
			used[at] = false
		}
		return nil, 0, false
	}
	// A bare type parameter takes what the other members leave over.
	ordered := slices.Clone(pattern)
	slices.SortStableFunc(ordered, func(a, b Type) int { return bareParameter(a) - bareParameter(b) })
	if len(ordered) > 1 && !slices.EqualFunc(ordered, pattern, sameType) {
		pattern = ordered
	}
	result, score, ok := match(0, maps.Clone(subst))
	if !ok {
		return false, 0
	}
	maps.Copy(subst, result)
	return true, score
}

func bareParameter(typ Type) int {
	if isTypeParameter(typ) {
		return 1
	}
	return 0
}
