package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Producer-owned capabilities follow semantic leaves, including fields and
// nested sums. Static/native storage never acquires these adapters.
func (g *gen) attachSemanticView(typ valType, sourceFields ...bool) error {
	standalone := len(sourceFields) > 0 && sourceFields[0]
	if g.nominalClass != "" && !standalone && fieldValueKind(typ) == 0 && typ.kind != kindPolyFunc {
		return g.nameSemanticView(typ)
	}
	fields := standalone && typ.kind == kindStruct && g.layoutByClass(typ.class) != nil
	if typ.kind == kindPolyFunc {
		if plan := genericLambdaPlanForType(typ); describePolymorphicSource(plan) != nil && !plan.template.home.dynamicSource {
			scopedCallsNeeded = true
		}
		g.a.getstatic("able/prog/PolyCalls", "VIEW", "L"+fieldValueClass+"$ValueView;")
		g.a.invoke(0xb6, fieldValueClass, "withValueView", "(L"+fieldValueClass+"$ValueView;)"+fieldValueType().descriptor(), true)
		return nil
	}
	class, err := g.semanticView(typ, fields)
	if err != nil || class == "" {
		return err
	}
	g.a.getstatic(class, "INSTANCE", "L"+class+";")
	g.a.invoke(0xb6, fieldValueClass, "withValueView", "(L"+fieldValueClass+"$ValueView;)"+fieldValueType().descriptor(), true)
	return nil
}

// nameSemanticView gives a field of a nominal class its view by name. The
// FieldValue's type owner is that class; its loader holds the view, or holds
// none when the type has no capabilities in that program.
func (g *gen) nameSemanticView(typ valType) error {
	context := *g
	context.nominalClass = ""
	class, err := context.semanticView(typ, false)
	if err != nil {
		return err
	}
	g.a.ldcString(g.nameNominalView("view", typ, class))
	g.a.invoke(0xb6, fieldValueClass, "withNamedView", "(Ljava/lang/String;)"+fieldValueType().descriptor(), true)
	return nil
}

// semanticView emits the view class of a type's capabilities and returns its
// name, or "" when there are none.
func (g *gen) semanticView(typ valType, fields bool) (string, error) {
	if typ.kind == kindFunc {
		if _, known := knownFunctionShape(typ); !known {
			return "", nil
		}
	}
	operators, err := g.semanticOperators(typ)
	if err != nil {
		return "", err
	}
	members, err := g.semanticInterfaceMethods(typ)
	if err != nil {
		return "", err
	}
	iteration, err := g.semanticIteration(typ)
	if err != nil {
		return "", err
	}
	var getter, setter, callable *callableCandidate
	if typ.kind != kindFuture && typ.kind != kindArray && typ.kind != kindFunc {
		var err error
		getter, err = g.semanticIndexGetter(typ)
		if err != nil {
			return "", err
		}
		setter, err = g.semanticIndexSetter(typ, getter)
		if err != nil {
			return "", err
		}
		callable, err = g.semanticProtocolValue(typ, "Apply", "apply")
		if err != nil {
			return "", err
		}
		if getter == nil && callable == nil && len(operators) == 0 && len(members) == 0 && !iteration.offered() && !semanticErrorReceiver(typ) && !fields {
			return "", nil
		}
	}
	key := typeIdentity(typ) + dictionarySpecKey(typ)
	if fields {
		key += ":fields:" + g.foreignAdapterScope()
	}
	if getter != nil {
		key += ":" + getter.bound.iface.className + ":" + interfaceMethodJVM(getter.bound.method)
	}
	if setter != nil {
		key += ":" + setter.bound.iface.className + ":" + interfaceMethodJVM(setter.bound.method)
	}
	if callable != nil {
		key += ":" + callable.bound.iface.className + ":" + interfaceMethodJVM(callable.bound.method)
	}
	for _, operator := range operators {
		key += ":" + operator.op + ":" + operator.method.bound.iface.className + ":" + interfaceMethodJVM(operator.method.bound.method)
	}
	for _, member := range members {
		key += ":member:" + member.method.name + ":" + interfaceMethodJVM(member.method)
	}
	key += iteration.key()
	sum := sha256.Sum256([]byte(key))
	class := fmt.Sprintf("able/prog/SemanticView_%x", sum[:12])
	if semanticErrorReceiver(typ) && getter == nil && setter == nil && callable == nil && len(operators) == 0 && !iteration.offered() {
		class = semanticErrorViewClass
	}
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		// A recursive Index may return its receiver type. Claim the name before
		// encoding that result so its semantic leaf can reference this view.
		index := len(lambdaClasses)
		lambdaClasses = append(lambdaClasses, namedBytes{name: class})
		body, err := g.semanticViewClass(class, typ, getter, setter, callable, operators, members, iteration, fields)
		if err != nil {
			return "", err
		}
		lambdaClasses[index].body = body
	}
	return class, nil
}

