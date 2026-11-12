package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

var semanticArrayMethodNames = []string{
	"size", "len", "push", "pop", "is_empty", "clear",
	"clone_shallow", "refresh_metadata", "read_slot", "write_slot", "reserve",
	"get", "first", "last",
}

// Array is the existing language/kernel buffer boundary. Reuse its typed
// operations and the ordinary callable ABI; nominal containers keep their
// declaration-based method resolution.
func semanticArrayMethodShape(receiver valType, name string) funcShape {
	switch name {
	case "size", "len":
		return funcShape{ret: arrayCountType(name)}
	case "push":
		return funcShape{params: []valType{*receiver.elem}, ret: valType{kind: kindVoid}}
	case "read_slot":
		return funcShape{params: []valType{integerType(32, false)}, ret: *receiver.elem}
	case "write_slot":
		return funcShape{params: []valType{integerType(32, false), *receiver.elem}, ret: valType{kind: kindVoid}}
	case "reserve":
		return funcShape{params: []valType{integerType(32, false)}, ret: valType{kind: kindVoid}}
	case "pop", "first", "last":
		return funcShape{ret: outcomeType(kindOption, *receiver.elem)}
	case "get":
		return funcShape{params: []valType{integerType(32, false)}, ret: outcomeType(kindOption, *receiver.elem)}
	case "is_empty":
		return funcShape{ret: boolType()}
	case "clone_shallow":
		return funcShape{ret: receiver}
	default:
		return funcShape{ret: valType{kind: kindVoid}}
	}
}

func semanticArrayMethodType(receiver valType, expr *ast.MemberAccessExpression) (valType, bool) {
	if receiver.kind != kindArray || receiver.elem == nil || expr == nil {
		return valType{}, false
	}
	id, ok := expr.Member.(*ast.Identifier)
	if !ok {
		return valType{}, false
	}
	for _, name := range semanticArrayMethodNames {
		if id.Name == name {
			shape := semanticArrayMethodShape(receiver, name)
			return funcType(shape.params, shape.ret), true
		}
	}
	return valType{}, false
}

// The receiver is already evaluated. Save it before constructing the closure so
// no uninitialized object crosses a conversion or exception handler.
func (g *gen) emitArrayBoundMember(receiver valType, expr *ast.MemberAccessExpression) (valType, error) {
	class, function, err := g.semanticArrayBoundMember(receiver, expr.Member.(*ast.Identifier).Name)
	if err != nil {
		return valType{}, err
	}
	saved := g.allocDynamicCallStage(receiver)
	g.store(saved.slot, receiver)
	g.a.newObject(class)
	g.a.dup()
	g.load(saved.slot, receiver)
	g.a.invoke(0xb7, class, "<init>", methodDesc([]valType{receiver}, valType{kind: kindVoid}), true)
	return function, nil
}

// Deliberately do not implement hasMember: a native method is a fallback after
// stored fields and the visible callable pool, unlike a Future handle member.
func (g *gen) semanticArrayMembers(pool *constPool, class string, receiver valType) ([]methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, fieldValueType().vinfo())
	a.noteLocal(2, stringType().vinfo())
	context := g.callableConversionContext(a, 3)
	context.bindings, context.overlay = nil, nil
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	locals := append([]vinfo(nil), a.locals...)
	for _, name := range semanticArrayMethodNames {
		next := context.fresh("array_member_next")
		a.aload(2)
		a.ldcString(name)
		a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		a.ifBranch(0x99, next)
		boundClass, function, err := g.semanticArrayBoundMember(receiver, name)
		if err != nil {
			return nil, err
		}
		a.newObject(boundClass)
		a.dup()
		a.aload(1)
		a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		a.checkcast(receiver.class)
		a.invoke(0xb7, boundClass, "<init>", methodDesc([]valType{receiver}, valType{kind: kindVoid}), true)
		if err := context.emitSemanticValue(function); err != nil {
			return nil, err
		}
		a.areturn()
		a.setStack(nil)
		a.locals = append([]vinfo(nil), locals...)
		a.label(next)
	}
	a.aconstNull()
	a.checkcast(fieldValueClass)
	a.areturn()
	member, err := a.finish(0x0001, "fallbackMember", methodDesc([]valType{fieldValueType(), stringType()}, fieldValueType()))
	return []methodInfo{member}, err
}

func (g *gen) semanticArrayBoundMember(receiver valType, name string) (string, valType, error) {
	shape := semanticArrayMethodShape(receiver, name)
	function := funcType(shape.params, shape.ret)
	key := sha256.Sum256([]byte(name + ":" + typeIdentity(receiver) + dictionarySpecKey(receiver)))
	class := fmt.Sprintf("able/prog/ArrayMember_%x", key[:12])
	for _, known := range lambdaClasses {
		if known.name == class {
			return class, function, nil
		}
	}
	index := len(lambdaClasses)
	lambdaClasses = append(lambdaClasses, namedBytes{name: class})
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, receiver.vinfo())
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	a.aload(1)
	a.putfield(class, "receiver", receiver.descriptor())
	a.retV()
	init, err := a.finish(0x0001, "<init>", methodDesc([]valType{receiver}, valType{kind: kindVoid}))
	if err != nil {
		return "", valType{}, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	bindings := map[string]binding{}
	var arguments []ast.Expression
	slot := 1
	for i, parameter := range shape.params {
		arg := fmt.Sprintf("$array_member_argument_%d", i)
		a.noteLocal(slot, parameter.vinfo())
		bindings[arg] = binding{slot: slot, typ: parameter}
		arguments = append(arguments, ast.ID(arg))
		slot += parameter.slots()
	}
	context := g.callableConversionContext(a, slot)
	context.bindings, context.overlay, context.boxed, context.localVersions = bindings, nil, nil, nil
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	a.aload(0)
	a.getfield(class, "receiver", receiver.descriptor())
	result, err := context.emitArrayMethod(receiver, name, arguments, nil, true)
	if err != nil {
		return "", valType{}, err
	}
	if result.kind == kindVoid {
		context.emitUnit()
	}
	context.rawReturn(valueType(result))
	call, err := a.finish(0x0001, "call", methodDesc(shape.params, valueType(shape.ret)))
	if err != nil {
		return "", valType{}, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.aload(0)
	a.getfield(class, "receiver", receiver.descriptor())
	a.areturn()
	receiverMethod, err := a.finish(0x0001, "$nativeReceiver", "()Ljava/lang/Object;")
	if err != nil {
		return "", valType{}, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.ldcString(name)
	a.areturn()
	nameMethod, err := a.finish(0x0001, "$nativeMemberName", "()Ljava/lang/String;")
	if err != nil {
		return "", valType{}, err
	}
	body, err := context.finishFunctionClass(&classImage{name: class, super: "java/lang/Object", access: 0x0031,
		pool: pool, interfaces: []string{function.class, "able/prog/NativeMembers$Bound"}, methods: []methodInfo{init, call, receiverMethod, nameMethod},
		fields: []fieldInfo{{access: 0x0012, name: "receiver", desc: receiver.descriptor()}}}, function)
	lambdaClasses[index].body = body
	return class, function, err
}
