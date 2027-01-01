package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) coerceFunctionCarrier(got, want valType, at ast.Node) error {
	if got.class == want.class {
		return nil
	}
	return g.emitFunctionAdapter(got, want, func(context *gen, params []binding) error {
		from, to := functionShape(got), functionShape(want)
		for i, parameter := range params {
			loadPartialLocal(context.a, parameter.slot, parameter.typ)
			if err := context.coerce(parameter.typ, from.params[i], at); err != nil {
				return err
			}
		}
		if err := context.invokeFunctionValue(got, at); err != nil {
			return err
		}
		return context.coerce(from.ret, to.ret, at)
	})
}

// emitFunctionAdapter wraps the value of type got on the stack in a function of
// type want. call emits its body: the value is on the stack, what the caller
// passes in params.
func (g *gen) emitFunctionAdapter(got, want valType, call func(context *gen, params []binding) error) error {
	class := fmt.Sprintf("able/prog/CallableCarrier_%d", lambdaSerial)
	lambdaSerial++
	body, err := g.functionAdapter(class, got, want, call)
	if err != nil {
		return err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	// Wrap the evaluated function value; never rebuild its closure or cells.
	g.a.newObject(class)
	g.a.dupX1()
	g.a.swap()
	g.a.invoke(0xb7, class, "<init>", methodDesc([]valType{got}, valType{}), true)
	return nil
}

func (g *gen) functionAdapter(class string, got, want valType, emit func(context *gen, params []binding) error) ([]byte, error) {
	pool := newConstPool()
	init := newAssembler(pool)
	init.noteLocal(0, vinfo{kind: vtObject, class: class})
	init.noteLocal(1, got.vinfo())
	init.aload(0)
	init.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	init.aload(0)
	init.aload(1)
	init.putfield(class, "value", got.descriptor())
	init.retV()
	constructor, err := init.finish(0x0001, "<init>", methodDesc([]valType{got}, valType{}))
	if err != nil {
		return nil, err
	}
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.aload(0)
	a.getfield(class, "value", got.descriptor())
	to := functionShape(want)
	params := make([]binding, len(to.params))
	slot := 1
	for i, parameter := range to.params {
		params[i] = binding{typ: parameter, slot: slot}
		a.noteLocal(slot, parameter.vinfo())
		slot += parameter.slots()
	}
	context := *g
	context.a, context.labelN, context.tempBase = a, 0, slot
	context.scratchInt, context.scratchRef, context.scratchObj = slot+tempCount*2, slot+tempCount*2+1, slot+tempCount*2+2
	context.totalSlots = slot + tempCount*2 + 3
	context.nextSlot = context.totalSlots
	context.holdReady, context.euclidReady, context.powReady = false, false, false
	// Outcome conversion can skip a payload branch. Keep its scratch local
	// initialized on every edge before any conversion emits stack-map joins.
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.astore(context.scratchObj, "java/lang/Object")
	if err := emit(&context, params); err != nil {
		return nil, err
	}
	returnPartialValue(a, to.ret)
	call, err := a.finish(0x0001, "call", methodDesc(to.params, to.ret))
	if err != nil {
		return nil, err
	}
	return g.finishFunctionClass(&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool,
		interfaces: []string{want.class}, fields: []fieldInfo{{access: 0x0012, name: "value", desc: got.descriptor()}},
		methods: []methodInfo{constructor, call}}, want)
}

// convertibleFunction reports that a value of the function type got is accepted
// where want is expected, as a lambda that only calls it would be (spec
// 7.2.4): what the caller passes converts to got's parameters, and got's result
// converts as at a `return`. The adapter makes both conversions.
func convertibleFunction(got, want valType, structs map[string]*structLayout) bool {
	from, fromOK := knownFunctionShape(got)
	to, toOK := knownFunctionShape(want)
	if got.kind != kindFunc || want.kind != kindFunc || !fromOK || !toOK || len(from.params) != len(to.params) {
		return false
	}
	for i, passed := range to.params {
		if (from.params[i].kind == kindUnit) != (passed.kind == kindUnit) || !assignableType(passed, from.params[i], structs) {
			return false
		}
	}
	return assignableType(from.ret, to.ret, structs)
}

// erasedFunctionCarrier reports a function value whose shape differs from
// the expected one only where one side holds an open value: a callback
// built at a concrete instantiation passed to an erased polymorphic
// recursion (`fn(xs: Array T)` where the callee's T is open). The carrier
// adapter projects each open argument to the callee's concrete type.
func erasedFunctionCarrier(got, want valType, structs map[string]*structLayout) bool {
	from, fromOK := knownFunctionShape(got)
	to, toOK := knownFunctionShape(want)
	if got.kind != kindFunc || want.kind != kindFunc || !fromOK || !toOK || len(from.params) != len(to.params) {
		return false
	}
	open := false
	fits := func(left, right valType) bool {
		if equivalentCallableMember(left, right, structs) {
			return true
		}
		if left.kind == kindFieldValue || right.kind == kindFieldValue {
			open = true
			return true
		}
		return false
	}
	for i, parameter := range from.params {
		if !fits(parameter, to.params[i]) {
			return false
		}
	}
	return fits(from.ret, to.ret) && open
}

// keepsBindingType reports that an unannotated binding of type have holds a
// value of type typ without changing its own. In static code a function converts
// to the binding's type. In code compiled at run time the binding takes the
// type of what is assigned, so a function of another type is kept as it is.
func (g *gen) keepsBindingType(typ, have valType) bool {
	if dynamicCode && typ.kind == kindFunc && have.kind == kindFunc && !equivalentFunctionCarrier(typ, have, g.structs) {
		return false
	}
	return g.assignable(typ, have)
}
