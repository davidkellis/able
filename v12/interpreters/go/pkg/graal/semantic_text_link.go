package graal

import "encoding/binary"

const semanticTextLinkerClass = "able/prog/SemanticTextLinker"

// A nominal codec names its producer formatter without taking a class-file
// dependency on producer Program code. The constant site belongs to that codec's
// original loader, so verified native layouts can still be shared unchanged.
func (g *gen) semanticTextConstant(typ valType, standalone bool) (binding, error) {
	context := *g
	context.nominalClass = ""
	class, err := context.ensureSemanticPacker(typ)
	if err != nil {
		return binding{}, err
	}
	if nativeImage {
		g.a.getstatic(class, "INSTANCE", "L"+class+";")
	} else {
		if g.nominalClass != "" {
			class = g.nameNominalView("text", typ, class)
		}
		g.a.linkGenerated("$text", "()L"+semanticTextClass+";", class)
	}
	slot := g.fieldTransportSlot(nilType(), standalone)
	g.a.astore(slot.slot, semanticTextClass)
	return slot, nil
}

// linkGenerated calls a constant that SemanticTextLinker links to a generated
// class: a formatter ("$text") or a projection of an open value ("$project").
func (a *assembler) linkGenerated(name, desc, class string) {
	p := a.pool
	ref := p.methodRef(semanticTextLinkerClass, "bootstrap", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;)Ljava/lang/invoke/CallSite;")
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	bootstrap := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{p.stringIndex(class)}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
	natIndex := p.nameAndType(name, desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	a.invokeDynamicIndex(p.addRefs(18, body[:], 1, natIndex), desc)
}
