package graal

import "encoding/binary"

const semanticTextLinkerClass = "able/prog/SemanticTextLinker"

// A nominal codec names its producer formatter without taking a class-file
// dependency on producer Program code. The constant site belongs to that codec's
// original loader, so verified native layouts can still be shared unchanged.
func (g *gen) semanticTextConstant(typ valType, standalone bool) (binding, error) {
	class, err := g.ensureSemanticPacker(typ)
	if err != nil {
		return binding{}, err
	}
	a, p := g.a, g.a.pool
	desc := "()L" + semanticTextClass + ";"
	ref := p.methodRef(semanticTextLinkerClass, "bootstrap", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;)Ljava/lang/invoke/CallSite;")
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	bootstrap := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{p.stringIndex(class)}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
	natIndex := p.nameAndType("$text", desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	a.invokeDynamicIndex(p.addRefs(18, body[:], 1, natIndex), desc)
	slot := g.fieldTransportSlot(nilType(), standalone)
	a.astore(slot.slot, semanticTextClass)
	return slot, nil
}
