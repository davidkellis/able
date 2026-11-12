package graal

import (
	"encoding/base64"
	"strings"
)

// An erased FutureTask descriptor does not prove its payload type or loader
// identity. The linker checks both once, then installs the direct handle call.
func dynamicFutureTag(typ valType) string {
	payload := futurePayloadABI(typ.futureResult())
	identity := foreignIdentity([]string{foreignTypeIdentity(typ, map[string]bool{}), dictionarySpecKey(typ)})
	classes := foreignSlotClasses(ifaceMethod{params: []valType{payload}})
	valueTag := "unsupported"
	if dynamicScalarArgument(payload) && payload.kind != kindFuture {
		valueTag = dynamicScalarTag(payload)
	}
	return "future:" + identity + ":" + base64.RawURLEncoding.EncodeToString([]byte(classes)) + ":" + valueTag
}

// Dynamic parameter and result contexts are selected at link time. Observers
// belong to the task's declaring program so nested payload classes stay local.
func (g *gen) dynamicFutureArgument(typ valType) error {
	if typ.kind != kindFuture {
		return nil
	}
	tag := strings.Split(dynamicFutureTag(typ), ":")
	class := "able/prog/FutureArgument_" + tag[1][:24]
	for _, known := range lambdaClasses {
		if known.name == class {
			return nil
		}
	}
	pool := newConstPool()
	var methods []methodInfo
	if tag[3] != "unsupported" {
		method, err := g.dynamicFutureObserver(pool, typ, false)
		if err != nil {
			return err
		}
		methods = append(methods, method)
	}
	truth, err := g.dynamicFutureObserver(pool, typ, true)
	if err != nil {
		return err
	}
	methods = append(methods, truth)
	body := (&classImage{name: class, super: "java/lang/Object", pool: pool, methods: methods}).bytes()
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	return nil
}

func (g *gen) dynamicFutureObserver(pool *constPool, typ valType, truth bool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, typ.vinfo())
	context := g.callableConversionContext(a, 1)
	context.labelN, context.boxed = 0, nil
	context.rawFuture, context.futureExpected = false, nil
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	a.aload(0)
	payload := typ.futureResult()
	if err := context.joinFuture(payload); err != nil {
		return methodInfo{}, err
	}
	name := "value"
	if truth {
		if err := context.emitTruthValue(payload, nil); err != nil {
			return methodInfo{}, err
		}
		name, payload = "truth", boolType()
	}
	returnPartialValue(a, payload)
	return a.finish(0x0009, name, methodDesc([]valType{typ}, payload))
}

func (g *gen) dynamicFutureResults(functions []*fnSig) error {
	for _, function := range functions {
		if function.generic {
			continue
		}
		if err := g.dynamicFutureArgument(function.ret); err != nil {
			return err
		}
	}
	return nil
}
