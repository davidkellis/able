package graal

import "able/interpreter-go/pkg/ast"

// A module can re-export an inherent function through a value binding. Count
// that one declaration once, but retain the binding load and its initialization
// check. A mutable alias or an initializer that can select another value does
// not establish identity with the inherent declaration.
func (g *gen) stableMethodReexport(candidate *callableCandidate) *methodTarget {
	closure := candidate.closure
	if closure == nil || closure.plan == nil || closure.plan.method == nil || activeGlobals == nil {
		return nil
	}
	field := activeGlobals.byID[closure.name]
	if field == nil || field.decl == nil || field.owner == nil || field.owner.home == nil || field.owner.home.ast == nil {
		return nil
	}
	initializer, ok := field.decl.Right.(*ast.Identifier)
	if !ok || field.owner.byID[initializer.Name] != nil || field.owner.byName[initializer.Name] != nil {
		return nil
	}
	target := closure.plan.method.target
	visible := false
	for _, method := range field.owner.methodNames[initializer.Name] {
		visible = visible || method == target
	}
	if !visible || field.owner.reassignedGlobal(field) {
		return nil
	}
	return target
}

// Binding resolution has already given each global a distinct ID. Index
// writes once per defining module, including writes inside nested functions.
func (s *globalScope) reassignedGlobal(field *globalField) bool {
	if s.reassigned == nil {
		s.reassigned = make(map[*globalField]bool)
		ast.Walk(s.home.ast, func(node ast.Node) bool {
			if assignment, ok := node.(*ast.AssignmentExpression); ok {
				for _, name := range globalPatternNames(assignment.Left) {
					if target := s.byID[name.Name]; target != nil && assignment != target.decl {
						s.reassigned[target] = true
					}
				}
			}
			return true
		})
	}
	return s.reassigned[field]
}

func (g *gen) appendLexicalCandidate(candidates []*callableCandidate, candidate *callableCandidate) []*callableCandidate {
	if target := g.stableMethodReexport(candidate); target != nil {
		retained := candidates[:0]
		for _, existing := range candidates {
			if existing.declaration == target {
				candidate.inherent = existing.inherent
				candidate.patterns, candidate.generic = existing.patterns, existing.generic
			} else {
				retained = append(retained, existing)
			}
		}
		candidates = retained
	}
	return append(candidates, candidate)
}
