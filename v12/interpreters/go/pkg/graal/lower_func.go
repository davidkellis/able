package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

var funcIfaces map[string]valType
var funcShapes map[string]funcShape
var lambdaInfos []methodInfo
var lambdaClasses []namedBytes
var lambdaSerial int

type namedBytes struct {
	name string
	body []byte
}

type funcShape struct {
	params []valType
	ret    valType
}

func funcType(params []valType, ret valType) valType {
	return registeredCallable(callableShapeType(params, ret))
}

func registeredCallable(typ valType) valType {
	shape := funcShapes[typ.class]
	if funcIfaces == nil {
		funcIfaces = map[string]valType{}
	}
	abiType := valType{kind: kindFunc, class: typ.class, elem: &shape.ret, arguments: shape.params}
	funcIfaces[typ.class] = eraseTypeEvidence(abiType)
	return typ
}

// Semantic identities need the complete shape without requiring an emitted
// callable interface. Actual function carriers register that interface above.
func callableShapeType(params []valType, ret valType) valType {
	ret = valueType(ret)
	return callableWithABI(params, ret, callableABIShape(funcShape{params: params, ret: ret}))
}

// callableWithABI is callableShapeType for a shape whose ABI form is known.
func callableWithABI(params []valType, ret valType, abi funcShape) valType {
	copied := ret
	class := funcClass(abi.params, abi.ret)
	copiedParams := append([]valType(nil), params...)
	typ := valType{kind: kindFunc, class: class, elem: &copied, arguments: copiedParams}
	if funcShapes == nil {
		funcShapes = map[string]funcShape{}
	}
	storageParams := make([]valType, len(abi.params))
	for i, parameter := range abi.params {
		storageParams[i] = eraseTypeEvidence(parameter)
	}
	funcShapes[class] = funcShape{params: storageParams, ret: eraseTypeEvidence(abi.ret)}
	return typ
}

func funcClass(params []valType, ret valType) string {
	switch len(params) {
	case 0:
		return "able/prog/Fn0_" + variantKey(ret)
	case 1:
		return "able/prog/Fn1_" + variantKey(params[0]) + "_" + variantKey(ret)
	default:
		parts := make([]string, 0, len(params)+2)
		parts = append(parts, fmt.Sprintf("able/prog/Fn%d", len(params)))
		for _, param := range params {
			parts = append(parts, variantKey(param))
		}
		parts = append(parts, variantKey(ret))
		return "able/prog/" + strings.Join(parts, "_")
	}
}

func resolveFuncType(expr *ast.FunctionTypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, error) {
	if expr == nil || expr.ReturnType == nil {
		return valType{}, fmt.Errorf("this function type is not lowered yet")
	}
	params := make([]valType, 0, len(expr.ParamTypes))
	for _, param := range expr.ParamTypes {
		typ, err := resolveTypeEnv(param, structs, ifaces, subst)
		if err != nil {
			return valType{}, err
		}
		params = append(params, valueType(typ))
	}
	ret, err := resolveTypeEnv(expr.ReturnType, structs, ifaces, subst)
	if err != nil {
		return valType{}, err
	}
	return funcType(params, ret), nil
}

func needsExpectedLambda(lambda *ast.LambdaExpression) bool {
	if lambda == nil || len(lambda.GenericParams) != 0 || len(lambda.WhereClause) != 0 {
		return false
	}
	if lambda.ReturnType == nil {
		return true
	}
	for _, param := range lambda.Params {
		if param != nil && param.ParamType == nil {
			return true
		}
	}
	return false
}

