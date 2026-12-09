package graal

// effectiveDesignations lists the named implementations designated where
// scope is in effect, innermost first. A designation acts only for the types
// its target covers, so for a value the first covering designation of an
// interface takes effect and earlier ones remain for other types (§10.3.5).
func (g *gen) effectiveDesignations(scope *designationScope) []*namedImplementation {
	var effective []*namedImplementation
	for current := scope; current != nil; current = current.parent {
		for _, name := range current.names {
			if impl := g.designationImplementation(name); impl != nil {
				effective = append(effective, impl)
			}
		}
	}
	return effective
}
