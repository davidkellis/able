package graal

import "encoding/binary"

func (p *constPool) dynamicSpawnIndex(desc, request string) int {
	ref := p.methodRef(dynamicSpawnsClass, "bootstrap", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;)Ljava/lang/invoke/CallSite;")
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	bootstrap := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{p.stringIndex(request)}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
	natIndex := p.nameAndType("prepare", desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	return p.addRefs(18, body[:], 1, natIndex)
}