func (g *gen) noteExpectedLambda(expr ast.Expression, expected valType) error {
	lambda, ok := expr.(*ast.LambdaExpression)
	if !ok || !needsExpectedLambda(lambda) {
		return nil
	}
	for (expected.kind == kindOption || expected.kind == kindResult) && expected.elem != nil {
		expected = *expected.elem
	}
	if expected.kind == kindUnion {
		// A union with one function member of the lambda's arity types it.
		var only *valType
		for _, member := range patternAlternatives(expected) {
			if shape, ok := knownFunctionShape(member); ok && member.kind == kindFunc && len(shape.params) == len(lambda.Params) {
				if only != nil {
					return g.fail(lambda, "this function is not lowered yet")
				}
				copy := member
				only = &copy
			}
		}
		if only != nil {
			expected = *only
		}
	}
	if expected.kind == kindInterface {
		callable, ok := g.applyContext(expected)
		if !ok {
			for _, param := range lambda.Params {
				if param != nil && param.ParamType == nil {
					return g.fail(lambda, "cannot infer this function's parameter types from an interface; annotate them")
				}
			}
			return nil // An implementation for functions may supply the interface.
		}
		expected = callable
	}
	if expected.kind != kindFunc || expected.elem == nil {
		return g.fail(lambda, "this function is not lowered yet")
	}
	shape, ok := knownFunctionShape(expected)
	if !ok || len(shape.params) != len(lambda.Params) {
		return g.fail(lambda, "this function is not lowered yet")
	}
	original := lambda
	copied := *lambda
	copied.Params = make([]*ast.FunctionParameter, len(lambda.Params))
	for i, parameter := range lambda.Params {
		if parameter != nil {
			copy := *parameter
			copied.Params[i] = &copy
		}
	}
	lambda = &copied
	for i, param := range lambda.Params {
		if param == nil || param.ParamType != nil {
			continue
		}
		typeExpr, ok := typeExprOf(shape.params[i])
		if !ok {
			return g.fail(lambda, "this function is not lowered yet")
		}
		param.ParamType = typeExpr
	}
	if lambda.ReturnType == nil {
		retExpr, ok := typeExprOf(shape.ret)
		if !ok {
			return g.fail(lambda, "this function is not lowered yet")
		}
		lambda.ReturnType = retExpr
	}
	if g.contextualLambdas == nil {
		g.contextualLambdas = map[*ast.LambdaExpression]*ast.LambdaExpression{}
	}
	g.contextualLambdas[original] = lambda
	return nil
}

// applyContext is the function type that an `Apply Args Result` value has as a
// callable (spec 7.4.4).
func (g *gen) applyContext(typ valType) (valType, bool) {
	if typ.kind != kindInterface {
		return valType{}, false
	}
	layout := interfaceLayoutForClass(g.ifaces, typ.class)
	if layout == nil || layout.name != "Apply" {
		return valType{}, false
	}
	for _, method := range layout.methods {
		if method.name == "apply" && !method.generic {
			return funcType(method.params, method.ret), true
		}
	}
	return valType{}, false
}

// callableHint is the function type that selects a declaration of an
// overloaded value from the expected type.
func (g *gen) callableHint() (valType, bool) {
	if !g.hinted {
		return valType{}, false
	}
	return g.callableContext(g.hint)
}

// callableContext is a function type, or the one function member of a union
// or `?(i32 -> String)`.
func (g *gen) callableContext(typ valType) (valType, bool) {
	if typ.kind == kindFunc {
		return typ, true
	}
	if callable, ok := g.applyContext(typ); ok {
		return callable, true
	}
	switch typ.kind {
	case kindOption, kindResult, kindUnion:
	default:
		return valType{}, false
	}
	var found valType
	count := 0
	for _, member := range patternAlternatives(typ) {
		if member.kind == kindFunc {
			found = member
			count++
		}
	}
	return found, count == 1
}

func (g *gen) lambdaType(lambda *ast.LambdaExpression) (valType, error) {
	if lambda != nil && len(lambda.GenericParams) != 0 {
		plan, err := g.genericLambda(lambda)
		if err != nil {
			return valType{}, err
		}
		return plan.typ, nil
	}
	written := lambda
	if contextual := g.contextualLambdas[lambda]; contextual != nil {
		lambda = contextual
	} else if typed := g.instanceLambda(lambda); typed != nil {
		lambda = typed
	} else if g.opensValue(lambda) {
		lambda = g.openLambda(lambda)
	}
	if lambda == nil {
		return valType{}, g.fail(lambda, "this function is not lowered yet")
	}
	params := make([]valType, 0, len(lambda.Params))
	for _, param := range lambda.Params {
		_, typ, err := paramType(param, g.structs, g.fn.self, g.ifaces, g.subst)
		if err != nil && param != nil && param.ParamType == nil {
			err = g.untypedValue(written, err)
		}
		if err != nil {
			return valType{}, err
		}
		params = append(params, valueType(typ))
	}
	var ret valType
	if lambda.ReturnType == nil {
		if name := localFunctionNames[lambda]; name != "" {
			if typ, found, err := g.localReturnValue(name); found || err != nil {
				return typ, err
			}
		}
		sig := g.lambdaInferenceSig(lambda, params)
		sig.inferReturn = true
		var err error
		ret, err = g.reusedLambdaBody(lambda, sig, func() (valType, error) { return g.functionReturn(sig) })
		if err != nil {
			return valType{}, err
		}
		if sig.inferredAbrupt {
			if g.divergingLambdas == nil {
				g.divergingLambdas = map[*ast.LambdaExpression]bool{}
			}
			g.divergingLambdas[written] = true
		}
	} else {
		var err error
		ret, err = resolveTypeEnv(lambda.ReturnType, g.structs, g.ifaces, g.subst)
		if err != nil {
			return valType{}, err
		}
	}
	return funcType(params, ret), nil
}

