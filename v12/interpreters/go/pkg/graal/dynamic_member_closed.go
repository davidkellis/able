package graal

import (
	"errors"
	"sort"

	"able/interpreter-go/pkg/ast"
)

type openMemberVariant struct {
	receiver binding
	fallback ast.Expression
	spawn    *ast.SpawnExpression
	sig      *fnSig
	failure  error
}

// Exact closed receiver alternatives use the ordinary callable pool. This is
// independent of nominal names; generic owner patterns need a reified lookup.
func (g *gen) closedMemberVariants(plan *openMemberCallPlan, name string) []*openMemberVariant {
	types := map[string]valType{}
	add := func(value valType) {
		switch value.kind {
		case kindArray, kindStruct, kindFuture, kindChannel, kindMutex, kindUnion:
			types[typeIdentity(value)] = value
		}
	}
	lexical := lexicalUFCSName([]ast.Node{plan.member})
	if lexical != "" {
		if value, ok := g.lookupBinding(lexical); ok {
			if value.typ.kind == kindFunc {
				if params := functionShape(value.typ).params; len(params) > 0 {
					add(params[0])
				}
			} else if value.typ.kind == kindPolyFunc {
				if receiver, known := g.closedLexicalGenericReceiver(value.typ, plan.call); known {
					add(receiver)
				}
			}
		}
	} else {
		function := freeFunctionName([]ast.Node{plan.member}, name)
		for _, declaration := range functionGroup(g.fns[function], g.generics[function]) {
			if len(declaration.fn.Params) == 0 {
				continue
			}
			context := *g
			context.subst, context.fn = declaration.subst, declaration
			if declaration.home != nil {
				context.structs, context.ifaces = declaration.home.structs, declaration.home.ifaces
			}
			leave := enterFunctionTypes(declaration)
			value, err := context.typeOf(declaration.fn.Params[0].ParamType)
			leave()
			if err == nil {
				add(value)
			}
		}
	}
	for _, method := range methodTargetsNamed(name) {
		if method.static || !g.methodSetVisible(method) || len(method.ownerParams) != 0 {
			continue
		}
		context := *g
		context.structs, context.ifaces, context.subst = method.structs, method.ifaces, nil
		_, _, leave := method.enter()
		value, err := context.typeOf(method.target)
		leave()
		if err == nil {
			add(value)
		}
	}
	// Implementation methods participate in the same ordinary callable pool as
	// inherent methods and UFCS functions. Captured interface members have already
	// won the stored-member probe before these concrete alternatives execute.
	for _, layout := range allImplementationLayouts(g.structs) {
		for _, bound := range layout.methodImpls {
			if bound.method.name == name && !bound.method.static && dictionaryAllows(layoutSelfType(layout), bound.iface) {
				add(layoutSelfType(layout))
			}
		}
	}
	keys := make([]string, 0, len(types))
	for key := range types {
		keys = append(keys, key)
	}
	// A method of one of the union's members is the more specific one.
	members := func(key string) int { return len(patternAlternatives(types[key])) }
	sort.Slice(keys, func(i, j int) bool {
		if a, b := members(keys[i]), members(keys[j]); a != b {
			return a < b
		}
		return keys[i] < keys[j]
	})
	var variants []*openMemberVariant
	for _, key := range keys {
		variant := &openMemberVariant{receiver: binding{typ: types[key]}}
		access := *plan.member
		access.Object = ast.ID(plan.name)
		variant.fallback = &access
		g.memberFallbacks[&access] = true
		if plan.call != nil {
			call := *plan.call
			call.Callee = &access
			variant.fallback = &call
			g.memberFallbacks[&call] = true
		}
		leave := g.closedMemberScope(plan, variant)
		partial, err := g.partialValue(variant.fallback)
		matched := partial != nil
		if err == nil && !matched && plan.call != nil {
			_, matched, err = g.memberCallable(variant.receiver.typ, name, plan.call.Arguments, plan.call.TypeArguments, &access)
		}
		leave()
		var ambiguity *callableAmbiguity
		if errors.As(err, &ambiguity) {
			variant.failure = err
			variants = append(variants, variant)
			continue
		}
		if err == nil && matched {
			variants = append(variants, variant)
		}
	}
	return variants
}

