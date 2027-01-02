package graal

import "fmt"

func buildImplSpec(filename string, impl genericImpl, concrete ifaceMethod, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*fnSig, error) {
	source := impl.via
	if impl.source != nil {
		source = impl.source
	}
	// Generic code uses the implementations chosen at its call (§10.3.5), which
	// neither the interface's nor the implementation's package need import.
	callSite := currentTypes()
	if source != nil && source.implementation != nil && source.implementation.site != nil && source.implementation.site.home != nil {
		previous := currentTypes()
		defer previous.activate()
		home := source.implementation.site.home
		home.types.activate()
		structs, ifaces = home.structs, home.ifaces
	}
	subst := mergeSubst(mergeSubst(impl.layout.subst, impl.method.ifaceSubst), impl.subst)
	for i, name := range impl.method.typeParams {
		parameter := impl.fn.GenericParams[i]
		if parameter == nil || parameter.Name == nil {
			return nil, fmt.Errorf("generic parameter is missing a name")
		}
		subst[parameter.Name.Name] = bound[name]
	}
	concrete.ifaceSubst = impl.method.ifaceSubst
	actual, err := concreteInterfaceMethod(concrete, layoutSelfType(impl.layout), structs, ifaces, subst, callSite)
	if err != nil {
		return nil, err
	}
	definition := *impl.fn
	definition.GenericParams = nil
	definition.InferredGenericParams = nil
	definition.WhereClause = nil
	via := impl.via
	if via == nil {
		via = impl.method.owner
	}
	sig, err := implMethodSig(filename, structs, ifaces, impl.layout, via, &definition, actual.under(impl.method), subst, callSite)
	if err != nil {
		return nil, err
	}
	sig.jvm += "_" + specJVM(impl.method.name, impl.method.typeParams, bound, nil)
	sig.name = sig.jvm
	if sig.home == nil && source != nil && source.implementation != nil && source.implementation.site != nil {
		sig.home = source.implementation.site.home
	}
	sourceOrigins[&definition] = sourceFile(impl.fn, filename)
	return sig, nil
}

// build specializes impl for a method another caller already materialized,
// from that caller's scope.
func (spec specializedMethod) build(filename string, impl genericImpl, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*fnSig, error) {
	previous, evidence := currentTypes(), bodyEvidence
	spec.scope.activate()
	bodyEvidence = spec.evidence
	defer func() {
		previous.activate()
		bodyEvidence = evidence
	}()
	return buildImplSpec(filename, impl, spec.concrete, spec.bound, structs, ifaces)
}

// specializedSlots counts the specializations of all interfaces, so that a
// layout is looked at again only after a new one.
var specializedSlots int

func missingGenericImpls(filename string, specs map[string]*fnSig, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]*fnSig, error) {
	var fresh []*fnSig
	for _, layout := range genericImplLayouts(structs) {
		done := genericImplProgress{specializedSlots, len(layout.genericImpls)}
		if layout.bridged == done && implementationMemo == "" {
			continue
		}
		for index := range layout.genericImpls {
			impl := &layout.genericImpls[index]
			owner := impl.method.owner
			if owner == nil {
				continue
			}
			var constructed []specializedMethod
			if concreteConstructorContext(impl.method) {
				constructed = impl.method.context.specialized
			}
			now, before := genericImplProgress{len(owner.specialized), len(constructed)}, impl.bridged
			if implementationMemo == "off" {
				before = genericImplProgress{}
			} else if now == before && implementationMemo != "verify" {
				continue
			}
			specializations := owner.specialized
			if len(constructed) != 0 {
				specializations = append(append([]specializedMethod(nil), specializations...), constructed...)
			}
			for position, spec := range specializations {
				if spec.tmpl.declaredName() != impl.method.declaredName() || spec.tmpl.owner != impl.method.owner {
					continue
				}
				bridged := position < before.owner
				if position >= now.owner {
					bridged = position-now.owner < before.extra
				}
				if bridged && implementationMemo != "verify" {
					continue
				}
				sig, err := spec.build(filename, *impl, structs, ifaces)
				if unmetSelfBound(err) {
					layout.noteUnmetMethod(impl.method.name, err)
					continue
				}
				if err != nil {
					return nil, err
				}
				if forwarderReady(layout, sig.jvm) {
					continue
				}
				if bridged {
					panic(fmt.Sprintf("ablegraal: bridged generic implementation %s needs a new forwarder %s", impl.method.name, sig.jvm))
				}
				if specs[sig.jvm] == nil {
					specs[sig.jvm] = sig
					fresh = append(fresh, sig)
				}
				via := impl.via
				if via == nil {
					via = owner
				}
				stored := spec.concrete
				if stored.staticOnly {
					stored, err = concreteInterfaceMethod(stored, layoutSelfType(layout), structs, ifaces, mergeSubst(impl.method.ifaceSubst, spec.bound), spec.scope)
					if err != nil {
						return nil, err
					}
				}
				stored = implementationMethodSignature(stored, sig).under(impl.method)
				layout.methodImpls = append(layout.methodImpls, boundMethod{iface: via, method: stored, jvm: sig.jvm, sig: sig})
			}
			layout.genericImpls[index].bridged = now
		}
		layout.bridged = done
	}
	return fresh, nil
}

func forwarderReady(layout *structLayout, jvm string) bool {
	for _, bound := range layout.methodImpls {
		if bound.jvm == jvm {
			return true
		}
	}
	return false
}
