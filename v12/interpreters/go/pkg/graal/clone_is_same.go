package graal

import "able/interpreter-go/pkg/ast"

const cloneIsSameName = "__able_clone_is_same"

// cloneIsSame answers `__able_clone_is_same<T>()` for the T this code is
// compiled for: whether `clone` of every T gives the value itself, because it
// can never change. Library code then copies a whole array or shares a whole
// tree. "No" is always a correct answer.
func (g *gen) cloneIsSame(call *ast.FunctionCall, qualified bool) (same, found bool, err error) {
	id, ok := call.Callee.(*ast.Identifier)
	if !ok {
		return false, false, nil
	}
	name := id.Name
	if !qualified && activeGlobals != nil {
		if activeGlobals.functionNames[name] {
			return false, false, nil
		}
		if canonical := activeGlobals.bridgeNames[name]; canonical != "" {
			name = canonical
		}
	}
	if name != cloneIsSameName {
		return false, false, nil
	}
	if len(call.TypeArguments) != 1 || len(call.Arguments) != 0 {
		return false, true, g.fail(call, "%s expects one type argument", id.Name)
	}
	typ, err := resolveTypeEnv(call.TypeArguments[0], g.structs, g.ifaces, g.subst)
	if err != nil {
		return false, true, err
	}
	return g.clonesToItself(typ), true, nil
}

// clonesToItself decides by the implementation of Clone that code for typ
// uses here. A written one may do anything, so only those of the language
// count: of primitives, derived ones, and those a union has from its members.
func (g *gen) clonesToItself(typ valType) bool {
	if kernelHashScope == nil || kernelHashScope.ifaces["Clone"] == nil {
		return false
	}
	chosen, err := selectTypeInterfaceImplementation(typ, kernelHashScope.ifaces["Clone"], g.structs)
	if err != nil || chosen == nil || chosen.implementation == nil || chosen.implementation.name != "" {
		return false
	}
	definition := chosen.implementation.definition
	switch typ.kind {
	case kindUnion, kindOption:
		if !followsMembers(chosen) && (definition == nil || !definition.Derived) && !kernelImplementation(chosen) {
			return false
		}
		for _, member := range patternAlternatives(typ) {
			if member.kind != kindNil && (member.same(typ) || !g.clonesToItself(member)) {
				return false
			}
		}
		return true
	case kindStruct:
		layout := layoutByClassName(g.structs, typ.class)
		return layout != nil && len(layout.fields) == 0 && (definition != nil && definition.Derived || kernelImplementation(chosen))
	}
	return kernelImplementation(chosen) && (typ.numeric() || typ.character || typ.kind == kindBool || typ.kind == kindString || typ.kind == kindNil || typ.kind == kindUnit)
}

func kernelImplementation(chosen *ifaceLayout) bool {
	site := chosen.implementation.site
	return site != nil && site.home != nil && site.home.full == "able.kernel"
}
