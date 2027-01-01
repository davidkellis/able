package graal

import (
	"sort"

	"able/interpreter-go/pkg/ast"
)

// matchedByClause reports a struct or array pattern in a declaration, assignment or
// condition whose subject has an open type that can hold any: an
// interface value, or one from code loaded at run time. What it is,
// and whether it has the parts, shows only when the code runs, so the pattern
// is tested as a match clause is, and its names are written once it matched.
func (g *gen) matchedByClause(pattern ast.Pattern, subject valType) bool {
	p, fields := pattern.(*ast.StructPattern)
	open := false
	for _, alternative := range patternAlternatives(subject) {
		switch alternative.kind {
		case kindFieldValue:
			open = true
		case kindInterface:
			if !fields {
				open = true
				continue
			}
			if _, _, found, err := g.patternInterfaceMember(p, alternative); found || err != nil {
				return false
			}
			open = open || p.StructType == nil || p.StructType.Name == ""
		case kindStruct:
			if fields && g.structPatternFits(p, alternative) {
				return false // narrows to this member
			}
		case kindArray:
			if !fields {
				return false
			}
		}
	}
	return open
}

func (g *gen) declareMatched(p ast.Pattern, subject valType, seen map[string]bool) (int, error) {
	bindings, before := g.bindings, g.patBind
	g.bindings, g.patBind = make(map[string]binding, len(bindings)), map[ast.Pattern]binding{}
	for name, bound := range bindings {
		g.bindings[name] = bound
	}
	err := g.scanPattern(p, subject)
	staged := g.patBind
	g.bindings, g.patBind = bindings, before
	if err != nil {
		return 0, err
	}
	var names []*ast.Identifier
	for pattern, bound := range staged {
		g.patBind[pattern] = bound
		if name, ok := pattern.(*ast.Identifier); ok && name.Name != "_" {
			names = append(names, name)
		}
	}
	sort.Slice(names, func(i, j int) bool { return staged[names[i]].slot < staged[names[j]].slot })
	total := 0
	for _, name := range names {
		added, err := g.declareName(name.Name, staged[name].typ, name, seen)
		if err != nil {
			return 0, err
		}
		total += added
	}
	if g.matchedPatterns == nil {
		g.matchedPatterns = map[ast.Pattern][]*ast.Identifier{}
	}
	g.matchedPatterns[p] = names
	return total, nil
}

func (g *gen) commitMatched(names []*ast.Identifier) error {
	for _, name := range names {
		if err := g.commitPattern(name, g.patBind[name]); err != nil {
			return err
		}
	}
	return nil
}
