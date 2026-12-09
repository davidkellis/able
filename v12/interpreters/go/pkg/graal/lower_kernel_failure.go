package graal

import (
	"able/interpreter-go/pkg/ast"
	"crypto/sha256"
	"fmt"
)

const kernelFailureClass = "able/prog/KernelFailure"

var syncErrorNames = []string{"ChannelError", "ChannelClosed", "ChannelNil", "ChannelSendOnClosed", "ChannelTimeout", "MutexUnlocked", "MutexPoisoned", "FutureError"}

func ensureKernelErrorTypes(structs map[string]*structLayout) {
	for _, name := range syncErrorNames {
		if name == "FutureError" {
			continue
		}
		class := "able/prog/" + name
		layout := allStructs[class]
		if layout == nil {
			layout = &structLayout{name: name, className: class, ambient: true, implementsError: true, fields: []structField{{name: "message", typ: stringType()}}}
			allStructs[class] = layout
			pendingStructs = append(pendingStructs, layout)
		}
		if structs[name] == nil {
			structs[name] = layout
		}
	}
}

func (g *gen) emitSyncCall(mem *ast.MemberAccessExpression, name string, args []ast.Expression) (valType, bool, error) {
	obj, _ := mem.Object.(*ast.Identifier)
	if obj == nil || g.syncConstructorKind(mem) == kindVoid || name != "new" {
		return valType{}, false, nil
	}
	typ, err := g.emitKernelOperation(func() (valType, error) {
		typ, _, err := g.emitSyncCallCore(mem, name, args)
		return typ, err
	})
	return typ, true, err
}

func (g *gen) emitSyncMethod(obj valType, name string, args []ast.Expression, at ast.Node) (valType, error) {
	if nativeAwaitMethod(obj, name) {
		// Construction snapshots the carrier and callbacks. Readiness/commit
		// perform the kernel operations inside the enclosing await boundary.
		return g.emitNativeAwaitMethod(obj, name, args, at)
	}
	return g.emitKernelOperation(func() (valType, error) {
		if obj.kind == kindChannel {
			stack := append([]vinfo(nil), g.a.stack...)
			nonnull := g.fresh("channel_nonnull")
			g.a.dup()
			g.a.ifNonNull(nonnull)
			g.a.popCat1()
			g.a.newObject(kernelFailureClass)
			g.a.dup()
			g.a.ldcString("ChannelNil")
			g.a.ldcString("operation on nil channel")
			g.a.invoke(0xb7, kernelFailureClass, "<init>", "(Ljava/lang/String;Ljava/lang/String;)V", true)
			g.a.athrow()
			g.a.setStack(stack)
			g.a.label(nonnull)
		}
		return g.emitSyncMethodCore(obj, name, args, at)
	})
}

// The exceptional host path becomes an ordinary Able Error. The successful
// kernel call stays a direct typed JVM invocation without reflective dispatch.
func (g *gen) emitKernelOperation(emit func() (valType, error)) (valType, error) {
	return g.emitHostOperation(emit, false)
}

func (g *gen) emitNumericOperation(emit func() (valType, error)) (valType, error) {
	return g.emitHostOperation(emit, true)
}

func (g *gen) emitHostOperation(emit func() (valType, error), numeric bool) (valType, error) {
	start, end := g.fresh("kernel_call"), g.fresh("kernel_called")
	failed, done := g.fresh("kernel_failed"), g.fresh("kernel_done")
	g.a.label(start)
	typ, err := emit()
	if err != nil {
		return typ, err
	}
	g.a.label(end)
	result := append([]vinfo(nil), g.a.stack...)
	g.a.gotoLabel(done)
	g.a.setStack([]vinfo{{kind: vtObject, class: kernelFailureClass}})
	g.a.label(failed)
	g.a.dup()
	g.a.getfield(kernelFailureClass, "type", "Ljava/lang/String;")
	g.a.astore(g.scratchRef, "java/lang/String")
	g.a.invoke(0xb6, "java/lang/Throwable", "getMessage", "()Ljava/lang/String;", true)
	g.a.astore(g.scratchObj, "java/lang/Object")
	class, err := g.kernelErrorFactory(numeric)
	if err != nil {
		return valType{}, err
	}
	g.a.aload(g.scratchRef)
	g.a.aload(g.scratchObj)
	g.a.checkcast("java/lang/String")
	g.a.invoke(0xb8, class, "raise", "(Ljava/lang/String;Ljava/lang/String;)L"+raisedClass+";", false)
	g.a.athrow()
	g.a.handlers = append(g.a.handlers, exRange{start: start, end: end, handler: failed, catch: kernelFailureClass})
	g.a.setStack(result)
	g.a.label(done)
	return typ, nil
}

