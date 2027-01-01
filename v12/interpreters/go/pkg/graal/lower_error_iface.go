package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const errorClass = "able/prog/Error"

func errorType() valType { return valType{kind: kindInterface, class: errorClass} }

func errorCauseType() valType { return outcomeType(kindOption, errorType()) }

func (g *gen) implementsError(typ valType) bool {
	if typ.kind == kindInterface && typ.class == errorClass {
		return true
	}
	if typ.kind != kindStruct {
		return false
	}
	layout := g.layoutByClass(typ.class)
	return layout != nil && layout.implementsError
}

func allowDeclaration(filename string, stmt ast.Statement) error {
	switch stmt.(type) {
	case *ast.StructDefinition, *ast.UnionDefinition, *ast.MethodsDefinition:
		return nil
	case *ast.InterfaceDefinition, *ast.TypeAliasDefinition:
		return nil
	case *ast.ImplementationDefinition, *ast.DynImportStatement:
		return nil
	case *ast.ExternFunctionBody, *ast.PreludeStatement:
		// Host declarations are selected separately; they never execute as
		// module initialization statements.
		return nil
	default:
		return fmt.Errorf("%s:%d: this declaration is not lowered yet", filename, lineOf(stmt))
	}
}

func resolveParamType(t ast.TypeExpression, structs map[string]*structLayout, self valType, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, error) {
	if simple, ok := t.(*ast.SimpleTypeExpression); ok && simple.Name != nil && simple.Name.Name == "Self" {
		if self.kind == kindVoid && self.class == "" {
			return valType{}, fmt.Errorf("Self is only valid on an impl method")
		}
		return self, nil
	}
	return resolveTypeEnv(t, structs, ifaces, mergeSubst(subst, map[string]valType{"Self": self}))
}

func collectErrorImpls(filename string, module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]*fnSig, error) {
	var fns []*fnSig
	seen := map[string]bool{}
	var impls, parts []*ast.ImplementationDefinition
	for _, stmt := range module.Body {
		impl, ok := stmt.(*ast.ImplementationDefinition)
		if !ok || impl.InterfaceName == nil || impl.ImplName != nil {
			continue // a named implementation is selected with `using` or its name
		}
		iface := ifaceNamed(impl.InterfaceName.Name, ifaces, structs)
		if valueErrorTarget(impl.TargetType, len(impl.GenericParams) > 0, structs, ifaces) {
			continue // see collectUserImpls
		}
		if iface != nil && iface.className == errorClass {
			impls = append(impls, impl)
		} else if part := errorPart(impl, iface, structs, ifaces); part != nil {
			parts = append(parts, part)
		}
	}
	separate := len(impls)
	noted := len(errorBlankets)
	errorBlanketsPending = true
	for index, impl := range append(impls, parts...) {
		inferImplGenerics(impl, structs, ifaces)
		if len(impl.InterfaceArgs) > 0 {
			return nil, fmt.Errorf("%s:%d: Error takes no type arguments", filename, lineOf(impl))
		}
		if _, applied := impl.TargetType.(*ast.GenericTypeExpression); applied || len(impl.GenericParams) > 0 {
			if err := noteGenericErrorImpl(filename, impl, index >= separate, structs, ifaces); err != nil {
				return nil, placeError(filename, impl, err)
			}
			continue
		}
		target, err := resolveTypeEnv(impl.TargetType, structs, ifaces, nil)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", filename, lineOf(impl), err)
		}
		layout := layoutByClassName(structs, target.class)
		// A builtin error and the kernel's declaration of it share a class; the
		// name selects the one this package uses.
		if name, ok := typeNameOf(impl.TargetType); ok && structs[name] != nil && structs[name].className == target.class {
			layout = structs[name]
		}
		if target.kind != kindStruct || layout == nil {
			kernelRequired = kernelRequired || compilingWithoutKernel // for NamedError
			return nil, fmt.Errorf("%s:%d: impl Error needs a struct target", filename, lineOf(impl))
		}
		if index >= separate && layout.implementsError {
			continue // a separate implementation of the base serves it (§10.2.2)
		}
		if seen[layout.className] {
			return nil, fmt.Errorf("%s:%d: duplicate impl Error for %s", filename, lineOf(impl), layout.name)
		}
		seen[layout.className] = true
		message, cause, err := errorImplMethods(filename, impl, layout.name)
		if err != nil {
			return nil, err
		}
		self := layoutSelfType(layout)
		msgSig, err := errorMethodSig(filename, structs, ifaces, layout, message, self, stringType(), "message")
		if err != nil {
			return nil, err
		}
		causeSig, err := errorMethodSig(filename, structs, ifaces, layout, cause, self, errorCauseType(), "cause")
		if err != nil {
			return nil, err
		}
		layout.implementsError = true
		layout.errorMessageJVM = msgSig.jvm
		layout.errorCauseJVM = causeSig.jvm
		fns = append(fns, msgSig, causeSig)
	}
	generic, err := applyNotedErrorImpls(noted)
	return append(fns, generic...), err
}

