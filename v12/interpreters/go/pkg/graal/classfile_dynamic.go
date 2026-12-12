package graal

import (
	"bytes"
	"encoding/binary"
)

type bootstrapMethod struct {
	handle int
	args   []int
}

const dynBootstrapDesc = "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/invoke/CallSite;"

func (p *constPool) dynamicCallIndex(pkg, name, desc string) int {
	return p.dynamicConsumerIndex(pkg, name, desc, "call")
}

func (p *constPool) dynamicConsumerIndex(pkg, name, desc, mode string, request ...string) int {
	if p.dynamic == nil {
		p.dynamic = map[string]int{}
	}
	key := pkg + "." + name + desc + ":" + mode
	if len(request) != 0 {
		key += ":" + request[0]
	}
	if idx, ok := p.dynamic[key]; ok {
		return idx
	}
	bootstrapName, bootstrapDesc := "bootstrap", dynBootstrapDesc
	if len(request) != 0 {
		bootstrapName = "bootstrapGeneric"
		bootstrapDesc = "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/invoke/CallSite;"
	}
	ref := p.methodRef(dynClass, bootstrapName, bootstrapDesc)
	var handle [3]byte
	handle[0] = 6 // REF_invokeStatic
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	method := bootstrapMethod{
		handle: p.addRefs(15, handle[:], 1, ref),
		args:   []int{p.stringIndex(pkg), p.stringIndex(name)},
	}
	if len(request) != 0 {
		method.args = append(method.args, p.stringIndex(request[0]))
	}
	bootstrap := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, method)
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
	callName := "call"
	if mode != "call" {
		callName = "$able$" + mode
	}
	natIndex := p.nameAndType(callName, desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	idx := p.addRefs(18, body[:], 1, natIndex)
	p.dynamic[key] = idx
	return idx
}

func (a *assembler) invokeDynamic(pkg, name, desc string) {
	a.invokeDynamicIndex(a.pool.dynamicCallIndex(pkg, name, desc), desc)
}

func (a *assembler) invokeDynamicIndex(index int, desc string) {
	args, ret := mustParseDesc(desc)
	for i := len(args) - 1; i >= 0; i-- {
		a.pop(args[i].kind)
	}
	a.insnIndex(0xba, index)
	a.u8(0)
	a.u8(0)
	if ret != nil {
		a.push(*ret)
	}
}

// Collect the attribute before serializing the pool: its name is a constant.
func (p *constPool) bootstrapAttribute() []byte {
	if len(p.bootstraps) == 0 {
		return nil
	}
	var body bytes.Buffer
	writeU2(&body, uint16(len(p.bootstraps)))
	for _, method := range p.bootstraps {
		writeU2(&body, uint16(method.handle))
		writeU2(&body, uint16(len(method.args)))
		for _, arg := range method.args {
			writeU2(&body, uint16(arg))
		}
	}
	var attr bytes.Buffer
	writeU2(&attr, uint16(p.utf8Index("BootstrapMethods")))
	writeU4(&attr, uint32(body.Len()))
	attr.Write(body.Bytes())
	return attr.Bytes()
}

// stringConcat emits a java.lang.invoke.StringConcatFactory call site. In
// the recipe, \x01 marks each argument of desc in order.
func (a *assembler) stringConcat(recipe, desc string) {
	p := a.pool
	if p.dynamic == nil {
		p.dynamic = map[string]int{}
	}
	key := "\x00concat:" + recipe + "\x00" + desc
	idx, ok := p.dynamic[key]
	if !ok {
		ref := p.methodRef("java/lang/invoke/StringConcatFactory", "makeConcatWithConstants", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;[Ljava/lang/Object;)Ljava/lang/invoke/CallSite;")
		var handle [3]byte
		handle[0] = 6 // REF_invokeStatic
		binary.BigEndian.PutUint16(handle[1:], uint16(ref))
		bootstrap := len(p.bootstraps)
		p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{p.stringIndex(recipe)}})
		var body [4]byte
		binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
		natIndex := p.nameAndType("makeConcatWithConstants", desc)
		binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
		idx = p.addRefs(18, body[:], 1, natIndex)
		p.dynamic[key] = idx
	}
	a.invokeDynamicIndex(idx, desc)
}
