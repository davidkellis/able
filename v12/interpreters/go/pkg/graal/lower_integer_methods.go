package graal

func (g *gen) emitWidthIntegerMethod(typ valType, mode, op string) (valType, error) {
	g.integerShape(typ)
	operation := map[string]int{"add": 0, "sub": 1, "mul": 2}[op]
	g.a.iconst(operation)
	if mode != "checked" {
		g.a.invoke(0xb8, "able/prog/Numerics", mode, "(JJIZI)J", false)
		return typ, nil
	}
	g.a.invoke(0xb8, "able/prog/Numerics", "checked", "(JJIZI)Ljava/lang/Long;", false)
	input := append([]vinfo(nil), g.a.stack...)
	empty, done := g.fresh("checked_empty"), g.fresh("checked_done")
	g.a.dup()
	g.a.ifNull(empty)
	g.a.invoke(0xb6, "java/lang/Long", "longValue", "()J", true)
	g.makeSuccess(outcomeType(kindOption, typ))
	result := append([]vinfo(nil), g.a.stack...)
	g.a.gotoLabel(done)
	g.a.setStack(input)
	g.a.label(empty)
	g.a.popCat1()
	g.makeNil(outcomeType(kindOption, typ))
	g.a.setStack(result)
	g.a.label(done)
	return outcomeType(kindOption, typ), nil
}
