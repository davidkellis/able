package graal

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

type genericLambdaKey struct {
	home    *pkgScope
	lambda  *ast.LambdaExpression
	context string
}

type genericLambdaPlan struct {
	source   ast.Node
	typ      valType
	template *fnSig
	captures []captured
	ambient  map[string]valType
	specs    map[string]*fnSig
	emitted  map[string]bool
	adapters map[string]string
	class    bool
	storage  string
	family   *genericLambdaFamily
	method   *methodValuePlan
}

var genericLambdas map[genericLambdaKey]*genericLambdaPlan
var genericLambdaClasses map[string]*genericLambdaPlan

func genericLambdaPlanForType(typ valType) *genericLambdaPlan {
	if typ.polySource != nil {
		return typ.polySource
	}
	return genericLambdaClasses[typ.class]
}

// The value owns lexical cells. Each use supplies a concrete signature through
// the ordinary generic binder; no erased invoke method runs on the hot path.
func (g *gen) genericLambda(lambda *ast.LambdaExpression) (*genericLambdaPlan, error) {
	named := localFunctionNames[lambda] != ""
	var captures []captured
	for _, name := range lambdaFree(lambda) {
		if named {
			continue
		}
		if bound, ok := g.lookupBinding(name); ok && bound.slot >= 0 {
			captures = append(captures, captured{name: name, typ: bound.typ, undefined: g.undefinedSlots[bound.slot]})
		}
	}
	// Inference probes and emitted closures may have different fnSig pointers.
	// Their lexical declaration and complete semantic environment identify the
	// same template; different outer substitutions/proofs remain distinct.
	home := g.fn.home
	if home == nil && activeGlobals != nil {
		home = activeGlobals.home
	}
	context := genericLambdaContext(g.subst, g.fn.self, captures)
	if named {
		context += localFunctionContext(g.fn)
	}
	key := genericLambdaKey{home, lambda, context}
	if plan := genericLambdas[key]; plan != nil {
		return plan, nil
	}
	name := fmt.Sprintf("poly_lambda_%d", len(genericLambdas))
	def := ast.NewFunctionDefinition(ast.ID(name), lambda.Params, lambdaBlock(lambda), lambda.ReturnType, lambda.GenericParams, lambda.WhereClause, false, false)
	noteLambdaBody(def.Body)
	ast.SetSpan(def, lambda.Span())
	sourceOrigins[def] = sourceFile(lambda, g.file)
	ambient := copyEnv(g.subst)
	for _, parameter := range lambda.GenericParams {
		if parameter != nil && parameter.Name != nil {
			delete(ambient, parameter.Name.Name)
		}
	}
	template, err := genericTemplate(g.file, def, g.structs, g.ifaces, ambient)
	if err != nil {
		return nil, err
	}
	template.jvm, template.home, template.self = name, home, g.fn.self
	template.dynImports = g.capturedDynImports()
	template.lexicalReturns = g.localReturnContext()
	plan := &genericLambdaPlan{source: lambda, typ: valType{kind: kindPolyFunc, class: "able/prog/" + name}, template: template,
		ambient: ambient, specs: map[string]*fnSig{}, emitted: map[string]bool{}, adapters: map[string]string{}}
	plan.captures = captures
	plan.storage = plan.typ.class
	if err := g.registerGenericLambdaFamily(plan, lambda); err != nil {
		return nil, err
	}
	genericLambdas[key] = plan
	return plan, nil
}

func genericLambdaContext(subst map[string]valType, self valType, captures []captured) string {
	names := make([]string, 0, len(subst))
	for name := range subst {
		names = append(names, name)
	}
	sort.Strings(names)
	var key strings.Builder
	add := func(name string, typ valType) {
		fmt.Fprintf(&key, "%q:%q:%q;", name, typeKey(typ), dictionarySpecKey(typ))
	}
	add("Self", self)
	for _, name := range names {
		add(name, subst[name])
	}
	for _, capture := range captures {
		add(capture.name, capture.typ)
		fmt.Fprintf(&key, "%q;", capture.undefined)
	}
	return key.String()
}

func (g *gen) genericLambdaTarget(callee ast.Expression) (*genericLambdaPlan, bool) {
	leave := g.withoutValueContext()
	defer leave()
	if id, ok := callee.(*ast.Identifier); ok {
		bound, exists := g.lookupBinding(id.Name)
		if !exists && activeGlobals != nil {
			if field := activeGlobals.byID[id.Name]; field != nil {
				if err := field.infer(); err == nil {
					bound, exists = field.binding(), true
					g.bindings[id.Name] = bound
				}
			}
		}
		if !exists || g.dynamicCallableType(bound.typ).kind != kindPolyFunc {
			return nil, false
		}
	}
	if member, ok := callee.(*ast.MemberAccessExpression); ok {
		if field, found, err := g.packageGlobal(member); found && err == nil {
			view := g.dynamicCallableType(field.typ)
			return genericLambdaPlanForType(view), view.kind == kindPolyFunc
		}
		// A direct method call does not construct a bound function value. Only
		// actual stored callable fields can contain a generic closure here.
		if receiver, err := g.memberObjectType(member); err == nil {
			if field, found := g.callableValueField(g.dynamicOperandType(receiver), member); found {
				view := g.fieldCallableType(g.dynamicOperandType(receiver), member, field)
				return genericLambdaPlanForType(view), view.kind == kindPolyFunc
			}
		}
		return nil, false
	}
	typ, err := g.inferHandleType(callee)
	typ = g.dynamicCallableType(typ)
	if err != nil || typ.kind != kindPolyFunc {
		return nil, false
	}
	return genericLambdaPlanForType(typ), true
}