func (g *gen) closedMemberScope(plan *openMemberCallPlan, variant *openMemberVariant) func() {
	saved := g.overlay
	g.overlay = g.withOverlay(plan.name, variant.receiver)
	return func() { g.overlay = saved }
}

func (g *gen) scanClosedMemberVariants(plan *openMemberCallPlan) error {
	for _, variant := range plan.variants {
		variant.receiver = g.allocSlot(variant.receiver.typ)
		leave := g.closedMemberScope(plan, variant)
		var err error
		if variant.failure == nil {
			err = g.scanExpr(variant.fallback)
		} else {
			err = g.scanMemberFailureArguments(plan)
		}
		leave()
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *gen) emitClosedMemberGuard(plan *openMemberCallPlan, variant *openMemberVariant, miss string) error {
	members := patternAlternatives(variant.receiver.typ)
	hit := g.fresh("open_member_closed_hit")
	for i, member := range members {
		g.load(plan.receiver.slot, fieldValueType())
		if member.kind == kindStruct || member.kind == kindInterface {
			g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
			g.a.instanceof(member.class)
		} else {
			g.a.getfield(fieldValueClass, "identity", "Ljava/lang/String;")
			g.a.ldcString(typeIdentity(member))
			g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		}
		if i == len(members)-1 {
			g.a.ifBranch(0x99, miss)
		} else {
			g.a.ifBranch(0x9a, hit)
		}
	}
	if len(members) > 1 {
		g.a.label(hit)
	}
	if variant.failure != nil {
		return nil
	}
	g.load(plan.receiver.slot, fieldValueType())
	if err := g.coerce(fieldValueType(), variant.receiver.typ, plan.member.Object); err != nil {
		return err
	}
	g.store(variant.receiver.slot, variant.receiver.typ)
	return nil
}

func (g *gen) emitClosedMemberVariants(plan *openMemberCallPlan, done string) (bool, error) {
	prefix := append([]vinfo(nil), g.a.stack...)
	locals := append([]vinfo(nil), g.a.locals...)
	produced := false
	for _, variant := range plan.variants {
		next := g.fresh("open_member_closed_next")
		if err := g.emitClosedMemberGuard(plan, variant, next); err != nil {
			return false, err
		}
		leave := g.closedMemberScope(plan, variant)
		var value valType
		var err error
		if variant.failure != nil {
			value, err = g.emitMemberFailure(plan, variant.failure)
		} else {
			value, err = g.emitHandle(variant.fallback)
		}
		leave()
		if err != nil && err != transferredOperand {
			return false, err
		}
		if err == nil {
			if err := g.emitSemanticValue(value); err != nil {
				return false, err
			}
			g.a.gotoLabel(done)
			produced = true
		}
		g.a.locals, g.a.stack = append([]vinfo(nil), locals...), append([]vinfo(nil), prefix...)
		g.a.label(next)
	}
	return produced, nil
}

func (g *gen) scanMemberFailureArguments(plan *openMemberCallPlan) error {
	if plan.call != nil {
		for _, argument := range plan.call.Arguments {
			if err := g.scanExpr(argument); err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *gen) emitMemberFailure(plan *openMemberCallPlan, failure error) (valType, error) {
	if plan.call != nil {
		for _, argument := range plan.call.Arguments {
			leave := g.withoutValueContext()
			value, _, err := g.emitDynamicArgumentShape(argument, fieldValueType())
			leave()
			if err != nil {
				return valType{}, err
			}
			g.discard(value)
		}
	}
	return g.emitKernelOperation(func() (valType, error) {
		g.a.ldcString(failure.Error())
		g.a.invoke(0xb8, "able/prog/NativeMembers", "fail", "(Ljava/lang/String;)"+fieldValueType().descriptor(), false)
		return fieldValueType(), nil
	})
}
