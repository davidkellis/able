package graal

import "fmt"

// Arrays cross a Java extern by ownership (spec §16.2): an argument is
// borrowed for the call and a result is transferred to Able. Element types
// whose Able storage is the host array type (i8, i16, i32, i64, u8, f32, f64,
// bool) pass their backing array when it has no spare capacity and adopt a
// returned host array without a copy. The others change representation:
// u16, u32 and char widen and validate, u64 and the reference types convert
// per element. Those copy in, and the host's writes are copied back after the
// call so the observable behaviour is that of a borrowed array; they copy a
// result too, except a String[], whose elements are only checked.
type javaArrayKind int

const (
	javaArrayDirect   javaArrayKind = iota // host array is the Able backing array
	javaArrayWidened                       // primitive backing, wider or checked host elements
	javaArrayElements                      // per-element conversion through get/set
)

func javaArrayClass(typ valType) javaArrayKind {
	elem := *typ.elem
	switch elem.kind {
	case kindBool, kindFloat, kindDouble:
		return javaArrayDirect
	case kindLong:
		if elem.unsigned && elem.bits() == 64 {
			return javaArrayElements
		}
		if elem.character || elem.unsigned && elem.bits() != 8 {
			return javaArrayWidened
		}
		return javaArrayDirect
	}
	return javaArrayElements
}

func javaArrayStorage(typ valType) string {
	layout := layoutArray(typ.class, *typ.elem)
	return map[byte]string{'B': "byte", 'S': "short", 'I': "int", 'J': "long", 'F': "float", 'D': "double", 'Z': "boolean"}[layout.dataDesc[1]]
}

func javaArrayConversions(typ valType) (string, string) {
	elem := *typ.elem
	array := javaAbleType(typ)
	switch javaArrayClass(typ) {
	case javaArrayDirect:
		return "return x.data.length==x.size ? x.data : java.util.Arrays.copyOf(x.data,x.size);",
			"java.util.Objects.requireNonNull(x,\"null host array\"); return new " + array + "(x);"
	case javaArrayWidened:
		storage := javaArrayStorage(typ)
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
		return inside, outside + "return new " + array + "(copy);"
	}
	inside := javaHostType(elem) + "[] copy=new " + javaArrayAllocation(elem, "x.size") + "; for(int i=0;i<copy.length;i++) copy[i]=" + javaIntoHost(elem, "x.get((long)i)") + "; return copy;"
	if elem.kind == kindString {
		return inside, "java.util.Objects.requireNonNull(x,\"null host array\"); for(String value:x) " + javaFromHost(elem, "value") + "; return new " + array + "(x);"
	}
	outside := "java.util.Objects.requireNonNull(x,\"null host array\"); " + array + " copy=new " + array + "(x.length); for(int i=0;i<x.length;i++) copy.set((long)i," + javaFromHost(elem, "x[i]") + "); return copy;"
	return inside, outside
}

// javaHasArray reports whether a host value of this type may hold a borrowed
// array, which then needs a write-back after the call.
func javaHasArray(typ valType) bool {
	switch typ.kind {
	case kindArray:
		return true
	case kindOption:
		return javaHasArray(*typ.elem)
	}
	return false
}

func javaWriteBack(typ valType, able, host, snapshot string) string {
	return "$back_" + javaConversionID(typ) + "(" + able + "," + host + "," + snapshot + ")"
}

func javaSnapshot(typ valType, host string) string {
	return "$snap_" + javaConversionID(typ) + "(" + host + ")"
}

func javaDeepCopy(typ valType, host string) string {
	return "$copy_" + javaConversionID(typ) + "(" + host + ")"
}

// javaWriteBackMethods emits, for a type holding arrays: $snap (the host
// references handed to the call, so a replaced element can be told from an
// element written in place), $back (copy the host's writes into the Able
// value) and $copy (a deep copy, for a host that returns a borrowed array).
func javaWriteBackMethods(typ valType) string {
	if !javaHasArray(typ) {
		return ""
	}
	var snapshot, back, duplicate string
	if typ.kind == kindOption {
		inner := *typ.elem
		snapshot = "return " + javaSnapshot(inner, "x") + ";"
		back = "if(x.ok && h!=null) " + javaWriteBack(inner, "("+javaBoxType(javaAbleType(inner))+")x.value", "h", "s") + ";"
		duplicate = "return " + javaDeepCopy(inner, "x") + ";"
	} else {
		elem := *typ.elem
		duplicate = "if(x==null) return null; return x.clone();"
		snapshot = "return null;"
		switch javaArrayClass(typ) {
		case javaArrayDirect:
			back = "if(h!=x.data) System.arraycopy(h,0,x.data,0,Math.min(h.length,x.size));"
		case javaArrayWidened:
			back = "int n=Math.min(h.length,x.size); for(int i=0;i<n;i++) x.data[i]=(" + javaArrayStorage(typ) + ")" + javaFromHost(elem, "h[i]") + ";"
		default:
			if javaHasArray(elem) {
				snapshot = "if(x==null) return null; Object[] s=new Object[2*x.length]; for(int i=0;i<x.length;i++){s[2*i]=x[i];s[2*i+1]=" + javaSnapshot(elem, "x[i]") + ";} return s;"
				back = "Object[] o=(Object[])s; int n=Math.min(h.length,x.size); for(int i=0;i<n;i++){if(h[i]==o[2*i]) " + javaWriteBack(elem, "x.get((long)i)", "h[i]", "o[2*i+1]") + "; else x.set((long)i," + javaFromHost(elem, "h[i]") + ");}"
				duplicate = "if(x==null) return null; " + javaHostType(typ) + " c=x.clone(); for(int i=0;i<c.length;i++) c[i]=" + javaDeepCopy(elem, "c[i]") + "; return c;"
			} else {
				snapshot = "if(x==null) return null; return x.clone();"
				back = "Object[] o=(Object[])s; int n=Math.min(h.length,x.size); for(int i=0;i<n;i++) if(h[i]!=o[i]) x.set((long)i," + javaFromHost(elem, "h[i]") + ");"
			}
		}
	}
	id := javaConversionID(typ)
	host, able := javaHostType(typ), javaAbleType(typ)
	return fmt.Sprintf("private static Object $snap_%s(%s x) {%s}\nprivate static void $back_%s(%s x,%s h,Object s) {%s}\nprivate static %s $copy_%s(%s x) {%s}\n",
		id, host, snapshot, id, able, host, back, host, id, host, duplicate)
}
