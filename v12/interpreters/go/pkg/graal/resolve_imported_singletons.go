package graal

import "sort"

func (r *bindingResolver) noteImportedSingletons() {
	if activeGlobals == nil || activeGlobals.home == nil {
		return
	}
	g := &gen{structs: activeGlobals.home.structs, ifaces: activeGlobals.home.ifaces}
	names := map[string]bool{}
	for name := range g.structs {
		names[name] = true
	}
	for name := range typeAliases {
		names[name] = true
	}
	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	sort.Strings(ordered)
	r.singletonGlobals = map[string]string{}
	for _, name := range ordered {
		typ, singleton := g.singletonByName(name)
		if !singleton {
			continue
		}
		r.singletons[name] = true
		if field := activeGlobals.byName[name]; field != nil && field.owner != activeGlobals && field.infer() == nil && field.typ.same(typ) {
			r.singletonGlobals[name] = field.id
		}
	}
}

func (r *bindingResolver) singletonPatternName(name string) bool {
	// The status singletons are runtime types every program can name (§12.2.3).
	if !r.singletons[name] && !futureStatusSingleton(name) {
		return false
	}
	for i := len(r.scopes) - 1; i > 0; i-- {
		if _, shadowed := r.scopes[i][name]; shadowed {
			return false
		}
	}
	bound := r.scopes[0][name]
	return bound == "" || bound == r.singletonGlobals[name]
}