func (g *gen) semanticIndexGetter(typ valType) (*callableCandidate, error) {
	return g.semanticProtocolValue(typ, "Index", "get")
}

func (g *gen) semanticProtocolValue(typ valType, protocol, name string) (*callableCandidate, error) {
	if typ.kind != kindStruct && typ.kind != kindInterface && typ.kind != kindUnion && (typ.kind != kindChannel || protocol != "Iterable") {
		return nil, nil
	}
	var methods []boundMethod
	if typ.kind == kindInterface {
		iface, err := interfaceValueLayout(typ, g.structs, g.ifaces)
		if err != nil {
			return nil, err
		}
		if iface != nil {
			for _, method := range iface.methods {
				if method.name == name {
					methods = append(methods, boundMethod{iface: iface, method: interfaceValueMethod(iface, method)})
				}
			}
		}
	}
	if len(methods) == 0 {
		// Packing is an inventory operation. Demanding every implementation here
		// would materialize unrelated generic proofs and change their semantics.
		carrier := implementationCarrierLayout(typ, g.structs)
		for _, layout := range implementationLayoutsWithCarrier(typ, carrier) {
			for _, bound := range layout.methodImpls {
				if bound.method.name == name && !bound.method.static && dictionaryAllows(typ, bound.iface) {
					methods = append(methods, bound)
				}
			}
		}
	}
	var candidates []*callableCandidate
	for _, method := range methods {
		if !interfaceHasProtocol(method.iface, protocol, map[*ifaceLayout]bool{}) ||
			method.method.staticOnly && typ.kind == kindInterface || protocol == "Index" && len(method.method.params) != 1 {
			continue
		}
		ret := method.method.ret
		if method.method.selfRet {
			ret = methodSelfResult(typ, method)
		}
		if protocol == "Index" && (ret.kind != kindResult || ret.elem == nil) {
			continue
		}
		bound := method
		params := append([]valType{methodReceiverType(typ, method)}, method.method.params...)
		candidates = append(candidates, &callableCandidate{bound: &bound, params: params, ret: ret,
			patterns: concreteCallableShapes(params), arguments: []ast.Expression{ast.ID("$key")}})
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	for _, candidate := range candidates[1:] {
		if !sameParameterTypes(candidate.params[1:], candidates[0].params[1:]) {
			return nil, nil // Runtime-dependent overloads need a distinct dispatch plan.
		}
	}
	selected, err := g.selectCallable(candidates, name)
	if err != nil {
		return nil, nil // Packing a value does not invoke or select an ambiguous protocol.
	}
	return selected, nil
}

func (g *gen) semanticViewClass(class string, typ valType, getter, setter, callable *callableCandidate, operators []semanticOperator, members []boundMethod, iteration iterationView, fields bool) ([]byte, error) {
	pool := newConstPool()
	var methods []methodInfo
	if typ.kind == kindFuture {
		var err error
		methods, err = emitSemanticFutureView(pool, class, typ)
		if err != nil {
			return nil, err
		}
	} else {
		var err error
		methods, err = emitSemanticViewInit(pool, class, iteration.publish(class, typ)...)
		if err != nil {
			return nil, err
		}
		// Only Futures use observe; other capabilities retain the same snapshot.
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		a.iconst(0)
		a.ireturn()
		observes, err := a.finish(0x0001, "observes", "()Z")
		if err != nil {
			return nil, err
		}
		methods = append(methods, observes)
		a = newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		a.noteLocal(1, nilType().vinfo())
		emitStateThrow(a, "only Futures request an observed value")
		observe, err := a.finish(0x0001, "observe", "(Ljava/lang/Object;)"+fieldValueType().descriptor())
		if err != nil {
			return nil, err
		}
		methods = append(methods, observe)
		if semanticErrorReceiver(typ) {
			members, err := emitSemanticErrorMembers(pool, class)
			if err != nil {
				return nil, err
			}
			methods = append(methods, members...)
		}
		if fields {
			read, err := g.semanticFieldRead(pool, class, typ)
			if err != nil {
				return nil, err
			}
			methods = append(methods, read)
		}
		if len(members) != 0 {
			capabilities, err := g.semanticInterfaceMembers(pool, class, typ, members)
			if err != nil {
				return nil, err
			}
			methods = append(methods, capabilities...)
		}
		if typ.kind == kindArray {
			metadata, err := g.semanticArrayMetadata(pool, class, typ)
			if err != nil {
				return nil, err
			}
			methods = append(methods, metadata...)
			members, err := g.semanticArrayMembers(pool, class, typ)
			if err != nil {
				return nil, err
			}
			methods = append(methods, members...)
		}
		if typ.kind == kindArray || getter != nil {
			get, err := g.semanticIndexRead(pool, class, typ, getter)
			if err != nil {
				return nil, err
			}
			methods = append(methods, get)
		}
		if typ.kind == kindArray || setter != nil {
			set, err := g.semanticIndexWrite(pool, typ, setter)
			if err != nil {
				return nil, err
			}
			methods = append(methods, set)
		}
		if typ.kind == kindArray && typ.elem != nil && typ.elem.same(longType()) {
			access, err := g.semanticIndexRange(pool, typ)
			if err != nil {
				return nil, err
			}
			methods = append(methods, access)
		}
		steps, err := g.semanticIterationViews(pool, class, typ, iteration)
		if err != nil {
			return nil, err
		}
		methods = append(methods, steps...)
		if typ.kind == kindFunc || callable != nil {
			calls, err := g.semanticCallableViews(pool, class, typ, callable)
			if err != nil {
				return nil, err
			}
			methods = append(methods, calls...)
		}
		if len(operators) != 0 {
			operations, err := g.semanticOperatorViews(pool, class, typ, operators)
			if err != nil {
				return nil, err
			}
			methods = append(methods, operations...)
		}
	}
	viewInterface := fieldValueClass + "$ValueView"
	if typ.kind != kindFuture {
		viewInterface = fieldValueClass + "$NonObservingView"
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031,
		pool: pool, interfaces: []string{viewInterface}, methods: methods,
		fields: []fieldInfo{{access: 0x0019, name: "INSTANCE", desc: "L" + class + ";"}}}).bytes(), nil
}

