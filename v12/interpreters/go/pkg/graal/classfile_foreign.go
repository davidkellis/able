package graal

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

func (p *constPool) foreignInterfaceAdaptIndex(identity, scope, slots, target, caller, desc string) int {
	if p.dynamic == nil {
		p.dynamic = map[string]int{}
	}
	key := "$adapt$" + identity + "\x00" + scope + "\x00" + slots + "\x00" + target + "\x00" + caller + desc
	if index, known := p.dynamic[key]; known {
		return index
	}
	bootstrap := "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Class;Ljava/lang/Class;)Ljava/lang/invoke/CallSite;"
	ref := p.methodRef("able/prog/ForeignInterfaceAdapters", "bootstrap", bootstrap)
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	index := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{
		p.stringIndex(identity), p.stringIndex(scope), p.stringIndex(slots), p.classIndex(target), p.classIndex(caller),
	}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(index))
	natIndex := p.nameAndType("$adapt", desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	constant := p.addRefs(18, body[:], 1, natIndex)
	p.dynamic[key] = constant
	return constant
}

// Import visibility is monotonic. Link its effect at the first executed use,
// then expose an empty stable target instead of repeating runtime map writes.
// An import at package level stands before everything the program does, so its
// names are looked up where they are used. One in a block (checked, with its
// names in pkg) fails where it stands.
func (p *constPool) dynamicImportIndex(scope, pkg string, checked bool) int {
	if p.dynamic == nil {
		p.dynamic = map[string]int{}
	}
	key := fmt.Sprintf("$import$%t%s\x00%s", checked, scope, pkg)
	if index, known := p.dynamic[key]; known {
		return index
	}
	class, bootstrap := foreignInterfacesClass, "bootstrapImport"
	if checked {
		class, bootstrap = "able/prog/DynImports", "bootstrap"
	}
	ref := p.methodRef(class, bootstrap, dynBootstrapDesc)
	var handle [3]byte
	handle[0] = 6 // REF_invokeStatic
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	method := bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{p.stringIndex(scope), p.stringIndex(pkg)}}
	index := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, method)
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(index))
	natIndex := p.nameAndType("$import", "()V")
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	constant := p.addRefs(18, body[:], 1, natIndex)
	p.dynamic[key] = constant
	return constant
}

func (p *constPool) supplementalProofIndex(actual, identity, scope string) int {
	if p.dynamic == nil {
		p.dynamic = map[string]int{}
	}
	key := "$supplemental$" + actual + "\x00" + identity + "\x00" + scope
	if index, known := p.dynamic[key]; known {
		return index
	}
	descriptor := "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/Class;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/invoke/CallSite;"
	ref := p.methodRef("able/prog/InterfaceProofSites", "bootstrap", descriptor)
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	index := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{p.classIndex(actual), p.stringIndex(identity), p.stringIndex(scope)}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(index))
	natIndex := p.nameAndType("$supplemental", "()Z")
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	constant := p.addRefs(18, body[:], 1, natIndex)
	p.dynamic[key] = constant
	return constant
}

func (p *constPool) foreignInterfaceCallIndex(slot int, descriptor string) int {
	if p.dynamic == nil {
		p.dynamic = map[string]int{}
	}
	name := "$foreign$" + strconv.Itoa(slot)
	key := name + descriptor
	if index, known := p.dynamic[key]; known {
		return index
	}
	bootstrap := "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;)Ljava/lang/invoke/CallSite;"
	ref := p.methodRef("able/prog/ForeignInterfaceCalls", "bootstrap", bootstrap)
	var handle [3]byte
	handle[0] = 6 // REF_invokeStatic
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	method := bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref)}
	index := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, method)
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(index))
	natIndex := p.nameAndType(name, descriptor)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	constant := p.addRefs(18, body[:], 1, natIndex)
	p.dynamic[key] = constant
	return constant
}

func (p *constPool) foreignInterfaceCaptureIndex(identity, desc string) int {
	if p.dynamic == nil {
		p.dynamic = map[string]int{}
	}
	key := "$captures$" + identity + desc
	if index, known := p.dynamic[key]; known {
		return index
	}
	bootstrap := "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;)Ljava/lang/invoke/CallSite;"
	ref := p.methodRef("able/prog/ForeignInterfaceAdapters", "bootstrapCaptured", bootstrap)
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	index := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{p.stringIndex(identity)}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(index))
	natIndex := p.nameAndType("$captures", desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	constant := p.addRefs(18, body[:], 1, natIndex)
	p.dynamic[key] = constant
	return constant
}
