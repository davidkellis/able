package graal

import "strings"

// The JVM interface can erase an optional/result parameter's element type.
// Specializations and semantic carriers must retain the complete signature.
func callableSpecializationKey(typ valType) string {
	shape := callableABIShape(functionShape(typ))
	parts := []string{foreignTypeIdentity(typ, map[string]bool{})}
	for _, parameter := range shape.params {
		parts = append(parts, typeIdentity(parameter))
	}
	parts = append(parts, typeIdentity(shape.ret))
	return strings.ReplaceAll(typ.class, "/", "_") + "_signature_" + foreignIdentity(parts)
}
