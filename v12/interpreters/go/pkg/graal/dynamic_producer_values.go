package graal

import "encoding/binary"

// Each producer version supplies an immutable callable value. Linkage validates
// its signature and constructs the native facade once; hot lookups load it.
func (g *gen) emitProducerFunctionValue(fn *fnSig) (valType, error) {
	typ := funcType(fn.params, fn.ret)
	facade, err := g.semanticFunctionFacade(typ)
	if err != nil {
		return valType{}, err
	}
	return g.emitKernelOperation(func() (valType, error) {
		desc := "()" + typ.descriptor()
		g.a.invokeDynamicIndex(g.a.pool.producerValueIndex(fn, typ, facade, desc), desc)
		return typ, nil
	})
}

func (p *constPool) producerValueIndex(fn *fnSig, typ valType, facade, desc string) int {
	ref := p.methodRef("able/prog/DynLocals", "functionValue", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Class;)Ljava/lang/invoke/CallSite;")
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	index := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{p.stringIndex(fn.importedProducer.identity), p.stringIndex(fn.importedProducer.name), p.stringIndex(typeIdentity(typ)), p.stringIndex(dynamicFunctionABI(fn)), p.stringIndex(fn.desc), p.classIndex(facade)}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(index))
	natIndex := p.nameAndType("value", desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	return p.addRefs(18, body[:], 1, natIndex)
}
