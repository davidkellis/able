package graal

import (
	"encoding/binary"
	"strings"
)

// appendTypeFingerprint writes what distinguishes a type for typeKey: all of
// it except captured implementations, which only dictionarySpecKey names.
// Types are compared and named far more often than there are types, and the
// name of a function type is a digest of everything it mentions.
func appendTypeFingerprint(to []byte, typ valType) []byte {
	flags := byte(0)
	for i, set := range [...]bool{typ.unsigned, typ.character, typ.elem != nil, typ.variants != nil, typ.groups != nil} {
		if set {
			flags |= 1 << i
		}
	}
	to = append(to, byte(typ.kind), flags, byte(typ.integerBits), byte(typ.integerBits>>8))
	to = binary.AppendUvarint(to, uint64(len(typ.class)))
	to = append(to, typ.class...)
	if typ.elem != nil {
		to = appendTypeFingerprint(to, *typ.elem)
	}
	for _, list := range [...][]valType{typ.arguments, typ.variants, typ.groups} {
		to = binary.AppendUvarint(to, uint64(len(list)))
		for _, member := range list {
			to = appendTypeFingerprint(to, member)
		}
	}
	return to
}

// callableKeys holds callableSpecializationKey by fingerprint.
var callableKeys map[string]string

// callableSpecializationKey names a function type. The JVM interface can erase
// an optional or result parameter's element type; specializations and semantic
// carriers must retain the complete signature.
func callableSpecializationKey(typ valType) string {
	var buffer [512]byte
	fingerprint := appendTypeFingerprint(buffer[:0], typ)
	if key, known := callableKeys[string(fingerprint)]; known {
		return key
	}
	key := newCallableSpecializationKey(typ)
	if callableKeys == nil {
		callableKeys = map[string]string{}
	}
	callableKeys[string(fingerprint)] = key
	return key
}

func newCallableSpecializationKey(typ valType) string {
	shape := callableABIShape(functionShape(typ))
	parts := []string{foreignTypeIdentity(typ, map[string]bool{})}
	for _, parameter := range shape.params {
		parts = append(parts, typeIdentity(parameter))
	}
	parts = append(parts, typeIdentity(shape.ret))
	return strings.ReplaceAll(typ.class, "/", "_") + "_signature_" + foreignIdentity(parts)
}
