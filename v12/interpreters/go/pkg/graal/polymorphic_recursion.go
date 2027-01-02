package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Polymorphic recursion: a generic function that calls itself at a growing
// instantiation (`wrap<T>(x: T)` calling `wrap([x])`, `depth<T>(n: Nested T)`
// calling `depth(n.inner)` of type `Nested (Array T)`) would need unboundedly
// many specializations. Such a self-call binds the growing type parameter to
// an open value instead, so the instantiations close over one erased
// specialization. Struct templates that name themselves with growing
// arguments share one erased layout for the same reason (specializeStruct).

// erasePolymorphicRecursion rebinds the type parameters of a self-call whose
// arguments strictly contain the caller's own binding, or mention an open
// value where the caller already holds one.
func (g *gen) erasePolymorphicRecursion(tmpl *fnSig, bound map[string]valType) map[string]valType {
	if tmpl == nil {
		return bound
	}
	if erased := g.eraseRecursiveBindings(tmpl.fn, tmpl.typeParams, bound); erased != nil {
		return erased
	}
	return bound
}

// eraseRecursiveBindings returns nil when nothing grew.
func (g *gen) eraseRecursiveBindings(fn *ast.FunctionDefinition, names []string, bound map[string]valType) map[string]valType {
	if g.fn == nil || fn == nil || g.fn.fn != fn || len(g.fn.subst) == 0 {
		return nil
	}
	var erased map[string]valType
	for _, name := range names {
		current, known := g.fn.subst[name]
		next, requested := bound[name]
		if !known || !requested || current.kind == kindVoid {
			continue
		}
		grows := current.kind == kindFieldValue && next.kind != kindFieldValue && mentionsOpenValue(next)
		grows = grows || current.kind != kindFieldValue && properlyContainsType(next, current)
		if !grows {
			continue
		}
		if erased == nil {
			erased = make(map[string]valType, len(bound))
			for key, typ := range bound {
				erased[key] = typ
			}
		}
		erased[name] = fieldValueType()
	}
	return erased
}

// properlyContainsType reports whether part occurs inside whole, other than
// as whole itself or as one of its alternatives: `?Tree` after `Tree` does not
// grow on, since alternatives do not nest.
func properlyContainsType(whole, part valType) bool {
	key := typeKey(part)
	var walk func(valType, bool) bool
	walk = func(typ valType, top bool) bool {
		if !top && typeKey(typ) == key {
			return true
		}
		if typ.elem != nil && walk(*typ.elem, top && (typ.kind == kindOption || typ.kind == kindResult)) {
			return true
		}
		within := func(member valType) bool { return walk(member, false) }
		alternative := func(member valType) bool { return walk(member, top) }
		return slices.ContainsFunc(typ.arguments, within) || slices.ContainsFunc(typ.variants, alternative)
	}
	return walk(whole, true)
}

// eraseRecursiveMethodBindings applies the same rule to a method's owner and
// method type parameters; nil means nothing grew.
func (g *gen) eraseRecursiveMethodBindings(m *methodTarget, bound map[string]valType) map[string]valType {
	names := make([]string, 0, len(m.ownerParams)+len(m.fn.GenericParams))
	for _, parameter := range m.ownerParams {
		names = append(names, parameter.Name.Name)
	}
	for _, parameter := range m.fn.GenericParams {
		names = append(names, parameter.Name.Name)
	}
	return g.eraseRecursiveBindings(m.fn, names, bound)
}
