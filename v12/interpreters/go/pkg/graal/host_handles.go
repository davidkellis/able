package graal

const hostHandlesClass = "able/prog/HostHandles"

func hostHandleType(name string) valType {
	return valType{kind: kindHostHandle, class: hostHandlesClass + "$" + name}
}

func hostHandleName(typ valType) string {
	if typ.same(hostHandleType("IoHandle")) {
		return "IoHandle"
	}
	return "ProcHandle"
}