// lambdaInferenceSig describes a lambda body for inference: it sees the
// enclosing frame's bindings as captures.
func (g *gen) lambdaInferenceSig(lambda *ast.LambdaExpression, params []valType) *fnSig {
	def := &ast.FunctionDefinition{ID: ast.NewIdentifier("lambda"), Body: lambdaBlock(lambda), Params: lambda.Params}
	sig := &fnSig{name: "lambda", fn: def, params: params, self: g.fn.self, subst: g.subst, dynImports: g.capturedDynImports(), home: g.fn.home, defaultIface: g.fn.defaultIface, defaultOwner: g.fn.defaultOwner}
	sig.lexicalReturns = g.localReturnContext()
	for _, name := range lambdaFree(lambda) {
		if bound, ok := g.lookupBinding(name); ok {
			sig.captureNames = append(sig.captureNames, name)
			sig.captureTypes = append(sig.captureTypes, bound.typ)
			if missing := g.undefinedSlots[bound.slot]; missing != "" {
				if sig.undefinedCaptures == nil {
					sig.undefinedCaptures = map[string]string{}
				}
				sig.undefinedCaptures[name] = missing
			}
		}
	}
	return sig
}

func lambdaBlock(lambda *ast.LambdaExpression) *ast.BlockExpression {
	if block, ok := lambda.Body.(*ast.BlockExpression); ok {
		return block
	}
	if expr, ok := lambda.Body.(ast.Expression); ok {
		return &ast.BlockExpression{Body: []ast.Statement{expr}}
	}
	return nil
}

