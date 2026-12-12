package graal

import "encoding/binary"

const callProfilesClass = "able/prog/CallProfiles"

// Expose stable primitive arguments to the JIT with a guarded MethodHandle.
// Eligibility uses primitive signatures and control flow, never nominal names.
func profileStaticMethods(pool *constPool, methods []methodInfo) ([]methodInfo, error) {
	result := make([]methodInfo, 0, len(methods))
	for _, method := range methods {
		args, ret := mustParseDesc(method.desc)
		if !method.loops || method.abstract || method.access&0x0008 == 0 || method.access&0x0120 != 0 || len(args) != 1 || args[0].kind != vtLong {
			result = append(result, method)
			continue
		}
		body := method
		body.name = "$profileBody$" + method.name
		body.access = method.access&^0x0007 | 0x1000 // package synthetic; retain static.
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtLong})
		a.lload(0)
		a.invokeDynamicIndex(pool.profileCallIndex(body.name, body.desc, body.pairedLoops), method.desc)
		if ret == nil {
			a.retV()
		} else {
			switch ret.kind {
			case vtLong:
				a.lreturn()
			case vtInt:
				a.ireturn()
			case vtFloat, vtDouble:
				a.floatReturn(*ret)
			default:
				a.areturn()
			}
		}
		wrapper, err := a.finish(method.access, method.name, method.desc)
		if err != nil {
			return nil, err
		}
		result = append(result, wrapper, body)
	}
	return result, nil
}

func (p *constPool) profileCallIndex(body, desc string, paired bool) int {
	return p.profileTargetIndex(programClass, body, desc, paired)
}

func (p *constPool) profileTargetIndex(owner, body, desc string, paired bool) int {
	ref := p.methodRef(owner, body, desc)
	var handle [3]byte
	handle[0] = 6 // REF_invokeStatic, resolved with the program's own lookup.
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	target := p.addRefs(15, append([]byte(nil), handle[:]...), 1, ref)
	ref = p.methodRef(callProfilesClass, "bootstrap", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/invoke/MethodHandle;I)Ljava/lang/invoke/CallSite;")
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	bootstrap := len(p.bootstraps)
	variant := int32(0)
	if paired {
		variant = 1
	}
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{target, p.intIndex(variant)}})
	var data [4]byte
	binary.BigEndian.PutUint16(data[:2], uint16(bootstrap))
	natIndex := p.nameAndType("profile", desc)
	binary.BigEndian.PutUint16(data[2:], uint16(natIndex))
	return p.addRefs(18, data[:], 1, natIndex)
}
