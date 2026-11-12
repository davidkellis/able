package graal

import (
	"sort"
	"strings"
)

// A family's invariant scheme includes obligations before specialization.
// Binder positions preserve self/forward relations without capturing a module
// alias or conflating distinct requirements on the same callable signature.
func (g *gen) genericLambdaRequirements(plan *genericLambdaPlan, name string, variables map[string]callableShape) ([]string, bool) {
	unique := map[string]bool{}
	for _, class := range plan.template.constraints[name] {
		unique[class] = true
	}
	for _, constraint := range plan.template.dependentBounds[name] {
		shape := typeCallableShape(constraint.InterfaceType, variables, g.structs, g.ifaces, 0)
		var key strings.Builder
		if !appendGenericSchemeShape(&key, shape) {
			return nil, false
		}
		unique["dependent:"+key.String()] = true
	}
	requirements := make([]string, 0, len(unique))
	for requirement := range unique {
		requirements = append(requirements, requirement)
	}
	sort.Strings(requirements)
	return requirements, true
}