func (g *gen) genericLambdaCall(call *ast.FunctionCall) (*genericLambdaPlan, *fnSig, bool, error) {
	plan, found := g.genericLambdaTarget(call.Callee)
	if !found {
		return nil, nil, false, nil
	}
	if plan == nil {
		return nil, nil, true, g.fail(call, "missing generic closure declaration")
	}
	if len(call.TypeArguments) != 0 && len(call.TypeArguments) != len(sourceTypeParameters(plan.template)) {
		return nil, nil, true, g.fail(call, "function expects %d type arguments", len(sourceTypeParameters(plan.template)))
	}
	call = completeFunctionCall(plan.template, call, g.structs, g.ifaces, g.subst)
	types, bound, err := g.specializationArgumentTypes(plan.template, call, plan.ambient)
	if err == nil {
		bound, err = bindCall(plan.template, nil, types, g.structs, g.ifaces, plan.ambient, bound)
	}
	if err != nil {
		return nil, nil, true, g.fail(call, "%v", err)
	}
	if plan.method != nil && len(types) > 0 {
		bound[methodValueReceiver] = types[0]
	}
	sig, err := g.specializeGenericLambda(plan, bound)
	return plan, sig, true, err
}

func (g *gen) specializeGenericLambda(plan *genericLambdaPlan, bound map[string]valType) (*fnSig, error) {
	if plan.method != nil {
		return g.specializeMethodValue(plan, bound)
	}
	key := specJVM(plan.template.jvm, plan.template.typeParams, bound, nil)
	if sig := plan.specs[key]; sig != nil {
		_, err := g.functionReturn(sig)
		return sig, err
	}
	sig, err := buildSpec(plan.template, bound, g.structs, g.ifaces, key)
	if err != nil {
		return nil, err
	}
	sig.self, sig.localName = plan.template.self, fixedLocalName(plan.source)
	sig.captureNames, sig.captureTypes = captureNames(plan.captures), captureTypes(plan.captures)
	sig.undefinedCaptures, sig.dynImports = captureUndefined(plan.captures), plan.template.dynImports
	sig.desc = closureDesc(plan.captures, sig.params, sig.ret)
	plan.specs[key] = sig
	if _, err := g.functionReturn(sig); err != nil {
		delete(plan.specs, key)
		return nil, err
	}
	return sig, nil
}

func (g *gen) emitGenericLambda(lambda *ast.LambdaExpression) (valType, error) {
	plan, err := g.genericLambda(lambda)
	if err != nil {
		return valType{}, err
	}
	plan.class = true // Its final method set is emitted after demand closes.
	g.a.newObject(plan.storage)
	g.a.dup()
	for _, capture := range plan.captures {
		bound, exists := g.lookupBinding(capture.name)
		cell, boxed := g.cellSlot(bound.slot)
		if !exists || !boxed {
			return valType{}, g.fail(lambda, "missing capture cell for %s", capture.name)
		}
		g.a.aload(cell)
	}
	g.a.invoke(0xb7, plan.storage, "<init>", cellInitDesc(plan.captures), true)
	return plan.typ, nil
}

func (g *gen) emitGenericLambdaCall(plan *genericLambdaPlan, sig *fnSig, call *ast.FunctionCall) error {
	if err := g.emitGenericLambdaSpec(plan, sig); err != nil {
		return err
	}
	if g.dynamicCallableNeedsCheck(call.Callee) {
		if err := g.emitDynamicCallStack(call, plan.typ, sig.params, true); err != nil {
			return err
		}
	} else {
		if _, err := g.emitHandle(call.Callee); err != nil {
			return err
		}
		if err := g.emitCallArguments(sig, call); err != nil {
			return err
		}
	}
	g.a.invokeInterface(plan.typ.class, genericLambdaEntryName(sig), methodDesc(sig.params, sig.ret))
	return nil
}

func (g *gen) emitGenericLambdaSpec(plan *genericLambdaPlan, sig *fnSig) error {
	return g.demandGenericLambdaEntry(plan, sig)
}

func (g *gen) loadGenericLambdaCells(plan *genericLambdaPlan) {
	for i, capture := range plan.captures {
		g.a.dup()
		g.a.getfield(plan.storage, fmt.Sprintf("c%d", i), "L"+cellClass(capture.typ)+";")
		g.a.swap()
	}
	g.a.popCat1()
}
