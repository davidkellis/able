package typechecker

import (
	"strconv"

	"able/interpreter-go/pkg/ast"
)

// Fields of a pending local as its later uses (spec §5.1.2): after
// `s := Stack { items: [] }`, `s.items.push(3)` says what the array holds, and
// with it the type argument of the struct.

// openPlace is a pending local, or a field of one: `s`, `s.items`, `s.a.xs`.
type openPlace struct {
	pending *pendingLocal
	ident   *ast.Identifier
	current Type // what is known of the place's type
	fields  []openField
}

type openField struct {
	holder StructType // as declared
	known  []Type     // its type arguments so far
	typ    Type       // the field's declared type
}

// openPlaceOf returns the pending place that expr names, or nil.
func (c *Checker) openPlaceOf(env *Environment, expr ast.Expression) *openPlace {
	if len(c.pendingLocals) == 0 {
		return nil
	}
	switch e := expr.(type) {
	case *ast.Identifier:
		if e == nil {
			return nil
		}
		if pending, current := c.pendingLocalRecord(env, e.Name); pending != nil {
			return &openPlace{pending: pending, ident: e, current: current}
		}
	case *ast.MemberAccessExpression:
		if e == nil || e.Safe {
			return nil
		}
		place := c.openPlaceOf(env, e.Object)
		if place == nil {
			return nil
		}
		holder, ok := c.asStructInstance(place.current).(StructInstanceType)
		if !ok {
			return nil
		}
		info, ok := c.lookupStructType(holder.StructName)
		if !ok || len(info.TypeParams) == 0 {
			return nil
		}
		declared := declaredField(info, e.Member)
		if declared == nil {
			return nil
		}
		known := make([]Type, len(info.TypeParams))
		subst := map[string]Type{}
		for i, param := range info.TypeParams {
			known[i] = UnknownType{}
			if i < len(holder.TypeArgs) && holder.TypeArgs[i] != nil && !c.typeUndetermined(holder.TypeArgs[i]) {
				known[i] = holder.TypeArgs[i]
			}
			subst[param.Name] = known[i]
		}
		place.fields = append(place.fields, openField{holder: info, known: known, typ: declared})
		place.current = c.asStructInstance(substituteType(declared, subst))
		return place
	}
	return nil
}

// asStructInstance gives a struct applied to type arguments, as the result of
// a call is written, the form of a value.
func (c *Checker) asStructInstance(typ Type) Type {
	if applied, ok := typ.(AppliedType); ok {
		if nested, ok := applied.Base.(StructType); ok {
			if info, known := c.lookupStructType(nested.StructName); known && len(info.TypeParams) == len(applied.Arguments) {
				return structInstance(info, applied.Arguments)
			}
		}
	}
	return typ
}

func declaredField(info StructType, member ast.Node) Type {
	switch member := member.(type) {
	case *ast.Identifier:
		if typ := info.Fields[member.Name]; typ != nil {
			return typ
		}
		if index, err := strconv.Atoi(member.Name); err == nil && index >= 0 && index < len(info.Positional) {
			return info.Positional[index]
		}
	case *ast.IntegerLiteral:
		if member.Value != nil && member.Value.IsInt64() && member.Value.Sign() >= 0 && member.Value.Int64() < int64(len(info.Positional)) {
			return info.Positional[member.Value.Int64()]
		}
	}
	return nil
}

func structInstance(info StructType, arguments []Type) StructInstanceType {
	filled := instantiateStructFields(info, arguments)
	return StructInstanceType{StructName: info.StructName, Package: info.Package, Fields: filled.Fields, Positional: filled.Positional, TypeArgs: arguments}
}

// narrowPlace gives the place the type narrowed, and the local the one that
// follows. Arguments that narrowed leaves open wait for another use.
func (c *Checker) narrowPlace(place *openPlace, narrowed Type, weak bool) bool {
	if narrowed == nil {
		return false
	}
	for i := len(place.fields) - 1; i >= 0; i-- {
		field := place.fields[i]
		subst := map[string]Type{}
		c.pushConstraintScope(field.holder.TypeParams, nil)
		diags := c.inferTypeArguments(field.typ, narrowed, subst, nil, 0)
		c.popConstraintScope()
		if hasErrors(diags) {
			return false
		}
		arguments := make([]Type, len(field.known))
		for j, param := range field.holder.TypeParams {
			arguments[j] = field.known[j]
			if found := subst[param.Name]; found != nil && !c.typeUndetermined(found) {
				arguments[j] = typeWithoutLiteralMetadata(found)
			}
		}
		narrowed = structInstance(field.holder, arguments)
	}
	return c.narrowLocal(place.pending, place.ident, narrowed, weak)
}

