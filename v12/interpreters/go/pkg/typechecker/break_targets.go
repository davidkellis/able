package typechecker

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// breakTarget is a loop or breakpoint being checked, with the values that
// break statements have supplied to it so far (spec 8.3.3, 8.3.5).
type breakTarget struct {
	label    string // of a breakpoint
	loop     bool
	ends     bool // a loop that can complete without a break, with void
	barrier  bool // a function body: an unlabeled break cannot leave it
	expected Type
	sources  []ast.Node
	values   []ast.Expression
	types    []Type
}

// record notes a value supplied at source. A body checked again (a lambda that
// gains its context) replaces what its first check supplied.
func (t *breakTarget) record(source ast.Node, value ast.Expression, typ Type) {
	if at := slices.Index(t.sources, source); at >= 0 {
		t.types[at] = typ
		return
	}
	t.sources = append(t.sources, source)
	t.values = append(t.values, value)
	t.types = append(t.types, typ)
}

func (c *Checker) pushLoop(expected Type, ends bool) {
	c.breakTargets = append(c.breakTargets, &breakTarget{loop: true, ends: ends, expected: expected})
}

func (c *Checker) pushBreakpoint(label string, expected Type) {
	c.breakTargets = append(c.breakTargets, &breakTarget{label: label, expected: expected})
}

func (c *Checker) popBreakTarget() *breakTarget {
	last := len(c.breakTargets) - 1
	target := c.breakTargets[last]
	c.breakTargets = c.breakTargets[:last]
	return target
}

// enterFunctionBody hides the enclosing loops from a nested function's body.
// Its labeled breaks may still leave an enclosing breakpoint.
func (c *Checker) enterFunctionBody() func() {
	c.breakTargets = append(c.breakTargets, &breakTarget{barrier: true})
	return func() { c.popBreakTarget() }
}

// enterTaskBody hides every enclosing target: break cannot cross `spawn`
// (spec 8.3.3).
func (c *Checker) enterTaskBody() func() {
	saved := c.breakTargets
	c.breakTargets = nil
	return func() { c.breakTargets = saved }
}

func (c *Checker) enclosingLoop() *breakTarget {
	for i := len(c.breakTargets) - 1; i >= 0; i-- {
		if c.breakTargets[i].barrier {
			return nil
		}
		if c.breakTargets[i].loop {
			return c.breakTargets[i]
		}
	}
	return nil
}

func (c *Checker) enclosingBreakpoint(label string) *breakTarget {
	for i := len(c.breakTargets) - 1; i >= 0; i-- {
		if target := c.breakTargets[i]; !target.loop && !target.barrier && target.label == label {
			return target
		}
	}
	return nil
}

// breakTargetType unifies the values a loop or breakpoint can evaluate to by
// the rules for if branches (spec 8.3.3).
func (c *Checker) breakTargetType(target *breakTarget) ([]Diagnostic, Type) {
	types := target.types
	if slices.ContainsFunc(types, isUnknownType) {
		return nil, UnknownType{} // a value that is not determined here
	}
	contextual := target.expected != nil && !isUnknownType(target.expected)
	var diags []Diagnostic
	if !contextual {
		types, diags = c.adoptBranchSiblings(target.values, types, nil)
	}
	if target.ends {
		types = append(slices.Clone(types), StructType{StructName: "void"})
	}
	if contextual && len(types) != 0 && !slices.ContainsFunc(types, func(typ Type) bool {
		return !c.typeAssignableInExpectedContext(typ, target.expected)
	}) {
		return diags, target.expected
	}
	return diags, buildUnionType(c.withoutOpenDuplicates(types)...)
}

// withinTargets checks a body whose declaration is elsewhere: its breaks see
// the targets around the declaration.
func (c *Checker) withinTargets(targets []*breakTarget) func() {
	saved := c.breakTargets
	c.breakTargets = slices.Clone(targets)
	return func() { c.breakTargets = saved }
}

func cloneBreakTargets(targets []*breakTarget) []*breakTarget {
	cloned := make([]*breakTarget, len(targets))
	for i, target := range targets {
		copied := *target
		copied.sources = slices.Clone(target.sources)
		copied.values = slices.Clone(target.values)
		copied.types = slices.Clone(target.types)
		cloned[i] = &copied
	}
	return cloned
}
