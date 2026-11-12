package graal

import "able/interpreter-go/pkg/ast"

// A concrete carrier can acquire visible proofs after this artifact was built.
// Keep the original typed path while its proof inventory remains sufficient.
func (g *gen) adaptNominalInterface(value, target valType, at ast.Node, runtimeProof bool) error {
	saved := g.fieldTransportSlot(value, true)
	g.store(saved.slot, value)
	base := append([]vinfo(nil), g.a.stack...)
	locals := append([]vinfo(nil), g.a.locals...)
	local, done := g.fresh("adapt_nominal_local"), g.fresh("adapt_nominal_done")
	g.a.invokeDynamicIndex(g.a.pool.supplementalProofIndex(value.class, foreignInterfaceIdentity(allIfaces[target.class]), g.foreignAdapterScope()), "()Z")
	g.a.ifBranch(0x99, local)
	g.load(saved.slot, value)
	if err := g.emitSemanticValue(value); err != nil {
		return err
	}
	g.a.invoke(0xb8, g.foreignInterfaceBridge(target), "adapt", methodDesc([]valType{fieldValueType()}, outcomeType(kindOption, target)), false)
	g.a.gotoLabel(done)
	g.a.setStack(base)
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(local)
	g.load(saved.slot, value)
	if err := g.adaptDirectInterface(value, target, at, runtimeProof); err != nil {
		return err
	}
	g.a.setStack(append(base, outcomeType(kindOption, target).vinfo()))
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(done)
	return nil
}