func (g *gen) emitLambda(lambda *ast.LambdaExpression) (valType, error) {
	if lambda != nil && len(lambda.GenericParams) != 0 {
		return g.emitGenericLambda(lambda)
	}
	localName := fixedLocalName(lambda)
	if contextual := g.contextualLambdas[lambda]; contextual != nil {
		lambda = contextual
	} else if typed := g.instanceLambda(lambda); typed != nil {
		lambda = typed
	}
	if lambda == nil || len(lambda.GenericParams) != 0 || len(lambda.WhereClause) != 0 {
		return valType{}, g.fail(lambda, "this function is not lowered yet")
	}
	ret, err := g.lambdaType(lambda)
	if err != nil {
		return valType{}, err
	}
	block := lambdaBlock(lambda)
	if block == nil {
		return valType{}, g.fail(lambda, "lambda is missing a body")
	}
	jvm := fmt.Sprintf("lam_%d", lambdaSerial)
	lambdaSerial++
	def := &ast.FunctionDefinition{ID: ast.NewIdentifier(jvm), Body: block, ReturnType: lambda.ReturnType, Params: lambda.Params}
	noteLambdaBody(block)
	caps := g.lambdaCaptures(lambda)
	sig := &fnSig{
		name:              jvm,
		jvm:               jvm,
		params:            functionShape(ret).params,
		ret:               *ret.elem,
		fn:                def,
		subst:             g.subst,
		self:              g.fn.self,
		captureNames:      captureNames(caps),
		captureTypes:      captureTypes(caps),
		undefinedCaptures: captureUndefined(caps),
		dynImports:        g.capturedDynImports(),
		home:              g.fn.home,
		defaultIface:      g.fn.defaultIface, defaultOwner: g.fn.defaultOwner,
		lexicalReturns: g.localReturnContext(),
		localName:      localName,
		nextRound:      splitRounds[lambda],
	}
	sig.desc = closureDesc(caps, sig.params, sig.ret)
	info, err := emitFunction(g.file, g.a.pool, sig, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs)
	if err != nil {
		return valType{}, err
	}
	lambdaInfos = append(lambdaInfos, info)
	class := fmt.Sprintf("able/prog/Lam_%d", len(lambdaClasses))
	body, err := g.emitLambdaClass(class, ret, jvm, sig.desc, cellClasses(caps), g.callableTaskProof(lambda, sig))
	if err != nil {
		return valType{}, err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	g.a.newObject(class)
	g.a.dup()
	for _, cap := range caps {
		g.a.aload(cap.cell)
	}
	g.a.invoke(0xb7, class, "<init>", cellInitDesc(caps), true)
	return ret, nil
}

func (g *gen) funcCallValueType(call *ast.FunctionCall) (valType, bool, error) {
	if _, sig, found, err := g.genericLambdaCall(call); found || err != nil {
		if err != nil {
			return valType{}, true, err
		}
		return funcType(sig.params, sig.ret), true, nil
	}
	if _, found := g.dynFunctionBinding(call.Callee); found {
		return valType{}, false, nil
	}
	if id, ok := call.Callee.(*ast.Identifier); ok {
		bound, ok := g.lookupBinding(id.Name)
		if !ok {
			if _, found, err := g.localReturnValue(id.Name); err != nil {
				return valType{}, true, err
			} else if !found {
				return valType{}, false, nil
			}
		} else {
			typ, err := g.nilCheckedType(id, bound.typ)
			if err != nil {
				return valType{}, true, err
			}
			if view := g.dynamicCallableType(typ); view.kind != kindFunc && view.kind != kindUnion {
				return valType{}, false, nil
			}
		}
	} else if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		field, found, err := g.packageGlobal(member)
		if err != nil {
			return valType{}, true, err
		}
		if found {
			if view := g.dynamicCallableType(field.typ); view.kind != kindFunc && view.kind != kindUnion {
				return valType{}, false, nil
			}
		} else if g.inDynamicRealm() && !member.Safe {
			receiver, err := g.inferMemberReceiver(member, call)
			if err != nil {
				return valType{}, false, nil
			}
			field, found := g.callableValueField(receiver, member)
			if !found || g.fieldCallableType(receiver, member, field).kind != kindFunc {
				return valType{}, false, nil
			}
		} else {
			return valType{}, false, nil
		}
	}
	typ, err := g.inferType(call.Callee)
	if err != nil {
		return valType{}, true, err
	}
	typ = g.dynamicCallableType(typ)
	if typ.kind == kindUnion {
		var found bool
		typ, found, err = g.unionCallableSignature(typ)
		if err != nil || !found {
			return valType{}, false, err
		}
	}
	if typ.kind != kindFunc || typ.elem == nil {
		return valType{}, false, nil
	}
	shape := functionShape(typ)
	if len(call.TypeArguments) != 0 {
		return valType{}, true, g.fail(call, "this callable value is monomorphic")
	}
	if len(completeCallArguments(shape.params, call.Arguments)) != len(shape.params) {
		return valType{}, true, g.fail(call, "this function expects %d arguments", len(shape.params))
	}
	return typ, true, nil
}

func (g *gen) emitFuncCall(call *ast.FunctionCall) (valType, bool, error) {
	if done, err := g.repeatLocal(g.repeated(), call); done || err != nil {
		return valType{kind: kindNever}, true, err
	}
	if g.openCallableValue(call) {
		result, err := g.emitOpenCallable(call)
		return result, true, err
	}
	if typ, found, err := g.emitFiniteCallableCall(call); found || err != nil {
		return typ, found, err
	}
	if plan, sig, found, err := g.genericLambdaCall(call); found || err != nil {
		if err != nil {
			return valType{}, true, err
		}
		if done, err := g.repeatLocal(sig, call); done || err != nil {
			return valType{kind: kindNever}, true, err
		}
		return sig.ret, true, g.emitGenericLambdaCall(plan, sig, call)
	}
	target, found, err := g.funcCallValueType(call)
	if !found || err != nil {
		return valType{}, found, err
	}
	shape := functionShape(target)
	if ret, found, err := g.emitUnionFuncCall(call, target); found || err != nil {
		return ret, found, err
	}
	if g.dynamicCallableNeedsCheck(call.Callee) {
		if err := g.emitDynamicCallStack(call, target, shape.params, false); err != nil {
			return valType{}, true, err
		}
		if err := g.invokeFunctionValue(target, call); err != nil {
			return valType{}, true, err
		}
		return *target.elem, true, nil
	}
	if _, err := g.emitExpr(call.Callee); err != nil {
		return valType{}, true, err
	}
	for i, arg := range completeCallArguments(shape.params, call.Arguments) {
		want := shape.params[i]
		if err := g.noteExpectedLambda(arg, want); err != nil {
			return valType{}, true, err
		}
		got, err := g.emitExpected(arg, want)
		if err != nil {
			return valType{}, true, err
		}
		if err := g.coerce(got, want, arg); err != nil {
			return valType{}, true, err
		}
	}
	if err := g.invokeFunctionValue(target, call); err != nil {
		return valType{}, true, err
	}
	return *target.elem, true, nil
}