// narrowLocalPartly keeps what one use says of a type of which others are still
// open: the key of a map, or one of two arrays in a struct.
func (c *Checker) narrowLocalPartly(pending *pendingLocal, name string, narrowed Type, weak bool) {
	if pending.literal != nil || pending.weak != nil || c.openLambdaResult(narrowed) || sameBindingType(pending.declared, narrowed) || c.knownParts(narrowed) <= c.knownParts(pending.declared) {
		return
	}
	if pending.env.Assign(name, narrowed) {
		pending.declared = narrowed
		pending.openNumbers = pending.openNumbers || weak
	}
}

// knownParts counts the determined type arguments in typ.
func (c *Checker) knownParts(typ Type) int {
	var arguments []Type
	switch t := typ.(type) {
	case StructInstanceType:
		arguments = t.TypeArgs
	case AppliedType:
		arguments = t.Arguments
	case ArrayType:
		arguments = []Type{t.Element}
	case MapType:
		arguments = []Type{t.Key, t.Value}
	default:
		if typ != nil && !c.typeUndetermined(typ) {
			return 1
		}
		return 0
	}
	count := 0
	for _, argument := range arguments {
		count += c.knownParts(argument)
	}
	return count + 1
}

// narrowUntypedArguments determines the pending places that a call gives to a
// function without parameter types (`fn add(s, x) { s.items.push(x) }`): the
// uses in the body count as if they stood at the call.
func (c *Checker) narrowUntypedArguments(env *Environment, call *ast.FunctionCall, owner *Checker, def *ast.FunctionDefinition, sig FunctionType, enter func(), given []Type, offset int) {
	shift := len(sig.Params) - len(def.Params)
	var places []*openPlace
	open := map[int]Type{}
	for i, typ := range given {
		var arg ast.Expression
		if i >= offset && i-offset < len(call.Arguments) {
			arg = call.Arguments[i-offset]
		} else if member, ok := call.Callee.(*ast.MemberAccessExpression); ok && i < offset {
			arg = member.Object
		}
		var place *openPlace
		if arg != nil && i >= shift && typ != nil && !isUnknownType(typ) && c.typeUndetermined(typ) {
			place = c.openPlaceOf(env, arg)
		}
		places = append(places, place)
		if place != nil {
			open[i-shift] = typ
		}
	}
	if len(open) == 0 || c.untyped.depth >= maxUntypedCallDepth {
		return
	}
	trial := sig
	trial.Params = append([]Type(nil), sig.Params...)
	for i, param := range def.Params {
		if open[i] != nil {
			trial.Params[i+shift] = open[i]
		} else if untypedFunctionParameter(param) && given[i+shift] != nil {
			trial.Params[i+shift] = settleInferredReturn(given[i+shift])
		}
	}
	saved, tentative := c.untyped.trial, c.tentative
	c.untyped.trial, c.tentative = true, true
	c.untyped.depth++
	c.untyped.openParams = open
	_, _, body := c.untypedBodyPass(owner, def, trial, enter, "", "", nil)
	c.untyped.openParams = nil
	c.untyped.depth--
	c.untyped.trial, c.tentative = saved, tentative
	for i, place := range places {
		if place == nil {
			continue
		}
		if found := body.openParamTypes[i-shift]; found.typ != nil && c.knownParts(found.typ) > c.knownParts(given[i]) {
			if c.narrowPlace(place, found.typ, found.weak) {
				given[i] = found.typ
			}
		}
	}
}

// foundParam is what a body said of a parameter that an open value is given to.
type foundParam struct {
	typ  Type
	weak bool
}

// bindOpenParams makes the parameters in open pending locals of the body.
func (c *Checker) bindOpenParams(env *Environment, def *ast.FunctionDefinition, open map[int]Type) {
	for i, typ := range open {
		if name, ok := def.Params[i].Name.(*ast.Identifier); ok {
			c.pendingLocals = append(c.pendingLocals, pendingLocal{name: name.Name, env: env, node: name, declared: typ, deferred: c.deferredDepth, reported: true})
		}
	}
}

// readOpenParams notes what the body said of them.
func (c *Checker) readOpenParams(def *ast.FunctionDefinition, open map[int]Type, mark int) {
	c.openParamTypes = map[int]foundParam{}
	for i := range open {
		for j := mark; j < len(c.pendingLocals); j++ {
			if pending := &c.pendingLocals[j]; pending.node == ast.Node(def.Params[i].Name) {
				c.openParamTypes[i] = foundParam{pending.env.symbols[pending.name], !pending.resolved}
			}
		}
	}
}
