package graal

import (
	"encoding/binary"
	"sort"
	"strings"
)

// Static package instances are shared across independently compiled dynamic
// consumers. Dynamic declarations keep their existing generation-owned cells.
func nativeModuleKey(scope *globalScope) string {
	if scope == nil || scope.dynamic || scope.home == nil || scopedProgram == nil {
		return ""
	}
	// Reparsed helpers may see the producing dynamic entry as a static scope.
	// Its original owner still supplies native fields or namespace cells.
	if scopedProgram.Dynamic && scope.home.full == scopedProgram.Entry {
		return ""
	}
	for _, module := range scopedProgram.Modules {
		if module.Name == scope.home.full && len(module.Files) != 0 {
			// This canonical package lives within the actual execution capability.
			// Comment edits or new source files do not create a second package.
			return module.Name
		}
	}
	return ""
}

func (p *constPool) moduleGlobalIndex(field *globalField, write bool) (int, bool) {
	key := nativeModuleKey(field.owner)
	if key == "" {
		return 0, false
	}
	desc, operation := "()"+field.typ.descriptor(), "read"
	if write {
		desc, operation = "("+field.typ.descriptor()+")V", "write"
	}
	ref := p.methodRef("able/prog/NativeModules", "bootstrap", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/invoke/CallSite;")
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	bootstrap := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{p.stringIndex(key), p.stringIndex(field.name)}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
	natIndex := p.nameAndType(operation, desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	return p.addRefs(18, body[:], 1, natIndex), true
}

func emitNativeModuleInitialization(a *assembler, init *fnSig) bool {
	scope := init.home.types.globals
	key := nativeModuleKey(scope)
	if key == "" {
		return false
	}
	var records []string
	for _, field := range globalFields {
		if field.owner == scope && field.dynamic == nil {
			records = append(records, field.name+"\t"+field.jvm+"\t"+foreignTypeIdentity(field.typ, map[string]bool{}))
		}
	}
	sort.Strings(records)
	a.invoke(0xb8, "java/lang/invoke/MethodHandles", "lookup", "()Ljava/lang/invoke/MethodHandles$Lookup;", false)
	a.ldcString(key)
	a.ldcString(init.jvm)
	a.ldcString(strings.Join(records, "\n"))
	a.invoke(0xb8, "able/prog/NativeModules", "initialize", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V", false)
	return true
}
