package graal

import "able/interpreter-go/pkg/ast"

func runtimeSourceFlag(flags []bool) bool { return len(flags) > 0 && flags[0] }

// A runtime definition owns its body, while ordinary imported packages retain
// their static realm. Reading/binding a result never strips its Error value.
func (g *gen) inDynamicRealm() bool {
	return g.fn != nil && g.fn.home != nil && g.fn.home.dynamicSource
}

// Only contexts requiring a concrete operand request this runtime projection.
// The logical indexed Result and its inspectable storage remain unchanged.
func (g *gen) dynamicOperandType(value valType) valType {
	if g.inDynamicRealm() {
		for value.kind == kindResult && value.elem != nil {
			value = *value.elem
		}
	}
	return value
}

// Dynamic code is unchecked (spec 6.10), so an operator, field read or
// payload method call applies to the runtime value of a `?T` or `!T` operand
// and fails when it is nil or an Error. Static code never gets here: the
// checker rejects nullable operands (spec 4.6.2). Call arguments and
// assignments keep the declared type, so overload selection is unchanged.
func (g *gen) dynamicOperatorType(value valType) valType {
	if g.inDynamicRealm() {
		for (value.kind == kindResult || value.kind == kindOption) && value.elem != nil {
			value = *value.elem
		}
	}
	return value
}

func (g *gen) emitDynamicOperandExpr(expr ast.Expression) (valType, error) {
	typ, err := g.emitExpr(expr)
	if err != nil {
		return valType{}, err
	}
	return g.emitDynamicOperand(typ, expr)
}

func (g *gen) emitDynamicOperand(value valType, at ast.Node) (valType, error) {
	view := g.dynamicOperatorType(value)
	if view.same(value) {
		return value, nil
	}
	return view, g.coerce(value, view, at)
}

// Use the shared nominal/primitive semantic encoding for a checked cold edge.
// Incompatible runtime alternatives fail when used, not while defining code.
func (g *gen) emitDynamicProjection(got, want valType, at ast.Node) error {
	if err := g.emitSemanticValue(got); err != nil {
		return err
	}
	return g.projectSemanticValue(want, at)
}

// fitArgument checks the type of an emitted argument. Runtime-defined code is
// not checked statically: there the value is tested and a misfit raises a
// MatchError at the call (spec 5.1).
func (g *gen) fitArgument(got, want valType, arg ast.Expression, index int) error {
	if g.assignable(got, want) {
		return nil
	}
	if g.inDynamicRealm() {
		return g.emitDynamicProjection(got, want, arg)
	}
	return g.fail(arg, "argument %d has the wrong type", index+1)
}

// openArguments repeats a search for a member call in runtime-defined code,
// where no candidate fits the static types of the arguments, for a candidate
// that the values may fit.
func (g *gen) openArguments(search func() (*callableCandidate, bool, error)) (*callableCandidate, bool, error) {
	candidate, found, err := search()
	if candidate != nil || !g.inDynamicRealm() || g.openArgumentSearch {
		return candidate, found, err
	}
	g.openArgumentSearch = true
	defer func() { g.openArgumentSearch = false }()
	if open, _, failure := search(); failure == nil && open != nil {
		return open, true, nil
	}
	return candidate, found, err
}
