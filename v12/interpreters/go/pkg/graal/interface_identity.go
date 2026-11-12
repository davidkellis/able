package graal

import (
	"crypto/sha256"
	"encoding/hex"
)

// A returned existential retains its interface identity even when the consumer
// has not imported a source-level spelling for that interface.
var allIfaces map[string]*ifaceLayout

func interfaceMethodJVM(method ifaceMethod) string {
	if method.specialization == "" {
		return method.name
	}
	digest := sha256.Sum256([]byte(method.specialization))
	return method.name + "$" + hex.EncodeToString(digest[:16])
}

func interfaceLayoutForClass(ifaces map[string]*ifaceLayout, class string) *ifaceLayout {
	for _, iface := range ifaces {
		if iface.className == class {
			return iface
		}
	}
	return allIfaces[class]
}
