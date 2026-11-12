package graal

import (
	"crypto/sha256"
	"fmt"
)

var largeStringValues map[string]string
var largeStringImages map[string][]byte

func resetLargeStrings() {
	largeStringValues = map[string]string{}
	largeStringImages = map[string][]byte{}
}

// Count modified UTF-8 at Unicode scalar boundaries. Supplementary scalars
// occupy two encoded surrogate units; a NUL uses its two-byte encoding.
func stringLiteralChunks(value string) []string {
	var chunks []string
	start, size := 0, 0
	for offset, scalar := range value {
		width := 3
		switch {
		case scalar == 0:
			width = 2
		case scalar < 0x80:
			width = 1
		case scalar < 0x800:
			width = 2
		case scalar >= 0x10000:
			width = 6
		}
		if size+width > 65535 {
			chunks = append(chunks, value[start:offset])
			start, size = offset, 0
		}
		size += width
	}
	return append(chunks, value[start:])
}

func cachedLargeString(value string) (string, error) {
	if largeStringValues == nil {
		resetLargeStrings()
	}
	if name := largeStringValues[value]; name != "" {
		return name, nil
	}
	name := fmt.Sprintf("able/prog/StringLiteral_%x", sha256.Sum256([]byte(value)))
	for largeStringImages[name] != nil {
		name += "_" // Distinct values remain distinct even on a hash collision.
	}
	pool := newConstPool()
	a := newAssembler(pool)
	a.newObject("java/lang/StringBuilder")
	a.dup()
	a.invoke(0xb7, "java/lang/StringBuilder", "<init>", "()V", true)
	for _, chunk := range stringLiteralChunks(value) {
		a.ldcString(chunk)
		a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
	}
	a.invoke(0xb6, "java/lang/StringBuilder", "toString", "()Ljava/lang/String;", true)
	a.putstatic(name, "value", "Ljava/lang/String;")
	a.retV()
	init, err := a.finish(0x0008, "<clinit>", "()V")
	if err != nil {
		return "", err
	}
	image := &classImage{
		name: name, super: "java/lang/Object", access: 0x0031, pool: pool,
		fields:  []fieldInfo{{access: 0x0019, name: "value", desc: "Ljava/lang/String;"}},
		methods: []methodInfo{init},
	}
	largeStringImages[name] = image.bytes()
	largeStringValues[value] = name
	return name, nil
}

func appendLargeStrings(classes map[string][]byte) {
	for name, body := range largeStringImages {
		classes[name+".class"] = body
	}
}
