package graal

import "encoding/binary"

func (p *constPool) scopedCallIndex(desc, request string, prepare bool) int {
	ref := p.methodRef("able/prog/ScopedCalls", "bootstrap",
		"(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;)Ljava/lang/invoke/CallSite;")
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	bootstrap := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{p.stringIndex(request)}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
	operation := "call"
	if prepare {
		operation = "prepare"
	}
	natIndex := p.nameAndType(operation, desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	return p.addRefs(18, body[:], 1, natIndex)
}

// Scoped helpers keep typed accesses to the original Program's actual fields.
// They neither copy values into namespace slots nor replay initializers.
func (p *constPool) scopedGlobalIndex(field *globalField, write bool) int {
	desc, operation := "()"+field.typ.descriptor(), "read"
	if write {
		desc, operation = "("+field.typ.descriptor()+")V", "write"
	}
	return p.scopedNativeIndex(field.jvm, field.name, operation, desc)
}

func (p *constPool) scopedNativeIndex(jvm, name, operation, desc string) int {
	bootstrapDesc := "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/invoke/CallSite;"
	ref := p.methodRef("able/prog/ScopedGlobals", "bootstrap", bootstrapDesc)
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	bootstrap := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref),
		args: []int{p.stringIndex(jvm), p.stringIndex(name)}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
	natIndex := p.nameAndType(operation, desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	return p.addRefs(18, body[:], 1, natIndex)
}
