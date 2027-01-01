package graal

import "able/interpreter-go/pkg/ast"

const kernelErrorWrapperClass = "able/prog/KernelError"

// Runtime diagnostics and source payload methods are distinct, as in the Go
// reference's ErrorValue. Concrete handlers see the payload; whole-Error
// handlers retain the diagnostic wrapper and rethrow identity.
func (g *gen) errorPatternUsesPayload(pattern ast.Pattern) (bool, error) {
	switch p := pattern.(type) {
	case *ast.TypedPattern:
		typ, err := g.testedType(p.TypeAnnotation)
		if err != nil {
			return false, err
		}
		for _, variant := range patternAlternatives(valueType(typ)) {
			if variant.same(errorType()) {
				return false, nil
			}
		}
		return true, nil
	case *ast.StructPattern:
		return true, nil
	case *ast.Identifier:
		if _, singleton := g.singletonByName(p.Name); singleton {
			return true, nil
		}
	}
	return false, nil
}

func ensureKernelErrorWrapper() error {
	for _, class := range lambdaClasses {
		if class.name == kernelErrorWrapperClass {
			return nil
		}
	}
	pool := newConstPool()
	var methods []methodInfo
	finish := func(a *assembler, name, descriptor string, access uint16) error {
		method, err := a.finish(access, name, descriptor)
		methods = append(methods, method)
		return err
	}
	self := vinfo{kind: vtObject, class: kernelErrorWrapperClass}
	a := newAssembler(pool)
	a.noteLocal(0, self)
	a.noteLocal(1, errorType().vinfo())
	a.noteLocal(2, stringType().vinfo())
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	a.aload(1)
	a.putfield(kernelErrorWrapperClass, "payload", errorType().descriptor())
	a.aload(0)
	a.aload(2)
	a.putfield(kernelErrorWrapperClass, "message", stringType().descriptor())
	a.retV()
	if err := finish(a, "<init>", "("+errorType().descriptor()+stringType().descriptor()+")V", 0x0001); err != nil {
		return err
	}
	a = newAssembler(pool)
	a.noteLocal(0, self)
	a.aload(0)
	a.getfield(kernelErrorWrapperClass, "message", stringType().descriptor())
	a.areturn()
	if err := finish(a, "message", "()"+stringType().descriptor(), 0x0001); err != nil {
		return err
	}
	for _, method := range []struct{ name, descriptor string }{
		{"cause", "()" + errorCauseType().descriptor()},
		{errorPayloadMethod, "()" + fieldValueType().descriptor()},
	} {
		a = newAssembler(pool)
		a.noteLocal(0, self)
		a.aload(0)
		a.getfield(kernelErrorWrapperClass, "payload", errorType().descriptor())
		a.invokeInterface(errorClass, method.name, method.descriptor)
		a.areturn()
		if err := finish(a, method.name, method.descriptor, 0x0001); err != nil {
			return err
		}
	}
	a = newAssembler(pool)
	a.noteLocal(0, errorType().vinfo())
	a.aload(0)
	a.instanceof(kernelErrorWrapperClass)
	a.ifBranch(0x99, "original")
	a.aload(0)
	a.checkcast(kernelErrorWrapperClass)
	a.getfield(kernelErrorWrapperClass, "payload", errorType().descriptor())
	a.areturn()
	a.label("original")
	a.aload(0)
	a.areturn()
	if err := finish(a, "unwrap", "("+errorType().descriptor()+")"+errorType().descriptor(), 0x0009); err != nil {
		return err
	}
	image := &classImage{name: kernelErrorWrapperClass, super: "java/lang/Object", access: 0x0031, interfaces: []string{errorClass}, pool: pool, methods: methods,
		fields: []fieldInfo{{access: 0x0012, name: "payload", desc: errorType().descriptor()}, {access: 0x0012, name: "message", desc: stringType().descriptor()}}}
	lambdaClasses = append(lambdaClasses, namedBytes{name: kernelErrorWrapperClass, body: image.bytes()})
	return nil
}
