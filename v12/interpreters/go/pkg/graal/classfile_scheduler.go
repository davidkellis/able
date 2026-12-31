package graal

import "encoding/binary"

// A constant call site guarded by a JVM switch point lets Graal remove all
// budget updates before the first spawn. Invalidating that switch point also
// invalidates optimized code which relied on the single-task assumption.
func (a *assembler) pollingEnabled() {
	if nativeImage {
		a.invoke(0xb8, nativeTasksClass, "polling", "()Z", false)
		return
	}
	p := a.pool
	if p.dynamic == nil {
		p.dynamic = map[string]int{}
	}
	const key = "\x00scheduler_enabled"
	idx, ok := p.dynamic[key]
	if !ok {
		ref := p.methodRef(futuresClass, "bootstrapPoll", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;)Ljava/lang/invoke/CallSite;")
		var handle [3]byte
		handle[0] = 6 // REF_invokeStatic
		binary.BigEndian.PutUint16(handle[1:], uint16(ref))
		bootstrap := len(p.bootstraps)
		p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref)})
		var body [4]byte
		binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
		natIndex := p.nameAndType("pollingEnabled", "()Z")
		binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
		idx = p.addRefs(18, body[:], 1, natIndex)
		p.dynamic[key] = idx
	}
	a.insnIndex(0xba, idx)
	a.u8(0)
	a.u8(0)
	a.push(vinfo{kind: vtInt})
}
