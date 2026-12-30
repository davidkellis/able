package graal

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// A union parameter is matched as a set. Concrete alternatives consume their
// matching types; a remaining type variable receives the unmatched alternatives.
// Nominal generic members stay invariant and must infer a unique binding.
func bindUnionTypePattern(pattern *ast.UnionTypeExpression, got valType, bound map[string]valType, params map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) error {
	remaining := patternAlternatives(got)
	var variables []ast.TypeExpression
	for _, member := range flattenUnionVariants(pattern.Members) {
		if name, ok := typeNameOf(member); ok && params[name] {
			variables = append(variables, member)
			continue
		}
		matches := []int{}
		var chosen map[string]valType
		for i, variant := range remaining {
			trial := map[string]valType{}
			for name, typ := range bound {
				trial[name] = typ
			}
			if err := bindTypeExpr(member, variant, trial, params, structs, ifaces, subst); err != nil {
				continue
			}
			if chosen != nil && !sameTypeBindings(chosen, trial) {
				return fmt.Errorf("union pattern has ambiguous generic bindings")
			}
			chosen = trial
			matches = append(matches, i)
		}
		if chosen != nil {
			for name, typ := range chosen {
				bound[name] = typ
			}
			keep := remaining[:0]
			next := 0
			for i, variant := range remaining {
				if next < len(matches) && matches[next] == i {
					next++
				} else {
					keep = append(keep, variant)
				}
			}
			remaining = keep
		}
	}
	if len(variables) == 0 {
		if len(remaining) != 0 {
			return fmt.Errorf("argument does not match union alternatives")
		}
		return nil
	}
	if len(variables) != 1 {
		return fmt.Errorf("union pattern cannot uniquely infer multiple type variables")
	}
	if len(remaining) == 0 {
		return nil // Another argument can still provide the missing type evidence.
	}
	typ := remaining[0]
	if len(remaining) > 1 {
		grouped := groupAlternatives(got, remaining)
		if typ = grouped[0]; len(grouped) > 1 {
			typ = withUnionGroups(internInlineUnion(remaining), grouped)
		}
	}
	return bindTypeExpr(variables[0], typ, bound, params, structs, ifaces, subst)
}

func sameTypeBindings(left, right map[string]valType) bool {
	if len(left) != len(right) {
		return false
	}
	for name, typ := range left {
		if other, ok := right[name]; !ok || !typ.same(other) {
			return false
		}
	}
	return true
}

// The order of the written members is not significant (spec 4.6.1): `i32 | String`
// and `String | i32` share one layout, so they agree as type arguments too.
// A nil member makes the union `?` of the others, as `?(A | B)` is written.
func internInlineUnion(variants []valType) valType {
	variants, nullable := splitNilMember(variants)
	if nullable {
		if len(variants) == 0 {
			return nilType()
		}
		if len(variants) == 1 {
			return nullableTypeOf(variants[0])
		}
		return nullableTypeOf(internInlineUnion(variants))
	}
	sort.SliceStable(variants, func(i, j int) bool { return inlineUnionMemberKey(variants[i]) < inlineUnionMemberKey(variants[j]) })
	names := make([]string, len(variants))
	for i, variant := range variants {
		names[i] = inlineUnionMemberKey(variant)
	}
	key := "inline:" + strings.Join(names, "_or_")
	if union := compileUnions[key]; union != nil {
		return unionValueType(union, nil, variants)
	}
	className := "able/prog/Ui_" + strings.Join(names, "_or_")
	if union := allUnions[className]; compileUnions == nil && union != nil {
		return unionValueType(union, nil, variants)
	}
	union := &unionLayout{name: key, className: className, variants: eraseUnionVariants(variants)}
	registerUnion(key, union)
	return unionValueType(union, nil, variants)
}

// splitNilMember copies a union's members without nil, also taken out of `?T`
// members, and reports whether there was one.
func splitNilMember(variants []valType) ([]valType, bool) {
	var members []valType
	nullable := false
	add := func(typ valType) {
		for _, known := range members {
			if known.same(typ) {
				return
			}
		}
		members = append(members, typ)
	}
	for _, variant := range variants {
		switch {
		case variant.kind == kindNil:
			nullable = true
		case variant.kind == kindOption && variant.elem != nil:
			nullable = true
			for _, inner := range patternAlternatives(*variant.elem) {
				add(inner)
			}
		default:
			add(variant)
		}
	}
	return members, nullable
}

// inlineUnionMemberKey names a union member or a union's type argument. Every
// optional and result type shares the Outcome carrier, so its key also names
// the payload: `?i32 | IteratorEnd` and `?String | IteratorEnd` are different
// unions. So are those of a future, a channel or an array of one.
func inlineUnionMemberKey(variant valType) string {
	key := variantKey(variant)
	for part := &variant; part.elem != nil; part = part.elem {
		if part.kind == kindOption || part.kind == kindResult {
			sum := sha256.Sum256([]byte(typeIdentity(variant)))
			return key + fmt.Sprintf("_%x", sum[:8])
		}
	}
	return key
}
