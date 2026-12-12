package graal

import "encoding/binary"

type openCallableContext struct {
	request  string
	explicit bool
}

func (p *constPool) openSpawnIndex(desc string, context ...openCallableContext) int {
	bootstrapDesc := "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;)Ljava/lang/invoke/CallSite;"
	var args []int
	name := "prepare"
	if len(context) != 0 {
		bootstrapDesc = "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;)Ljava/lang/invoke/CallSite;"
		args = []int{p.stringIndex(context[0].request)}
		if context[0].explicit {
			name = "prepareGeneric"
		}
	}
	ref := p.methodRef("able/prog/OpenSpawn", "bootstrap", bootstrapDesc)
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	bootstrap := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: args})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
	natIndex := p.nameAndType(name, desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	return p.addRefs(18, body[:], 1, natIndex)
}

func (p *constPool) openCallIndex(desc string, context ...openCallableContext) int {
	bootstrapDesc := "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;)Ljava/lang/invoke/CallSite;"
	var args []int
	name := "call"
	if len(context) != 0 {
		bootstrapDesc = "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;)Ljava/lang/invoke/CallSite;"
		args = []int{p.stringIndex(context[0].request)}
		if context[0].explicit {
			name = "callGeneric"
		}
	}
	ref := p.methodRef("able/prog/OpenCalls", "bootstrap", bootstrapDesc)
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	bootstrap := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: args})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
	natIndex := p.nameAndType(name, desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	return p.addRefs(18, body[:], 1, natIndex)
}
