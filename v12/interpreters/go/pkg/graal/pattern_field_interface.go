package graal

import "able/interpreter-go/pkg/ast"

// A nonconforming value misses this arm. Dictionary ambiguity and construction
// failures keep their ordinary errors, just as in dyn.as_interface.
func (g *gen) emitOpenInterfacePatternValue(target valType, at ast.Node, miss string, load func()) error {
	base := append([]vinfo(nil), g.a.stack...)
	load()
	if err := g.emitCheckedInterfaceAdaptation(fieldValueType(), target, at); err != nil {
		return err
	}
	present := g.fresh("field_interface_present")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x9a, present)
	g.a.popCat1()
	g.a.gotoLabel(miss)
	g.a.setStack(append(base, outcomeType(kindOption, target).vinfo()))
	g.a.label(present)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(target)
	return nil
}
