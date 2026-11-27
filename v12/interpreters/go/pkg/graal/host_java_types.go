package graal

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

func javaAbleType(typ valType) string {
	switch typ.kind {
	case kindVoid:
		return "void"
	case kindLong:
		return "long"
	case kindFloat:
		return "float"
	case kindDouble:
		return "double"
	case kindBool:
		return "boolean"
	case kindHostHandle:
		return "HostHandles." + hostHandleName(typ)
	default:
		return strings.ReplaceAll(typ.class, "/", ".")
	}
}

func javaHostType(typ valType) string {
	switch typ.kind {
	case kindVoid:
		return "void"
	case kindUnit:
		return "HostSupport.Unit"
	case kindNil:
		return "java.lang.Void"
	case kindHostHandle:
		return "Object"
	case kindWide:
		return "java.math.BigInteger"
	case kindLong:
		if typ.character {
			return "int"
		}
		if typ.unsigned {
			switch typ.bits() {
			case 8:
				return "byte" // two's complement; host code reads Byte.toUnsignedInt
			case 16:
				return "int"
			case 32:
				return "long"
			default:
				return "java.math.BigInteger"
			}
		}
		switch typ.bits() {
		case 8:
			return "byte"
		case 16:
			return "short"
		case 32:
			return "int"
		default:
			return "long"
		}
	case kindArray:
		return javaHostType(*typ.elem) + "[]"
	case kindOption:
		return javaBoxType(javaHostType(*typ.elem))
	case kindResult:
		if typ.elem.kind == kindUnit {
			return "void"
		}
		return javaHostType(*typ.elem)
	default:
		return javaAbleType(typ)
	}
}

func javaBoxType(name string) string {
	if boxed := map[string]string{"boolean": "Boolean", "byte": "Byte", "short": "Short", "int": "Integer", "long": "Long", "float": "Float", "double": "Double"}[name]; boxed != "" {
		return "java.lang." + boxed
	}
	return name
}

func javaConversionID(typ valType) string {
	digest := sha256.Sum256([]byte(typeIdentity(typ)))
	return fmt.Sprintf("%x", digest[:10])
}

func javaIntoHost(typ valType, value string) string {
	return "$in_" + javaConversionID(typ) + "(" + value + ")"
}

func javaFromHost(typ valType, value string) string {
	return "$out_" + javaConversionID(typ) + "(" + value + ")"
}

func javaConversionMethods(typ valType) string {
	inside, outside := "", ""
	switch typ.kind {
	case kindUnit:
		inside = "return HostSupport.Unit.VALUE;"
		outside = "java.util.Objects.requireNonNull(x,\"null host void\"); return Unit.INSTANCE;"
	case kindNil:
		inside = "return null;"
		outside = "if(x!=null) throw host_error(\"expected null for nil\"); return null;"
	case kindHostHandle:
		inside = "return x.host;"
		outside = "return new HostHandles." + hostHandleName(typ) + "(x);"
	case kindArray:
		if in, out, ok := javaPrimitiveArrayCopies(typ); ok {
			inside, outside = in, out
			break
		}
		inside = javaHostType(*typ.elem) + "[] copy=new " + javaArrayAllocation(*typ.elem, "x.size") + "; for(int i=0;i<copy.length;i++) copy[i]=" + javaIntoHost(*typ.elem, "x.get((long)i)") + "; return copy;"
		outside = "java.util.Objects.requireNonNull(x,\"null host array\"); " + javaAbleType(typ) + " copy=new " + javaAbleType(typ) + "(x.length); for(int i=0;i<x.length;i++) copy.set((long)i," + javaFromHost(*typ.elem, "x[i]") + "); return copy;"
	case kindOption:
		inside = "return x.ok ? " + javaIntoHost(*typ.elem, "("+javaBoxType(javaAbleType(*typ.elem))+")x.value") + " : null;"
		outside = "Outcome copy=new Outcome(); if(x!=null) {copy.ok=true;copy.value=" + javaFromHost(*typ.elem, "x") + ";} return copy;"
	case kindWide:
		inside = "java.math.BigInteger n=HostSupport.unsigned(x.high).shiftLeft(64).or(HostSupport.unsigned(x.low));"
		if !typ.unsigned {
			inside += "if(x.high<0) n=n.subtract(java.math.BigInteger.ONE.shiftLeft(128));"
		}
		inside += "return n;"
		limit := "x.bitLength()>127"
		if typ.unsigned {
			limit = "x.signum()<0 || x.bitLength()>128"
		}
		outside = "if(" + limit + ") throw host_error(\"host integer outside " + typ.integerName() + "\"); return new WideInteger(x.shiftRight(64).longValue(),x.longValue());"
	case kindLong:
		if typ.unsigned && typ.bits() == 64 {
			inside = "return HostSupport.unsigned(x);"
			outside = "if(x.signum()<0 || x.bitLength()>64) throw host_error(\"host integer outside u64\"); return x.longValue();"
		} else {
			inside = "return (" + javaHostType(typ) + ")x;"
			outside = "return (long)x;"
			if typ.unsigned && typ.bits() == 8 {
				outside = "return (long)(x & 0xFF);" // every byte fits u8
			} else if typ.unsigned {
				outside = fmt.Sprintf("if(x<0 || x>%dL) throw host_error(\"host integer outside %s\"); return (long)x;", uint64(1)<<typ.bits()-1, typ.integerName())
			}
			if typ.character {
				outside = "if(!Character.isValidCodePoint(x) || (x>=0xd800 && x<=0xdfff)) throw host_error(\"host char is not a Unicode scalar\"); return (long)x;"
			}
		}
	case kindString:
		inside = "return x;"
		outside = "return HostSupport.string(x);"
	default:
		inside, outside = "return x;", "return x;"
	}
	id := javaConversionID(typ)
	return fmt.Sprintf("private static %s $in_%s(%s x) {%s}\nprivate static %s $out_%s(%s x) {%s}\n", javaHostType(typ), id, javaAbleType(typ), inside, javaAbleType(typ), id, javaHostType(typ), outside)
}

// Java places an allocated dimension before any empty nested dimensions.
func javaArrayAllocation(elem valType, count string) string {
	name := javaHostType(elem)
	dimensions := ""
	for strings.HasSuffix(name, "[]") {
		name = strings.TrimSuffix(name, "[]")
		dimensions += "[]"
	}
	return name + "[" + count + "]" + dimensions
}