// Keep the cold constructor/dispatch tree out of each hot kernel caller. The
// caller still writes its ordinary scratch locals before entering this helper,
// preserving exception frame types and the order of message observation.
func (g *gen) kernelErrorFactory(numeric bool) (string, error) {
	key := fmt.Sprintf("%t", numeric)
	var selected map[string]*structLayout
	if numeric {
		for _, name := range []string{"DivisionByZeroError", "ShiftOutOfRangeError", "NegativeExponentError"} {
			layout := g.structs[name]
			if layout == nil {
				return "", fmt.Errorf("missing runtime error %s", name)
			}
			key += "|" + layout.className
		}
	} else {
		if err := ensureKernelErrorWrapper(); err != nil {
			return "", err
		}
		var err error
		selected, err = kernelSyncErrorLayouts()
		if err != nil {
			return "", err
		}
		for _, name := range syncErrorNames {
			key += "|" + selected[name].className
		}
	}
	sum := sha256.Sum256([]byte(key))
	class := fmt.Sprintf("able/prog/KernelErrorFactory_%x", sum[:12])
	for _, known := range lambdaClasses {
		if known.name == class {
			return class, nil
		}
	}
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, stringType().vinfo())
	a.noteLocal(1, stringType().vinfo())
	context := *g
	context.a = a
	context.scratchRef = 0
	context.scratchObj = 1
	context.nextSlot = 2
	context.totalSlots = 2
	context.emitKernelErrorDispatch(numeric, selected)
	method, err := a.finish(0x0009, "raise", "(Ljava/lang/String;Ljava/lang/String;)L"+raisedClass+";")
	if err != nil {
		return "", err
	}
	image := (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{method}}).bytes()
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: image})
	return class, nil
}

func (g *gen) emitKernelErrorDispatch(numeric bool, selected map[string]*structLayout) {
	if numeric {
		for _, name := range []string{"DivisionByZeroError", "ShiftOutOfRangeError", "NegativeExponentError"} {
			next := g.fresh("numeric_error_next")
			g.a.aload(g.scratchRef)
			g.a.ldcString(name)
			g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
			g.a.ifBranch(0x99, next)
			if name == "ShiftOutOfRangeError" {
				g.a.aload(g.scratchObj)
				g.a.checkcast("java/lang/String")
				g.a.invoke(0xb8, "able/prog/Numerics", "shiftErrorCountText", "(Ljava/lang/String;)J", false)
				g.raiseShiftOutOfRange()
			} else {
				g.raiseEmpty(name)
			}
			g.a.setStack(nil)
			g.a.label(next)
		}
	}
	errors := syncErrorNames
	if numeric {
		errors = nil
	}
	for _, name := range errors {
		next := g.fresh("kernel_error_next")
		g.a.aload(g.scratchRef)
		g.a.ldcString(name)
		g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		g.a.ifBranch(0x99, next)
		layout := selected[name]
		class := layout.className
		g.a.newObject(class)
		g.a.dup()
		g.a.invoke(0xb7, class, "<init>", "()V", true)
		for _, field := range layout.fields {
			g.a.dup()
			g.a.aload(g.scratchObj)
			g.a.checkcast("java/lang/String")
			g.a.putfield(class, field.name, "Ljava/lang/String;")
		}
		if layout.kernelErrorKind != "" {
			g.a.newObject(kernelErrorWrapperClass)
			g.a.dupX1()
			g.a.swap()
			g.a.aload(g.scratchObj)
			g.a.checkcast("java/lang/String")
			g.a.invoke(0xb7, kernelErrorWrapperClass, "<init>", "("+errorType().descriptor()+stringType().descriptor()+")V", true)
		}
		g.wrapRaised()
		g.a.setStack(nil)
		g.a.label(next)
	}
	g.a.newObject("able/prog/MessageError")
	g.a.dup()
	g.a.invoke(0xb7, "able/prog/MessageError", "<init>", "()V", true)
	g.a.dup()
	g.a.aload(g.scratchObj)
	g.a.checkcast("java/lang/String")
	g.a.putfield("able/prog/MessageError", "message", "Ljava/lang/String;")
	g.wrapRaised()
}
