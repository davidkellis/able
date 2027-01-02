package typechecker

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// A function literal without types may be an argument for an untyped parameter:
//
//	fn find(xs, p) { for x in xs { if p(x) { return x } }; nil }
//	find([1, 5], { x => x > 4 })
//
// What the body calls the parameter with types the literal. The body is checked
// with a function of open type first, whose uses are noted in a callbackUse;
// then the literal is checked with the types found, and the body with its type.

// openCallbackKey marks the types of a check that leaves such a function open.
const openCallbackKey = "a function of open type"

type callbackUse struct {
	params   []Type
	conflict bool
}

func openCallback(typ Type) bool {
	fn, ok := typ.(FunctionType)
	return ok && fn.callback != nil
}

func (u *callbackUse) note(types []Type) {
	if len(types) != len(u.params) {
		u.conflict = true
		return
	}
	for i, typ := range types {
		typ = settleInferredReturn(typ)
		switch {
		case typ == nil || containsUnknownType(typ) || typeMentionsUnknown(typ) || typeMentionsParameters(typ, map[string]bool{anyParameter: true}):
		case isUnknownType(u.params[i]):
			u.params[i] = typ
		case !sameType(u.params[i], typ):
			u.conflict = true
		}
	}
}

func (u *callbackUse) settled() bool { return !u.conflict && !unknownAmong(u.params) }

// noteCallbackUses notes a call of an open function, and one that is given to
// a parameter with a type.
func noteCallbackUses(callee FunctionType, params, argTypes []Type) {
	if callee.callback != nil {
		callee.callback.note(argTypes)
	}
	for i, typ := range argTypes {
		fn, ok := typ.(FunctionType)
		if !ok || fn.callback == nil || i >= len(params) {
			continue
		}
		if want, ok := params[i].(FunctionType); ok {
			fn.callback.note(want.Params)
		}
	}
}

// typeCallbacks gives the untyped function literals among call's arguments the
// types that def's body calls them with, and puts their types into given.
func (c *Checker) typeCallbacks(env *Environment, call *ast.FunctionCall, owner *Checker, def *ast.FunctionDefinition, sig FunctionType, enter func(), given []Type, offset int, bound *boundParameters) []Diagnostic {
	open := map[int]*ast.LambdaExpression{}
	shift := len(sig.Params) - len(def.Params)
	for i, param := range def.Params {
		at := i + shift - offset
		if !untypedFunctionParameter(param) || at < 0 || at >= len(call.Arguments) {
			continue
		}
		if lambda, ok := call.Arguments[at].(*ast.LambdaExpression); ok && untypedParameter(lambda, given[i+shift]) != nil {
			open[i+shift] = lambda
		}
	}
	for len(open) != 0 {
		probe := sig
		probe.Params = slices.Clone(sig.Params)
		for i, param := range def.Params {
			at := i + shift
			if !untypedFunctionParameter(param) {
				continue
			}
			typ := settleInferredReturn(given[at])
			if lambda := open[at]; lambda != nil {
				fn := typ.(FunctionType)
				fn.Params = slices.Clone(fn.Params)
				fn.callback = &callbackUse{params: slices.Clone(fn.Params)}
				typ = fn
			} else if !openCallback(typ) && (typ == nil || isUnknownType(typ) || c.mentionsOpenType(typ)) {
				continue
			}
			probe.Params[at] = typ
		}
		c.untypedBodyCheck(owner, call, def, probe, enter, openCallbackKey, bound)
		progress := false
		for at, lambda := range open {
			use := probe.Params[at].(FunctionType).callback
			if !use.settled() {
				continue
			}
			diags, typ := c.checkExpressionWithExpectedType(env, lambda, FunctionType{Params: use.params, Return: UnknownType{}})
			if hasErrors(diags) {
				return diags
			}
			c.noteLambdaParameters(lambda, use.params)
			given[at] = typ
			delete(open, at)
			progress = true
		}
		if !progress {
			return nil
		}
	}
	return nil
}

// UntypedInstance has what the checker found out about the body of a function
// with untyped parameters for one list of their types.
type UntypedInstance struct {
	Name *ast.Identifier
	File string
	// Params has the types of the parameters, UnknownType where it is not known.
	Params   []Type
	Return   Type
	LaterUse InferenceMap
	Literals LiteralTypeMap
}

func (c *Checker) untypedInstance(def *ast.FunctionDefinition, sig FunctionType, result Type) *UntypedInstance {
	facts := &UntypedInstance{Name: def.ID, File: c.nodeOrigins[def], Params: sig.Params[len(sig.Params)-len(def.Params):], Return: result, LaterUse: InferenceMap{}, Literals: LiteralTypeMap{}}
	ast.Walk(def.Body, func(node ast.Node) bool {
		if id, ok := node.(*ast.Identifier); ok && id != nil {
			if typ, ok := c.laterUseTypes[id]; ok {
				facts.LaterUse[id] = typ
			}
			if typ, ok := c.literalTypes[id]; ok {
				facts.Literals[id] = typ
			}
		}
		return true
	})
	return facts
}

// UntypedInstances lists them for the last checked program.
func (pc *ProgramChecker) untypedInstances() []*UntypedInstance {
	var all []*UntypedInstance
	for _, instance := range pc.untyped.instances {
		all = append(all, instance)
	}
	return all
}