func errorImplMethods(filename string, impl *ast.ImplementationDefinition, target string) (*ast.FunctionDefinition, *ast.FunctionDefinition, error) {
	methods := map[string]*ast.FunctionDefinition{}
	for _, def := range impl.Definitions {
		if def == nil || def.ID == nil {
			return nil, nil, fmt.Errorf("%s:%d: impl method is missing a name", filename, lineOf(impl))
		}
		if _, exists := methods[def.ID.Name]; exists {
			return nil, nil, fmt.Errorf("%s:%d: duplicate method %s", filename, lineOf(def), def.ID.Name)
		}
		methods[def.ID.Name] = def
	}
	message, cause := methods["message"], methods["cause"]
	if cause == nil {
		cause = defaultErrorCause(impl)
		methods["cause"] = cause
	}
	if message == nil || len(methods) != 2 {
		return nil, nil, fmt.Errorf("%s:%d: impl Error for %s needs message, and may have cause", filename, lineOf(impl), target)
	}
	return message, cause, nil
}

// defaultErrorCause is the kernel's `fn cause(self: Self) -> ?Error { nil }`
// for an implementation that does not write one.
func defaultErrorCause(impl *ast.ImplementationDefinition) *ast.FunctionDefinition {
	fn := ast.Fn("cause", []*ast.FunctionParameter{ast.Param("self", ast.Ty("Self"))},
		[]ast.Statement{ast.NewNilLiteral()}, ast.Nullable(ast.Ty("Error")), nil, nil, false, false)
	ast.SetSpan(fn, impl.Span())
	return fn
}

func errorMethodSig(filename string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, layout *structLayout, fn *ast.FunctionDefinition, self, ret valType, method string, bindings ...map[string]valType) (*fnSig, error) {
	var subst map[string]valType
	if len(bindings) > 0 {
		subst = bindings[0]
	}
	if fn.Body == nil || len(fn.GenericParams) > 0 || len(fn.Params) != 1 {
		return nil, fmt.Errorf("%s:%d: %s must be fn %s(self: Self)", filename, lineOf(fn), method, method)
	}
	_, got, err := paramType(fn.Params[0], structs, self, ifaces, subst)
	if err != nil {
		return nil, placeError(filename, fn, err)
	}
	if !got.same(self) {
		return nil, fmt.Errorf("%s:%d: %s receiver must be Self", filename, lineOf(fn), method)
	}
	actual := ret // the interface's, unless it is written again
	if fn.ReturnType != nil {
		if actual, err = resolveTypeEnv(fn.ReturnType, structs, ifaces, subst); err != nil {
			return nil, placeError(filename, fn, err)
		}
	}
	if !actual.same(ret) {
		return nil, fmt.Errorf("%s:%d: impl Error for %s method '%s' return type expected %s, got %s", filename, lineOf(fn), self, method, ret, actual)
	}
	jvm := "impl_Error_" + typeKey(self) + "_" + method
	return &fnSig{
		name:   jvm,
		jvm:    jvm,
		params: []valType{self},
		ret:    ret,
		desc:   methodDesc([]valType{self}, ret),
		fn:     fn,
		self:   self,
		subst:  subst,
	}, nil
}

func emitErrorInterface() ([]byte, error) {
	pool := newConstPool()
	payload, err := emitAbsentErrorPayload(pool)
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:   errorClass,
		super:  "java/lang/Object",
		access: 0x0601,
		methods: []methodInfo{
			payload,
			{access: 0x0401, name: "message", desc: "()Ljava/lang/String;", abstract: true},
			{access: 0x0401, name: "cause", desc: "()" + errorCauseType().descriptor(), abstract: true},
		},
		pool: pool,
	}
	return image.bytes(), nil
}

