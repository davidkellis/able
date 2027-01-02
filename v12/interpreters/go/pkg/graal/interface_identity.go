package graal

import (
	"crypto/sha256"
	"encoding/hex"
)

// A returned existential retains its interface identity even when the consumer
// has not imported a source-level spelling for that interface.
var allIfaces map[string]*ifaceLayout

func interfaceMethodJVM(method ifaceMethod) string {
	if method.specialization == "" && method.slot != "" {
		return method.slot
	}
	if method.specialization == "" {
		return method.declaredName()
	}
	digest := sha256.Sum256([]byte(method.specialization))
	return method.declaredName() + "$" + hex.EncodeToString(digest[:16])
}

func interfaceLayoutForClass(ifaces map[string]*ifaceLayout, class string) *ifaceLayout {
	if iface := allIfaces[class]; iface != nil { // of all but the built-in Error
		if own := ifaces[iface.name]; own != nil && own.className == class {
			return own
		}
		return iface
	}
	for _, iface := range ifaces {
		if iface.className == class {
			return iface
		}
	}
	return nil
}
