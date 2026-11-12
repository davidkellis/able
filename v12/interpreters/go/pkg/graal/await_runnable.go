package graal

import "fmt"

const javaRunnableClass = "java/lang/Runnable"

// Wakers and cancellation handles cross the host boundary as zero-argument
// closures. Their normal Able function descriptors and shared cells remain intact.
func emitAwaitRunnableClass(class string, callable valType, intoAble bool) ([]byte, error) {
	pool := newConstPool()
	fieldType, iface := callable.class, javaRunnableClass
	name, desc := "run", "()V"
	if intoAble {
		fieldType, iface = javaRunnableClass, callable.class
		name, desc = "call", methodDesc(nil, functionShape(callable).ret)
	}
	init := newAssembler(pool)
	init.noteLocal(0, vinfo{kind: vtObject, class: class})
	init.noteLocal(1, vinfo{kind: vtObject, class: fieldType})
	init.aload(0)
	init.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	init.aload(0)
	init.aload(1)
	init.putfield(class, "function", "L"+fieldType+";")
	init.retV()
	constructor, err := init.finish(0x0001, "<init>", "(L"+fieldType+";)V")
	if err != nil {
		return nil, err
	}
	call := newAssembler(pool)
	call.noteLocal(0, vinfo{kind: vtObject, class: class})
	call.aload(0)
	call.getfield(class, "function", "L"+fieldType+";")
	ret := functionShape(callable).ret
	if intoAble {
		call.invokeInterface(javaRunnableClass, "run", "()V")
		if ret.kind == kindVoid {
			call.retV()
		} else {
			call.getstatic(unitClass, "INSTANCE", "L"+unitClass+";")
			call.areturn()
		}
	} else {
		call.invokeInterface(callable.class, "call", methodDesc(nil, ret))
		if ret.kind != kindVoid {
			call.popCat1()
		}
		call.retV()
	}
	method, err := call.finish(0x0001, name, desc)
	if err != nil {
		return nil, err
	}
	methods, interfaces := []methodInfo{constructor, method}, []string{iface}
	if intoAble {
		getter := newAssembler(pool)
		getter.noteLocal(0, vinfo{kind: vtObject, class: class})
		getter.aload(0)
		getter.getfield(class, "function", "Ljava/lang/Runnable;")
		getter.areturn()
		info, err := getter.finish(0x0001, "runnable", "()Ljava/lang/Runnable;")
		if err != nil {
			return nil, err
		}
		methods = append(methods, info)
		interfaces = append(interfaces, awaitProtocolClass+"$WakeBridge")
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool,
		interfaces: interfaces, fields: []fieldInfo{{access: 0x0012, name: "function", desc: "L" + fieldType + ";"}},
		methods: methods}).bytes(), nil
}

func awaitRunnableClass(callable valType, intoAble bool) (string, error) {
	class := fmt.Sprintf("able/prog/AwaitRunnable_%d", len(lambdaClasses))
	body, err := emitAwaitRunnableClass(class, callable, intoAble)
	if err != nil {
		return "", err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	return class, nil
}
