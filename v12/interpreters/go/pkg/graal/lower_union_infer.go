package graal

import (
	"fmt"
)

// Reuse only an exact alternative set. Choosing an arbitrary containing union
// widens inferred results and makes successful typing depend on map iteration.
func exactUnionFor(types []valType) *unionLayout {
	var variants []valType
	var add func(valType)
	add = func(typ valType) {
		if typ.kind == kindUnion {
			if layout := unionValueLayout(typ); layout != nil {
				for _, variant := range layout.variants {
					add(variant)
				}
				return
			}
		}
		for _, variant := range variants {
			if variant.same(typ) {
				return
			}
		}
		variants = append(variants, typ)
	}
	for _, typ := range types {
		add(valueType(typ))
	}
	var best *unionLayout
	for _, union := range compileUnions {
		if len(union.variants) != len(variants) {
			continue
		}
		matches := true
		for _, variant := range variants {
			found := false
			for _, candidate := range union.variants {
				found = found || variant.same(candidate)
			}
			matches = matches && found
		}
		if matches && (best == nil || union.className < best.className) {
			best = union
		}
	}
	return best
}

func typeIdentity(typ valType) string {
	if typ.kind == kindFuture {
		typ = callableABIValue(typ)
	}
	name := fmt.Sprintf("%d:%s", typ.kind, typ.descriptor())
	if typ.kind == kindFunc {
		return name + "(" + callableSpecializationKey(typ) + ")"
	}
	if typ.kind == kindLong || typ.kind == kindWide {
		name += typ.integerName()
	}
	if typ.elem != nil {
		name += "(" + typeIdentity(*typ.elem) + ")"
	}
	return name
}

func (g *gen) unionOf(types []valType) (valType, error) {
	joined, err := g.unionOfAlternatives(types)
	return withUnionGroups(joined, types), err
}

func (g *gen) unionOfAlternatives(types []valType) (valType, error) {
	var variants []valType
	var add func(valType)
	add = func(typ valType) {
		if typ.kind == kindUnion {
			if layout := unionValueLayout(typ); layout != nil {
				for _, v := range layout.variants {
					add(v)
				}
				return
			}
		}
		for _, v := range variants {
			if v.same(typ) {
				return
			}
		}
		variants = append(variants, typ)
	}
	for _, typ := range types {
		add(valueType(typ))
	}
	if len(variants) == 1 {
		return variants[0], nil
	}
	if members, nullable := splitNilMember(variants); nullable && len(members) > 0 {
		inner, err := g.unionOf(members)
		if err != nil {
			return valType{}, err
		}
		return nullableTypeOf(inner), nil
	}
	// `[1, "a"]` and a written `i32 | String` are one type with one carrier.
	return internInlineUnion(variants), nil
}
