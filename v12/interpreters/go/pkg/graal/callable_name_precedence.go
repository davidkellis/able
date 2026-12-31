package graal

import "slices"

// How near a callable is to the call (spec 9.4 step 3). Nearness only decides
// between callables that are equally specific.
const (
	nearField      = iota
	nearOwn        // the package defines the name, or imports it by name
	nearMethod     // another inherent method of the receiver's type
	nearInterface  // a method of an interface
	nearBackground // a function that a wildcard import or the kernel brings
)

// nearestCallable is the nearest of the candidates that no other one beats, or
// nil when several are equally near.
func (g *gen) nearestCallable(candidates []*callableCandidate, names ...string) *callableCandidate {
	local := slices.ContainsFunc(candidates, func(c *callableCandidate) bool { return c.closure != nil })
	var nearest *callableCandidate
	tied, rank := false, nearBackground+1
	for i, candidate := range candidates {
		beaten := false
		for j, other := range candidates {
			beaten = beaten || i != j && g.callableMoreSpecific(other, candidate)
		}
		if beaten {
			continue
		}
		switch near := nearness(candidate, names, local); {
		case near < rank:
			nearest, rank, tied = candidate, near, false
		case near == rank && !sameBoundCallableTarget(nearest, candidate):
			tied = true
		}
	}
	if tied {
		return nil
	}
	return nearest
}

// nearness places a callable called by one of names. Where a local function has
// the name, it hides that of a method, which is then found by its receiver only.
func nearness(candidate *callableCandidate, names []string, local bool) int {
	method := candidate.declaration
	if method == nil {
		method = candidate.function
	}
	switch {
	case candidate.field != nil:
		return nearField
	case candidate.closure != nil:
		if activeGlobals != nil {
			if field := activeGlobals.byID[candidate.closure.name]; field != nil && field.owner != activeGlobals && !activeGlobals.selects(names) {
				return nearBackground
			}
		}
		return nearOwn
	case method != nil:
		if !local && (method.site == activeGlobals || methodNameBound(names, method) && activeGlobals.selects(names)) {
			return nearOwn
		}
		return nearMethod
	case candidate.bound != nil:
		return nearInterface
	}
	if activeGlobals == nil || candidate.sig.home == nil || candidate.sig.home == activeGlobals.home || activeGlobals.selects(names) {
		return nearOwn
	}
	return nearBackground
}

// selects reports that an import of the package names one of names:
// `import pkg.{name}` or `import pkg.{other::name}`.
func (s *globalScope) selects(names []string) bool {
	if s.selected == nil {
		s.selected = map[string]bool{}
		if s.home != nil && s.home.ast != nil {
			for _, imp := range s.home.ast.Imports {
				if imp == nil {
					continue
				}
				for _, selector := range imp.Selectors {
					switch {
					case selector == nil || selector.Name == nil || selector.Member != nil:
					case selector.Alias != nil:
						s.selected[selector.Alias.Name] = true
					default:
						s.selected[selector.Name.Name] = true
					}
				}
			}
		}
	}
	return slices.ContainsFunc(names, func(name string) bool { return s.selected[name] })
}

// methodNameBound reports a method that the call site can also call directly
// by name.
func methodNameBound(names []string, method *methodTarget) bool {
	return activeGlobals != nil && slices.ContainsFunc(names, func(name string) bool { return slices.Contains(activeGlobals.methodNames[name], method) })
}
