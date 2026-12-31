package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type scalarBridge struct {
	params    []valType
	ret       valType
	operation string
}

var scalarKernelNames = []string{"__able_char_to_codepoint", "__able_char_from_codepoint", "__able_char_simple_fold_next", "__able_f32_bits", "__able_f64_bits", "__able_f64_sqrt", "__able_u64_mul", "__able_String_from_builtin", "__able_String_to_builtin", "__able_ratio_from_float", cloneIsSameName}

func scalarKernelBridge(call *ast.FunctionCall, qualified bool) (scalarBridge, bool, error) {
	id, ok := call.Callee.(*ast.Identifier)
	if !ok {
		return scalarBridge{}, false, nil
	}
	name := id.Name
	if !qualified && activeGlobals != nil && activeGlobals.functionNames[name] {
		return scalarBridge{}, false, nil
	}
	if !qualified && activeGlobals != nil && activeGlobals.bridgeNames[name] != "" {
		name = activeGlobals.bridgeNames[name]
	}
	i32 := integerType(32, false)
	u32 := integerType(32, true)
	u64 := integerType(64, true)
	u8 := integerType(8, true)
	var bridge scalarBridge
	switch name {
	case "__able_char_to_codepoint":
		bridge = scalarBridge{[]valType{charType()}, i32, "char_codepoint"}
	case "__able_char_from_codepoint":
		bridge = scalarBridge{[]valType{i32}, charType(), "char_from"}
	case "__able_char_simple_fold_next":
		bridge = scalarBridge{[]valType{charType()}, charType(), "char_fold"}
	case "__able_f32_bits":
		bridge = scalarBridge{[]valType{floatType()}, u32, "float_bits"}
	case "__able_f64_bits":
		bridge = scalarBridge{[]valType{doubleType()}, u64, "double_bits"}
	case "__able_f64_sqrt":
		bridge = scalarBridge{[]valType{doubleType()}, doubleType(), "sqrt"}
	case "__able_u64_mul":
		bridge = scalarBridge{[]valType{u64, u64}, u64, "multiply"}
	case "__able_String_from_builtin":
		bridge = scalarBridge{[]valType{stringType()}, arrayType(u8), "utf8_encode"}
	case "__able_String_to_builtin":
		bridge = scalarBridge{[]valType{arrayType(u8)}, stringType(), "utf8_decode"}
	case openIteratorOpen, openIteratorNext, openIteratorElement, openIteratorClose:
		return openIteratorBridge(name), true, nil
	case "__able_ratio_from_float":
		layout := kernelStructLayouts["Ratio"]
		if layout == nil {
			return scalarBridge{}, true, fmt.Errorf("canonical kernel Ratio is not loaded")
		}
		bridge = scalarBridge{[]valType{doubleType()}, layoutSelfType(layout), "ratio"}
	default:
		return scalarBridge{}, false, nil
	}
	if len(call.TypeArguments) != 0 || len(call.Arguments) != len(bridge.params) {
		return scalarBridge{}, true, fmt.Errorf("%s expects %d arguments and no type arguments", id.Name, len(bridge.params))
	}
	return bridge, true, nil
}

var kernelUTF8EncodeNeeded bool
var kernelUTF8DecodeNeeded bool

func (g *gen) emitScalarKernelBridge(call *ast.FunctionCall, qualified bool) (valType, bool, error) {
	bridge, found, err := scalarKernelBridge(call, qualified)
	if !found || err != nil {
		return valType{}, found, err
	}
	if bridge.operation == "utf8_encode" && g.emitUTF8SnapshotProjection(call) {
		return bridge.ret, true, nil
	}
	if bridge.operation == openIterationOperation {
		ret, err := g.emitOpenIteration(call, bridge)
		return ret, true, err
	}
	for i, arg := range call.Arguments {
		got, err := g.emitExpected(arg, bridge.params[i])
		if err != nil {
			return valType{}, true, err
		}
		if err := g.coerce(got, bridge.params[i], arg); err != nil {
			return valType{}, true, err
		}
	}
	switch bridge.operation {
	case "char_codepoint": // char is already a validated Unicode scalar in a long.
	case "char_from":
		ret, err := g.emitKernelOperation(func() (valType, error) {
			g.a.invoke(0xb8, "able/prog/UnicodeFold", "fromCodepoint", "(J)J", false)
			return charType(), nil
		})
		return ret, true, err
	case "char_fold":
		g.a.invoke(0xb8, "able/prog/UnicodeFold", "next", "(J)J", false)
	case "float_bits":
		g.a.invoke(0xb8, "java/lang/Float", "floatToRawIntBits", "(F)I", false)
		g.a.i2l()
		g.a.lconst(0xffffffff)
		g.a.land()
	case "double_bits":
		g.a.invoke(0xb8, "java/lang/Double", "doubleToRawLongBits", "(D)J", false)
	case "sqrt":
		g.a.invoke(0xb8, "java/lang/Math", "sqrt", "(D)D", false)
	case "multiply":
		g.a.lmul()
	case "utf8_encode":
		kernelUTF8EncodeNeeded = true
		g.trackArray(bridge.ret)
		g.a.invoke(0xb8, programClass, "kernel_encode_utf8", methodDesc(bridge.params, bridge.ret), false)
	case "utf8_decode":
		kernelUTF8DecodeNeeded = true
		g.trackArray(bridge.params[0])
		ret, err := g.emitKernelOperation(func() (valType, error) {
			g.a.invoke(0xb8, programClass, "kernel_decode_utf8", methodDesc(bridge.params, bridge.ret), false)
			return bridge.ret, nil
		})
		return ret, true, err
	case "ratio":
		ret, err := g.emitNumericOperation(func() (valType, error) {
			g.a.invoke(0xb8, "able/prog/Numerics", "ratioParts", "(D)[J", false)
			g.a.astore(g.scratchObj, "java/lang/Object")
			layout := kernelStructLayouts["Ratio"]
			g.a.newObject(layout.className)
			g.a.dup()
			g.a.invoke(0xb7, layout.className, "<init>", "()V", true)
			for i, name := range []string{"num", "den"} {
				g.a.dup()
				g.a.aload(g.scratchObj)
				g.a.checkcast("[J")
				g.a.iconst(i)
				g.a.xaload(0x2f, longType().vinfo())
				g.a.putfield(layout.className, name, "J")
			}
			return bridge.ret, nil
		})
		return ret, true, err
	}
	return bridge.ret, true, nil
}

func emitKernelUTF8Encode(pool *constPool) (methodInfo, error) {
	array := arrayType(integerType(8, true))
	a := newAssembler(pool)
	a.noteLocal(0, stringType().vinfo())
	a.newObject(array.class)
	a.dup()
	a.aload(0)
	a.getstatic("java/nio/charset/StandardCharsets", "UTF_8", "Ljava/nio/charset/Charset;")
	a.invoke(0xb6, "java/lang/String", "getBytes", "(Ljava/nio/charset/Charset;)[B", true)
	a.invoke(0xb7, array.class, "<init>", "([B)V", true)
	a.areturn()
	return a.finish(0x0009, "kernel_encode_utf8", "(Ljava/lang/String;)"+array.descriptor())
}
