package graal

import "fmt"

func (g *gen) nativeAwaitClass(iface *ifaceLayout) (string, error) {
	if nativeAwaitClasses == nil {
		nativeAwaitClasses = map[string]string{}
	}
	if class := nativeAwaitClasses[iface.className]; class != "" {
		return class, nil
	}
	class := fmt.Sprintf("able/prog/AwaitNative_%d", len(lambdaClasses))
	body, err := g.emitNativeAwaitClass(class, iface)
	if err != nil {
		return "", err
	}
	nativeAwaitClasses[iface.className] = class
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	return class, nil
}

func (g *gen) emitNativeAwaitClass(class string, iface *ifaceLayout) ([]byte, error) {
	pool := newConstPool()
	init := newAssembler(pool)
	init.noteLocal(0, vinfo{kind: vtObject, class: class})
	init.noteLocal(1, vinfo{kind: vtObject, class: awaitProtocolArmClass})
	init.aload(0)
	init.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	init.aload(0)
	init.aload(1)
	init.putfield(class, "arm", "L"+awaitProtocolArmClass+";")
	init.retV()
	constructor, err := init.finish(0x0001, "<init>", "(L"+awaitProtocolArmClass+";)V")
	if err != nil {
		return nil, err
	}
	methods := []methodInfo{constructor}
	for _, method := range iface.methods {
		if method.name == "register" {
			registration, err := g.emitNativeAwaitRegister(pool, class, method)
			if err != nil {
				return nil, err
			}
			methods = append(methods, registration)
			continue
		}
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		a.aload(0)
		a.getfield(class, "arm", "L"+awaitProtocolArmClass+";")
		switch method.name {
		case "is_ready":
			a.invokeInterface(awaitProtocolArmClass, "isReady", "()Z")
			a.ireturn()
		case "is_default":
			a.invokeInterface(awaitProtocolArmClass, "isDefault", "()Z")
			a.ireturn()
		case "commit":
			a.invokeInterface(awaitProtocolArmClass, "commit", "()Ljava/lang/Object;")
			a.invoke(0xb8, awaitProtocolClass, "committed", "(Ljava/lang/Object;)Ljava/lang/Object;", false)
			if method.ret.kind == kindVoid {
				a.popCat1()
				a.retV()
			} else {
				(&gen{a: a}).unbox(method.ret)
				returnPartialValue(a, method.ret)
			}
		default:
			return nil, fmt.Errorf("unsupported kernel Awaitable slot %s", method.name)
		}
		info, err := a.finish(0x0001, interfaceMethodJVM(method), methodDesc(method.params, method.ret))
		if err != nil {
			return nil, err
		}
		methods = append(methods, info)
	}
	identity, err := nativeAwaitIdentity(pool, class, iface)
	if err != nil {
		return nil, err
	}
	methods = append(methods, identity...)
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool,
		interfaces: []string{iface.className, interfaceViewClass}, fields: []fieldInfo{{access: 0x0012, name: "arm", desc: "L" + awaitProtocolArmClass + ";"}}, methods: methods}).bytes(), nil
}

func (g *gen) emitNativeAwaitRegister(pool *constPool, class string, method ifaceMethod) (methodInfo, error) {
	if len(method.params) != 1 {
		return methodInfo{}, fmt.Errorf("kernel Awaitable.register expects a waker")
	}
	waker := method.params[0]
	wake, err := g.awaitRegistrationField(waker, "wake", method.sig)
	if err != nil {
		return methodInfo{}, err
	}
	cancel, err := g.awaitRegistrationField(method.ret, "cancel", method.sig)
	if err != nil {
		return methodInfo{}, err
	}
	wakeAdapter, err := awaitRunnableClass(wake.typ, false)
	if err != nil {
		return methodInfo{}, err
	}
	cancelAdapter, err := awaitRunnableClass(cancel.typ, true)
	if err != nil {
		return methodInfo{}, err
	}
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, waker.vinfo())
	a.aload(1)
	a.getfield(waker.class, wake.name, wake.typ.descriptor())
	a.astore(2, wake.typ.class)
	a.aload(0)
	a.getfield(class, "arm", "L"+awaitProtocolArmClass+";")
	a.aload(2)
	a.newObject(wakeAdapter)
	a.dup()
	a.aload(2)
	a.invoke(0xb7, wakeAdapter, "<init>", methodDesc([]valType{wake.typ}, valType{kind: kindVoid}), true)
	a.invoke(0xb8, awaitProtocolClass, "unwrapWaker", "(Ljava/lang/Object;Ljava/lang/Runnable;)Ljava/lang/Runnable;", false)
	a.invokeInterface(awaitProtocolArmClass, "register", "(Ljava/lang/Runnable;)Ljava/lang/Runnable;")
	a.astore(3, javaRunnableClass)
	a.newObject(method.ret.class)
	a.dup()
	a.invoke(0xb7, method.ret.class, "<init>", "()V", true)
	a.dup()
	a.newObject(cancelAdapter)
	a.dup()
	a.aload(3)
	a.invoke(0xb7, cancelAdapter, "<init>", "(Ljava/lang/Runnable;)V", true)
	a.putfield(method.ret.class, cancel.name, cancel.typ.descriptor())
	a.areturn()
	return a.finish(0x0001, interfaceMethodJVM(method), methodDesc(method.params, method.ret))
}

func nativeAwaitIdentity(pool *constPool, class string, iface *ifaceLayout) ([]methodInfo, error) {
	var methods []methodInfo
	for _, name := range []string{"$payload", "$carrier", "$typeIdentity"} {
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		desc := "()Ljava/lang/Object;"
		if name == "$typeIdentity" {
			a.ldcString("kernel:Awaitable:" + iface.className)
			desc = "()Ljava/lang/String;"
		} else {
			a.aload(0)
		}
		a.areturn()
		method, err := a.finish(0x0001, name, desc)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	return methods, nil
}
