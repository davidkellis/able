package graal

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

var compositeDictionaries map[string]*ifaceLayout
var compositeResolving map[string]bool

// An interface with only base obligations is an intersection. Each constituent
// keeps its selected dictionary; no unrelated implementation supplies a slot.
func compositeImplementation(value valType, want *ifaceLayout, structs map[string]*structLayout) (*ifaceLayout, error) {
	builtOnError := ifaceExtends(want.className, errorClass)
	if !want.composite || len(want.bases)+len(want.selfBases) == 0 && !builtOnError || value.kind == kindInterface ||
		builtOnError && !implementsErrorType(value, structs) {
		return nil, fmt.Errorf("missing implementation of %s", want.name)
	}
	proof := typeKey(value) + ":" + want.className
	if compositeResolving[proof] {
		return nil, fmt.Errorf("unanchored composite implementation of %s", want.name)
	}
	compositeResolving[proof] = true
	defer delete(compositeResolving, proof)
	_, bases, err := joinedInterfaces(value, want, structs)
	if err != nil {
		return nil, err
	}
	var choices []*ifaceLayout
	for _, base := range bases {
		choice, err := selectTypeInterfaceImplementation(value, base, structs)
		if err != nil {
			return nil, err
		}
		choices = append(choices, choice)
	}
	return compositeImplementationFromChoices(value, want, choices, structs)
}

// joinedInterfaces returns the composite for one type and the interfaces it
// joins. A constituent that names the self type (`interface Field for T =
// Add T T + Mul T T`) is a different interface for each type.
func joinedInterfaces(value valType, want *ifaceLayout, structs map[string]*structLayout) (*ifaceLayout, []*ifaceLayout, error) {
	if len(want.selfBases) == 0 {
		return want, want.bases, nil
	}
	composite, err := concreteInterfaceBases(want, value, structs, allIfaces, map[string]bool{})
	if err != nil {
		return nil, nil, err
	}
	structs, ifaces, leave := enterInterfaceTypes(want, structs, allIfaces)
	defer leave()
	bases := append([]*ifaceLayout(nil), want.bases...)
	for _, expr := range want.selfBases {
		base, err := interfaceByType(expr, structs, ifaces, interfaceSelfBindings(want, value, nil))
		if err != nil {
			return nil, nil, err
		}
		bases = append(bases, base)
	}
	return composite, bases, nil
}

// A retained composite reuses these exact parts without consulting consumer
// visibility or selecting a newly visible implementation.
func compositeImplementationFromChoices(value valType, want *ifaceLayout, choices []*ifaceLayout, structs map[string]*structLayout) (*ifaceLayout, error) {
	if !want.composite {
		return nil, fmt.Errorf("invalid retained composite proof for %s", want.name)
	}
	composite, bases, err := joinedInterfaces(value, want, structs)
	if err != nil {
		return nil, err
	}
	if len(choices) != len(bases) || len(choices) == 0 && !ifaceExtends(want.className, errorClass) {
		return nil, fmt.Errorf("invalid retained composite proof for %s", want.name)
	}
	proof := typeKey(value) + ":" + want.className
	var owners []*structLayout
	var identities []string
	for index, choice := range choices {
		if choice == nil || !interfaceProvides(choice, bases[index].className) || !implementationTarget(choice).same(value) {
			return nil, fmt.Errorf("composite %s requires a common implementation carrier", want.name)
		}
		owner := implementationOwnerLayout(value, choice, structs)
		if owner == nil {
			return nil, fmt.Errorf("composite %s has no constituent carrier", want.name)
		}
		owners = append(owners, owner)
		identities = append(identities, choice.className+":"+implementationIdentity(choice))
	}
	digest := sha256.Sum256([]byte(proof + "\n" + strings.Join(identities, "\n")))
	key := fmt.Sprintf("composite_%x", digest[:16])
	if cached := compositeDictionaries[key]; cached != nil {
		return cached, nil
	}
	layout := implementationLayout(value, structs)
	if layout == nil {
		return nil, fmt.Errorf("composite %s has no value carrier", want.name)
	}
	copyIface := *composite
	copyIface.origin = want
	copyIface.proofParts = append([]*ifaceLayout(nil), choices...)
	copyIface.implementation = &interfaceImplementation{id: key, name: "$composite", site: activeGlobals, target: value}
	var methods []boundMethod
	for _, method := range composite.methods {
		if method.specialization != "" {
			continue // Generic slots are materialized through their selected template.
		}
		var selected *boundMethod
		for i, choice := range choices {
			for _, bound := range owners[i].methodImpls {
				if bound.iface != choice || bound.method.name != method.name || bound.method.specialization != "" {
					continue
				}
				if selected != nil && selected.jvm != bound.jvm {
					return nil, fmt.Errorf("ambiguous composite method %s", method.name)
				}
				copyBound := bound
				selected = &copyBound
			}
		}
		if selected == nil {
			return nil, fmt.Errorf("missing composite method %s", method.name)
		}
		selected.iface = &copyIface
		methods = append(methods, *selected)
	}
	var generics []genericImpl
	for _, method := range composite.genericMethods {
		var selected *genericImpl
		for i, choice := range choices {
			for _, impl := range owners[i].genericImpls {
				if impl.via != choice || impl.method.name != method.name {
					continue
				}
				if selected != nil && (selected.fn != impl.fn || selected.via != impl.via) {
					return nil, fmt.Errorf("ambiguous composite method %s", method.name)
				}
				copyImpl := impl
				selected = &copyImpl
			}
		}
		if selected == nil {
			return nil, fmt.Errorf("missing generic composite method %s", method.name)
		}
		if selected.source == nil {
			selected.source = selected.via
		}
		selected.via = &copyIface
		generics = append(generics, *selected)
	}
	layout.methodImpls = append(layout.methodImpls, methods...)
	layout.genericImpls = append(layout.genericImpls, generics...)
	compositeDictionaries[key] = &copyIface
	return &copyIface, nil
}
