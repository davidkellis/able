package graal

import "fmt"

// Host arrays always copy. Primitive storage permits bulk copying or a checked
// conversion into a fresh backing buffer; nominal elements retain their codecs.
func javaPrimitiveArrayCopies(typ valType) (string, string, bool) {
	elem := *typ.elem
	switch elem.kind {
	case kindLong:
		if elem.unsigned && elem.bits() == 64 {
			return "", "", false
		}
	case kindBool, kindFloat, kindDouble:
	default:
		return "", "", false
	}
	layout := layoutArray(typ.class, elem)
	storage := map[byte]string{'B': "byte", 'S': "short", 'I': "int", 'J': "long", 'F': "float", 'D': "double", 'Z': "boolean"}[layout.dataDesc[1]]
	array := javaAbleType(typ)
	// Array u8 stores byte[] like the host, so its bits copy unchanged.
	if elem.kind != kindLong || !elem.unsigned && !elem.character || elem.unsigned && elem.bits() == 8 {
		return "return java.util.Arrays.copyOf(x.data,x.size);",
			"java.util.Objects.requireNonNull(x,\"null host array\"); return new " + array + "(java.util.Arrays.copyOf(x,x.length));", true
	}
	load := "(long)x.data[i]"
	if elem.unsigned {
		load = fmt.Sprintf("((long)x.data[i] & %dL)", uint64(1)<<elem.bits()-1)
	}
	inside := javaHostType(elem) + "[] copy=new " + javaArrayAllocation(elem, "x.size") + "; for(int i=0;i<copy.length;i++) copy[i]=" + javaIntoHost(elem, load) + "; return copy;"
	outside := "java.util.Objects.requireNonNull(x,\"null host array\"); " + storage + "[] copy=new " + storage + "[x.length];"
	if elem.unsigned && !elem.character {
		mask := uint64(1)<<elem.bits() - 1
		outside += fmt.Sprintf("long invalid=0L; for(int i=0;i<x.length;i++){long value=x[i];invalid |= value & ~%dL;copy[i]=(%s)value;} if(invalid!=0L) throw host_error(\"host integer outside %s\");", mask, storage, elem.integerName())
	} else {
		outside += "for(int i=0;i<x.length;i++) copy[i]=(" + storage + ")" + javaFromHost(elem, "x[i]") + ";"
	}
	return inside, outside + "return new " + array + "(copy);", true
}
