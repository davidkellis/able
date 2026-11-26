package graal

import (
	"errors"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type inheritedMethods struct {
	methods  map[string]boundMethod
	generics map[string]genericImpl
}

// Resolve inherited slots before publishing any part of the child dictionary.
// Reuse the selected parent function and its lexical home; recompiling its body
// with the child's dictionary could change private/default dispatch.
func inheritedImplementationMethods(value valType, child *ifaceLayout, definitions map[string]*ast.FunctionDefinition, structs map[string]*structLayout) (inheritedMethods, error) {
	result := inheritedMethods{methods: map[string]boundMethod{}, generics: map[string]genericImpl{}}
	selected := map[string]*ifaceLayout{}
	choose := func(method ifaceMethod) (*ifaceLayout, error) {
		owner := method.owner
		if owner == nil || owner.className == child.className {
			return nil, nil
		}
		if dictionary, found := selected[owner.className]; found {
			return dictionary, nil
		}
		var requested []*ifaceLayout
		if method.sig != nil && method.sig.DefaultImpl != nil || method.static {
			// A supplied required slot anchors this child. Looking up an optional
			// parent override must not demand another incomplete derived impl.
			// A parent's static (`zero`) has no receiver to find it through
			// later, so its impl is lowered now even when written after this one.
			requested = append(requested, owner)
		}
		if err := ensureInterfaceImpls(value, structs, requested...); err != nil {
			return nil, err
		}
		layouts := implementationLayoutsWithCarrier(value, implementationCarrierLayout(value, structs))
		// No implementation is different from ambiguous existing evidence. The
		// child can supply an inherited default without an independent parent.
		found := false
		for _, layout := range layouts {
			for _, bound := range layout.methodImpls {
				found = found || dictionaryAllows(value, bound.iface, owner) && interfaceProvides(bound.iface, owner.className)
			}
			for _, generic := range layout.genericImpls {
				found = found || generic.via != nil && dictionaryAllows(value, generic.via, owner) && interfaceProvides(generic.via, owner.className)
			}
		}
		if !found {
			if baseImplementationUnpublished(value, owner) {
				return nil, errImplementationDeferred
			}
			return nil, nil
		}
		dictionary, err := selectInterfaceImplementation(layouts, owner, value)
		if err != nil {
			return nil, err
		}
		if !implementationTarget(dictionary).same(value) {
			return nil, fmt.Errorf("inherited %s requires a common implementation carrier", owner.name)
		}
		selected[owner.className] = dictionary
		return dictionary, nil
	}
	for _, method := range child.methods {
		if definitions[method.name] != nil || method.specialization != "" {
			continue
		}
		dictionary, err := choose(method)
		if err != nil {
			return result, err
		}
		if dictionary == nil {
			continue
		}
		layout := implementationCarrierLayout(value, structs)
		for _, bound := range layout.methodImpls {
			if bound.iface == dictionary && bound.method.name == method.name && bound.method.specialization == "" {
				bound.iface, bound.method = child, method
				result.methods[method.name] = bound
				break
			}
		}
	}
	for _, method := range child.genericMethods {
		if definitions[method.name] != nil {
			continue
		}
		dictionary, err := choose(method)
		if err != nil {
			return result, err
		}
		if dictionary == nil {
			continue
		}
		layout := implementationCarrierLayout(value, structs)
		for _, generic := range layout.genericImpls {
			if generic.via == dictionary && generic.method.name == method.name {
				if generic.source == nil {
					generic.source = dictionary
				}
				generic.via = child
				result.generics[method.name] = generic
				break
			}
		}
	}
	return result, nil
}

// errImplementationDeferred: a derived impl needs a base method whose impl
// for the same target is still being collected (`impl Numeric for M` asks
// for M's other impls, reaching `impl Number for M` before Numeric's
// dictionary exists). The template is retried once the base is published.
var errImplementationDeferred = errors.New("base implementation is not published yet")

func baseImplementationUnpublished(value valType, owner *ifaceLayout) bool {
	key := "target:" + typeKey(value) + dictionarySpecKey(value)
	for _, template := range interfaceImplTemplates {
		if !template.resolving[key] && (owner == nil || !template.resolving[key+implementationContractKey(owner)]) {
			continue
		}
		// An alias impl (`impl Numeric for M`, Numeric = CoreNumeric) resolves
		// its interface late; treat it as a candidate.
		if template.iface == nil || owner != nil && (template.iface.className == owner.className || template.iface == owner.template) {
			return true
		}
	}
	return false
}