func emitFuncIface(typ valType) ([]byte, error) {
	shape := callableABIShape(functionShape(typ))
	pool := newConstPool()
	image := &classImage{
		name:   typ.class,
		super:  "java/lang/Object",
		access: 0x0601,
		methods: []methodInfo{{
			access:   0x0401,
			name:     "call",
			desc:     methodDesc(shape.params, shape.ret),
			abstract: true,
		}},
		pool: pool,
	}
	return image.bytes(), nil
}

func (g *gen) emitLambdaClass(class string, typ valType, jvm, staticDesc string, cells []string, pure bool) ([]byte, error) {
	shape := functionShape(typ)
	pool := newConstPool()
	initAsm := newAssembler(pool)
	initAsm.noteLocal(0, vinfo{kind: vtObject, class: class})
	for i, cell := range cells {
		initAsm.noteLocal(i+1, vinfo{kind: vtObject, class: cell})
	}
	initAsm.aload(0)
	initAsm.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	for i, cell := range cells {
		initAsm.aload(0)
		initAsm.aload(i + 1)
		initAsm.putfield(class, fmt.Sprintf("c%d", i), "L"+cell+";")
	}
	initAsm.retV()
	init, err := initAsm.finish(0x0001, "<init>", cellInitDescFrom(cells))
	if err != nil {
		return nil, err
	}
	callDesc := methodDesc(shape.params, shape.ret)
	callAsm := newAssembler(pool)
	callAsm.noteLocal(0, vinfo{kind: vtObject, class: class})
	for i, cell := range cells {
		callAsm.aload(0)
		callAsm.getfield(class, fmt.Sprintf("c%d", i), "L"+cell+";")
	}
	slot := 1
	for _, param := range shape.params {
		callAsm.noteLocal(slot, param.vinfo())
		switch param.kind {
		case kindFloat, kindDouble:
			callAsm.floatLoad(slot, param.vinfo())
		case kindLong:
			callAsm.lload(slot)
		case kindBool:
			callAsm.iload(slot)
		default:
			callAsm.aload(slot)
		}
		slot += param.slots()
	}
	callAsm.invoke(0xb8, programClass, jvm, staticDesc, false)
	if strings.HasSuffix(staticDesc, ")V") && shape.ret.kind == kindUnit {
		callAsm.getstatic(unitClass, "INSTANCE", "L"+unitClass+";")
	}
	switch shape.ret.kind {
	case kindFloat, kindDouble:
		callAsm.floatReturn(shape.ret.vinfo())
	case kindLong:
		callAsm.lreturn()
	case kindVoid:
		callAsm.retV()
	case kindBool:
		callAsm.ireturn()
	default:
		callAsm.areturn()
	}
	call, err := callAsm.finish(0x0001, "call", callDesc)
	if err != nil {
		return nil, err
	}
	fields := make([]fieldInfo, len(cells))
	for i, cell := range cells {
		fields[i] = fieldInfo{access: 0x0001, name: fmt.Sprintf("c%d", i), desc: "L" + cell + ";"}
	}
	image := &classImage{
		name:       class,
		super:      "java/lang/Object",
		interfaces: []string{typ.class},
		fields:     fields,
		methods:    []methodInfo{init, call},
		pool:       pool,
	}
	if pure {
		image.interfaces = append(image.interfaces, "able/prog/OpenSpawn$PureFunction")
	}
	return g.finishFunctionClass(image, typ)
}
