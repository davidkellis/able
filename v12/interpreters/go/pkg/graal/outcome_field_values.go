package graal

// An open value keeps its actual nil/Error alternative. The producer marks
// enclosing sums so handling an indexed Future does not observe its payload.
func (g *gen) dispatchFieldOutcome(success, failure func(valType) error) error {
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	g.a.invoke(0xb6, fieldValueClass, "outcomeValue", "()"+fieldValueType().descriptor(), true)
	entry := append([]vinfo(nil), g.a.locals...)
	nilValue, present := g.fresh("open_outcome_nil"), g.fresh("open_outcome_value")
	g.a.dup()
	g.a.getfield(fieldValueClass, "kind", "I")
	g.a.iconst(6)
	g.a.ifIcmp(0x9f, nilValue)
	g.a.dup()
	g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
	g.a.instanceof(errorClass)
	g.a.ifBranch(0x99, present)
	g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
	g.a.checkcast(errorClass)
	if err := failure(errorType()); err != nil {
		return err
	}
	g.a.setStack(append(append([]vinfo(nil), prefix...), fieldValueType().vinfo()))
	g.a.locals = append([]vinfo(nil), entry...)
	g.a.label(nilValue)
	g.a.popCat1()
	g.a.aconstNull()
	g.a.checkcast("java/lang/Object")
	if err := failure(nilType()); err != nil {
		return err
	}
	g.a.setStack(append(prefix, fieldValueType().vinfo()))
	g.a.locals = append([]vinfo(nil), entry...)
	g.a.label(present)
	return success(fieldValueType())
}
