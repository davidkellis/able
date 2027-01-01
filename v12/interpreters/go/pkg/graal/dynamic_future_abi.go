package graal

import "encoding/base64"

// An erased FutureTask descriptor does not prove its payload type or loader
// identity. The linker checks both once, then installs the direct handle call.
func dynamicFutureTag(typ valType) string {
	payload := futurePayloadABI(typ.futureResult())
	identity := foreignIdentity([]string{foreignTypeIdentity(typ, map[string]bool{}), dictionarySpecKey(typ)})
	classes := foreignSlotClasses(ifaceMethod{params: []valType{payload}})
	return "future:" + identity + ":" + base64.RawURLEncoding.EncodeToString([]byte(classes))
}