func emitErrorMethods(pool *constPool, layout *structLayout) ([]methodInfo, error) {
	if layout.errorMessageJVM != "" && !layout.runtimeErrorBoundary {
		message, err := emitErrorForward(pool, layout, "message", "()Ljava/lang/String;", layout.errorMessageJVM)
		if err != nil {
			return nil, err
		}
		cause, err := emitErrorForward(pool, layout, "cause", "()"+errorCauseType().descriptor(), layout.errorCauseJVM)
		if err != nil {
			return nil, err
		}
		return []methodInfo{message, cause}, nil
	}
	message, err := emitBuiltinMessage(pool, layout)
	if err != nil {
		return nil, err
	}
	cause, err := emitNilCause(pool, layout.className)
	if err != nil {
		return nil, err
	}
	return []methodInfo{message, cause}, nil
}

func emitErrorForward(pool *constPool, layout *structLayout, name, desc, target string) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.aload(0)
	owner := "L" + layout.className + ";"
	ret := desc[2:]
	a.invoke(0xb8, programClass, target, "("+owner+")"+ret, false)
	a.areturn()
	return a.finish(0x0001, name, desc)
}

func emitBuiltinMessage(pool *constPool, layout *structLayout) (methodInfo, error) {
	if text, ok := canonicalSyncMessage(layout.className); ok {
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
		a.ldcString(text)
		a.areturn()
		return a.finish(0x0001, "message", "()Ljava/lang/String;")
	}
	for _, field := range layout.fields {
		if (field.name == "message" || field.name == "details" || field.name == "operation") && field.typ.kind == kindString {
			a := newAssembler(pool)
			a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
			a.aload(0)
			a.getfield(layout.className, field.name, "Ljava/lang/String;")
			a.areturn()
			return a.finish(0x0001, "message", "()Ljava/lang/String;")
		}
	}
	if layout.className == futureErrorClass {
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: futureErrorClass})
		a.aload(0)
		a.getfield(futureErrorClass, "details", "Ljava/lang/String;")
		a.areturn()
		return a.finish(0x0001, "message", "()Ljava/lang/String;")
	}
	if layout.className == globalErrorClass {
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
		a.aload(0)
		a.getfield(layout.className, "message", "Ljava/lang/String;")
		a.areturn()
		return a.finish(0x0001, "message", "()Ljava/lang/String;")
	}
	if layout.name == "IndexError" {
		return emitIndexMessage(pool, layout)
	}
	if layout.name == "ShiftOutOfRangeError" {
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
		a.aload(0)
		a.getfield(layout.className, "shift", "J")
		a.invoke(0xb8, "able/prog/Numerics", "shiftErrorMessage", "(J)Ljava/lang/String;", false)
		a.areturn()
		return a.finish(0x0001, "message", "()Ljava/lang/String;")
	}
	if layout.name == "RangeError" {
		return emitRangeMessage(pool)
	}
	text := "Non-exhaustive match"
	switch layout.name {
	case "DivisionByZeroError":
		text = "division by zero"
	case "NegativeExponentError":
		text = "Negative integer exponent is not supported"
	case "UnwrapError":
		text = "unwrapped nil"
	}
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.ldcString(text)
	a.areturn()
	return a.finish(0x0001, "message", "()Ljava/lang/String;")
}

func emitIndexMessage(pool *constPool, layout *structLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: indexErrorClass})
	appendField := func(name string) {
		a.aload(0)
		a.getfield(indexErrorClass, name, "J")
		for _, field := range layout.fields {
			if field.name == name && field.typ.unsigned {
				a.invoke(0xb8, "java/lang/Long", "toUnsignedString", "(J)Ljava/lang/String;", false)
				a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
				return
			}
		}
		a.invoke(0xb6, "java/lang/StringBuilder", "append", "(J)Ljava/lang/StringBuilder;", true)
	}
	a.newObject("java/lang/StringBuilder")
	a.dup()
	a.invoke(0xb7, "java/lang/StringBuilder", "<init>", "()V", true)
	a.ldcString("index ")
	a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
	appendField("index")
	a.ldcString(" out of bounds for length ")
	a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
	appendField("length")
	a.invoke(0xb6, "java/lang/StringBuilder", "toString", "()Ljava/lang/String;", true)
	a.areturn()
	return a.finish(0x0001, "message", "()Ljava/lang/String;")
}

func emitRangeMessage(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: rangeErrorClass})
	a.aload(0)
	a.getfield(rangeErrorClass, "message", "Ljava/lang/String;")
	a.areturn()
	return a.finish(0x0001, "message", "()Ljava/lang/String;")
}

func emitNilCause(pool *constPool, className string) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: className})
	a.newObject(outcomeClass)
	a.dup()
	a.invoke(0xb7, outcomeClass, "<init>", "()V", true)
	a.areturn()
	return a.finish(0x0001, "cause", "()"+errorCauseType().descriptor())
}
