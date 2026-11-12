package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type genericLambdaFamily struct {
	typ      valType
	members  []*genericLambdaPlan
	uses     []*genericLambdaUse
	byEntry  map[string]*genericLambdaUse
	adapters map[string]string
}

type genericLambdaUse struct {
	sig             *fnSig
	context         *gen
	arguments       []valType
	implementations map[*genericLambdaPlan]*fnSig
	caller          *globalScope
	receiver        valType
}

var genericLambdaFamilies map[string]*genericLambdaFamily
var genericLambdaFamilyOrder []*genericLambdaFamily

func (g *gen) drainGenericLambdaEntries(methods *[]methodInfo) error {
	if len(genericLambdaFamilyOrder) == 0 {
		return nil
	}
	for {
		if err := g.flushGenericLambdaEntries(); err != nil {
			return err
		}
		if len(blanketPending) == 0 {
			return nil
		}
		if err := emitQueuedImpls(g.file, g.a.pool, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs, methods); err != nil {
			return err
		}
	}
}

func (g *gen) registerGenericLambdaFamily(plan *genericLambdaPlan, lambda *ast.LambdaExpression) error {
	key, known := g.genericLambdaScheme(plan, lambda)
	if !known {
		key = "declaration:" + plan.storage
	}
	family := genericLambdaFamilies[key]
	if family == nil {
		digest := sha256.Sum256([]byte(key))
		family = &genericLambdaFamily{typ: valType{kind: kindPolyFunc, class: fmt.Sprintf("able/prog/Poly_%x", digest[:12])}, byEntry: map[string]*genericLambdaUse{}, adapters: map[string]string{}}
		genericLambdaFamilies[key] = family
		genericLambdaFamilyOrder = append(genericLambdaFamilyOrder, family)
		genericLambdaClasses[family.typ.class] = plan
	}
	plan.family, plan.typ = family, family.typ
	plan.typ.polySource = plan
	// Adapter classes belong to the shared ABI, while binder rules stay local.
	plan.adapters = family.adapters
	family.members = append(family.members, plan)
	return nil
}

func genericLambdaEntryName(sig *fnSig) string {
	digest := sha256.Sum256([]byte(sig.jvm))
	return fmt.Sprintf("call_%x", digest[:12])
}

func (g *gen) demandGenericLambdaEntry(plan *genericLambdaPlan, sig *fnSig) error {
	family := plan.family
	entry := genericLambdaEntryName(sig)
	if family.byEntry[entry] != nil {
		return nil
	}
	context := *g
	use := &genericLambdaUse{sig: sig, context: &context, caller: activeGlobals, receiver: sig.subst[methodValueReceiver], implementations: map[*genericLambdaPlan]*fnSig{}}
	for _, name := range plan.template.typeParams {
		use.arguments = append(use.arguments, sig.subst[name])
	}
	family.byEntry[entry] = use
	family.uses = append(family.uses, use)
	return nil
}

// Demands discovered in a new member's body can create more members and uses.
// Close that worklist before freezing the common interface's JVM method set.
func (g *gen) flushGenericLambdaEntries() error {
	for {
		progress := false
		for _, family := range genericLambdaFamilyOrder {
			for _, use := range family.uses {
				for _, plan := range family.members {
					if use.implementations[plan] != nil {
						continue
					}
					bound := copyEnv(plan.ambient)
					for index, name := range plan.template.typeParams {
						bound[name] = use.arguments[index]
					}
					previous := activeGlobals
					if plan.method != nil {
						activeGlobals = use.caller
						bound[methodValueReceiver] = use.receiver
					}
					sig, err := use.context.specializeGenericLambda(plan, bound)
					activeGlobals = previous
					if err != nil {
						return err
					}
					if !sameParameterTypes(sig.params, use.sig.params) || !valueType(sig.ret).same(valueType(use.sig.ret)) || conflictingTypeEvidence(sig.ret, use.sig.ret) {
						return g.fail(plan.template.fn, "generic closure does not preserve its invariant callable scheme")
					}
					use.implementations[plan] = sig
					if plan.method != nil {
						use.implementations[plan] = plan.method.actuals[sig.jvm]
						progress = true
						continue // bindMethodTarget owns the ordinary method emission queue.
					}
					if !plan.emitted[sig.jvm] {
						plan.emitted[sig.jvm] = true
						context := use.context
						method, err := emitFunction(context.file, g.a.pool, sig, context.fns, g.spawns, context.structs, g.arrays, context.ifaces, context.generics, context.specs)
						if err != nil {
							return err
						}
						lambdaInfos = append(lambdaInfos, method)
					}
					progress = true
				}
			}
		}
		if !progress {
			return nil
		}
	}
}
