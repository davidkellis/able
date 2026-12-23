package graal

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Freeze declaration shapes in their own scope. Substituting the actual
// receiver first would erase the distinction between Box i32 and Box T.
func setImplementationPattern(iface *ifaceLayout, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, bound map[string]valType) error {
	impl := iface.implementation
	definition := impl.definition
	names := implParameterNames(definition)
	constraints := map[string][]string{}
	for _, parameter := range definition.GenericParams {
		for _, constraint := range parameter.Constraints {
			class, err := constraintClass(constraint, structs, ifaces, bound)
			if err != nil {
				return err
			}
			constraints[parameter.Name.Name] = append(constraints[parameter.Name.Name], class)
		}
	}
	if err := addWhereConstraints(definition.WhereClause, append(append([]string(nil), names...), "Self"), constraints, structs, ifaces, bound); err != nil {
		return err
	}
	variables := shapeVariables(names, constraints)
	pattern := typeCallableShape(definition.TargetType, variables, structs, ifaces, 0)
	if len(constraints["Self"]) != 0 {
		pattern.requires = cloneRequirements(pattern.requires)
		for _, class := range constraints["Self"] {
			pattern.requires[class] = true
		}
	}
	impl.pattern, impl.generic = &pattern, len(names) != 0
	return nil
}

func cloneRequirements(classes map[string]bool) map[string]bool {
	result := make(map[string]bool, len(classes))
	for class := range classes {
		result[class] = true
	}
	return result
}

func implementationRequirementsContain(have, required map[string]bool) bool {
	for class := range required {
		found := have[class]
		for candidate := range have {
			found = found || ifaceExtends(candidate, class)
			if iface := allIfaces[candidate]; iface != nil {
				found = found || interfaceProvides(iface, class)
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func implementationPatternContains(narrow, broad callableShape) bool {
	return implementationPatternBinds(narrow, broad, map[string]callableShape{})
}

func implementationPatternBinds(narrow, broad callableShape, bound map[string]callableShape) bool {
	if broad.wild {
		if broad.variable != "" {
			if previous, exists := bound[broad.variable]; exists && !sameImplementationPattern(previous, narrow) {
				return false
			}
			bound[broad.variable] = narrow
		}
		return !narrow.wild || implementationRequirementsContain(narrow.requires, broad.requires)
	}
	if narrow.wild || !implementationRequirementsContain(narrow.requires, broad.requires) {
		return false
	}
	if narrow.concrete != nil && broad.concrete != nil {
		return unionTargetContains(*broad.concrete, *narrow.concrete)
	}
	if narrow.constructor == "" || narrow.constructor != broad.constructor || len(narrow.children) != len(broad.children) {
		return false
	}
	for i := range narrow.children {
		if !implementationPatternBinds(narrow.children[i], broad.children[i], bound) {
			return false
		}
	}
	return true
}

func sameImplementationPattern(a, b callableShape) bool {
	if a.wild || b.wild {
		return a.wild && b.wild && a.variable == b.variable
	}
	if a.concrete != nil && b.concrete != nil {
		return a.concrete.same(*b.concrete)
	}
	if a.constructor == "" || a.constructor != b.constructor || len(a.children) != len(b.children) {
		return false
	}
	for i := range a.children {
		if !sameImplementationPattern(a.children[i], b.children[i]) {
			return false
		}
	}
	return true
}

// Select within an interface before its methods join the ordinary callable
// pool. Other interfaces, inherent methods and UFCS retain their own rules.
// Incomparable implementations remain visible and produce ambiguity at use.
func mostSpecificImplementationMethods(methods []boundMethod) ([]boundMethod, error) {
	result := make([]boundMethod, 0, len(methods))
	for i, method := range methods {
		dominated := false
		for j, other := range methods {
			if i != j && method.iface.className == other.iface.className &&
				method.method.name == other.method.name && implementationMoreSpecific(other.iface, method.iface) {
				dominated = true
				break
			}
		}
		if !dominated {
			result = append(result, method)
		}
	}
	excluded := map[*ifaceLayout]bool{}
	for _, method := range result {
		if excluded[method.iface] {
			continue
		}
		var candidates []*ifaceLayout
		seen := map[*ifaceLayout]bool{}
		for _, other := range result {
			if method.iface.className == other.iface.className && !seen[other.iface] {
				seen[other.iface] = true
				candidates = append(candidates, other.iface)
			}
		}
		if len(candidates) > 1 {
			imported := onlyImportedImplementation(candidates)
			if imported == nil {
				return nil, ambiguousImplementations(method.iface.name, candidates)
			}
			for _, candidate := range candidates {
				excluded[candidate] = candidate != imported
			}
		}
	}
	return slices.DeleteFunc(result, func(method boundMethod) bool { return excluded[method.iface] }), nil
}

func ambiguousImplementations(name string, candidates []*ifaceLayout) error {
	labels := map[string]bool{}
	for _, candidate := range candidates {
		if candidate != nil && candidate.implementation != nil {
			impl := candidate.implementation
			labels[fmt.Sprintf("%s:%d (impl %s for %s)", impl.filename, lineOf(impl.definition), candidate.name, impl.target)] = true
		}
	}
	var ordered []string
	for label := range labels {
		ordered = append(ordered, label)
	}
	sort.Strings(ordered)
	return &ambiguousImplementationError{name: name, candidates: ordered}
}

type ambiguousImplementationError struct {
	name       string
	candidates []string
}

func (e *ambiguousImplementationError) Error() string {
	return fmt.Sprintf("ambiguous implementation of %s; candidates: %s; hide a conflicting import or call a named implementation explicitly", e.name, strings.Join(e.candidates, ", "))
}