func (g *gen) semanticIndexRead(pool *constPool, class string, typ valType, getter *callableCandidate) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, fieldValueType().vinfo())
	a.noteLocal(2, fieldValueType().vinfo())
	context := g.callableConversionContext(a, 3)
	context.bindings, context.overlay, context.boxed, context.localVersions = map[string]binding{}, nil, nil, nil
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	keyType := longType()
	if getter != nil {
		keyType = getter.params[1]
	}
	a.aload(2)
	context.adoptBoundaryInteger(keyType)
	if err := context.coerce(fieldValueType(), keyType, nil); err != nil {
		return methodInfo{}, err
	}
	key := context.allocDynamicCallStage(keyType)
	context.store(key.slot, key.typ)
	context.bindings["$key"] = key
	a.aload(1)
	a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
	context.unbox(typ)
	var result valType
	var err error
	if getter != nil {
		result, err = context.emitProtocolMethod(getter, typ, nil)
	} else {
		context.load(key.slot, key.typ)
		result, err = context.emitNativeArrayRead(typ, nil, false)
	}
	if err != nil {
		return methodInfo{}, err
	}
	if err := context.emitSemanticValue(result); err != nil {
		return methodInfo{}, err
	}
	a.areturn()
	return a.finish(0x0001, "get", methodDesc([]valType{fieldValueType(), fieldValueType()}, fieldValueType()))
}
