package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

type callUsingSelection struct {
	name  *ast.Identifier
	impl  *namedImplementation
	used  bool
	pairs *callUsingPairs // shared by one call's selections
}

// callUsingPairs records, per subject type, which of Eq and Hash the call's
// obligations need and which a listed implementation supplies.
type callUsingPairs struct {
	order    []string
	subjects map[string]valType
	needed   map[string]uint8
	selected map[string]uint8
}

func (pairs *callUsingPairs) note(subject valType, class string, selected bool) {
	var bit uint8
	switch class {
	case "Eq":
		bit = 1
	case "Hash":
		bit = 2
	default:
		return
	}
	key := typeKey(subject)
	if _, known := pairs.subjects[key]; !known {
		pairs.order = append(pairs.order, key)
		pairs.subjects[key] = subject
	}
	pairs.needed[key] |= bit
	if selected {
		pairs.selected[key] |= bit
	}
}

func (g *gen) isUsingFunction(callee ast.Expression) bool {
	switch target := callee.(type) {
	case *ast.Identifier:
		return len(functionGroup(g.fns[target.Name], g.generics[target.Name])) != 0
	case *ast.MemberAccessExpression:
		if target.Safe {
			return false
		}
		owner, named := target.Object.(*ast.Identifier)
		if !named || g.aliases[owner.Name] == nil {
			return false
		}
		name, named := target.Member.(*ast.Identifier)
		if !named {
			return false
		}
		pkg := g.aliases[owner.Name]
		return len(functionGroup(pkg.fnByName[name.Name], pkg.generics[name.Name])) != 0
	default:
		return false
	}
}

func bindCallDictionaries(tmpl *fnSig, explicit []ast.TypeExpression, argTypes []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType, selections []callUsingSelection, designate func(valType) valType, initial ...map[string]valType) (map[string]valType, error) {
	bound, err := inferCallTypeBindings(tmpl, explicit, argTypes, structs, ifaces, subst, initial...)
	if err != nil {
		return nil, err
	}
	callerGlobals, callerEvidence := activeGlobals, bodyEvidence
	if tmpl.home != nil {
		defer enterFunctionTypes(tmpl)()
		structs, ifaces = tmpl.home.structs, tmpl.home.ifaces
	}
	dependent, err := tmpl.resolveDependentBounds(structs, ifaces, mergeSubst(subst, bound))
	if err != nil {
		return nil, err
	}
	for _, name := range tmpl.typeParams {
		// Bounds are resolved where the template is declared. Implementations
		// are selected at the call site and carried into specialization.
		activeGlobals = callerGlobals
		classes := append(append([]string(nil), tmpl.constraints[name]...), dependent[name]...)
		value := bound[name]
		if designate != nil && len(classes) != 0 {
			value = designate(value)
		}
		got, err := bindCallUsing(value, classes, structs, ifaces, selections)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		bound[name] = got
	}
	if tmpl.home != nil {
		tmpl.home.types.activate()
	}
	constructors := &constructorCall{
		params: tmpl.fn.GenericParams, signature: ast.SignatureTypes(tmpl.fn.Params, tmpl.fn.ReturnType), structs: structs, ifaces: ifaces,
		caller: callerGlobals, site: activeGlobals, evidence: callerEvidence, selections: selections, designateType: designate,
	}
	if err := constructors.scopeConstructors(bound); err != nil {
		return nil, err
	}
	if err := proveAppliedWhere(tmpl.fn.WhereClause, bound, structs, ifaces, callerGlobals, callerEvidence, selections); err != nil {
		return nil, err
	}
	return bound, nil
}

func checkUnusedCallUsing(selections []callUsingSelection) error {
	for _, selection := range selections {
		if !selection.used {
			return fmt.Errorf("%s is not used by this call", selection.impl.label(selection.name.Name))
		}
	}
	if len(selections) == 0 || selections[0].pairs == nil {
		return nil
	}
	pairs := selections[0].pairs
	for _, key := range pairs.order {
		if selected := pairs.selected[key]; pairs.needed[key] == 3 && selected != 0 && selected != 3 {
			return fmt.Errorf("using must select both Eq and Hash for %s", pairs.subjects[key])
		}
	}
	return nil
}

func (g *gen) resolveCallUsing(call *ast.FunctionCall) ([]callUsingSelection, error) {
	var selections []callUsingSelection
	for _, name := range call.Using {
		parts := strings.Split(name.Name, ".")
		var reference ast.Expression = ast.ID(parts[0])
		for _, part := range parts[1:] {
			reference = ast.Member(reference, part)
		}
		ast.SetSpan(reference, name.Span())
		impl, ok, err := g.namedImplementationNamespace(reference)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, g.fail(name, "%s does not name a visible implementation", name.Name)
		}
		selections = append(selections, callUsingSelection{name: name, impl: impl})
	}
	pairs := &callUsingPairs{subjects: map[string]valType{}, needed: map[string]uint8{}, selected: map[string]uint8{}}
	for index := range selections {
		selections[index].pairs = pairs
	}
	return selections, nil
}

func bindCallUsing(value valType, classes []string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, selections []callUsingSelection) (valType, error) {
	if len(selections) == 0 {
		return bindConstraintDictionaries(value, classes, structs, ifaces)
	}
	value, _, err := selectCallUsing(value, classes, structs, ifaces, selections, 0)
	if err != nil {
		return valType{}, err
	}
	return bindConstraintDictionaries(value, classes, structs, ifaces)
}

// selectCallUsing attaches the listed implementations that prove value's
// classes, directly or through the obligations of the implementation that
// proves them. used reports whether any listed implementation applied.
func selectCallUsing(value valType, classes []string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, selections []callUsingSelection, depth int) (valType, bool, error) {
	if err := ensureInterfaceImpls(value, structs); err != nil {
		return valType{}, false, err
	}
	incoming := value
	var used bool
	for _, class := range classes {
		iface := interfaceLayoutForClass(ifaces, class)
		if iface == nil {
			continue
		}
		var chosen *ifaceLayout
		var name string
		for index := range selections {
			selection := &selections[index]
			evidence, err := prerequisitesFrom(selection.impl, namedPrerequisiteEvidence(selection.impl, incoming), selections, depth)
			if err != nil {
				return valType{}, false, err
			}
			if err := ensureNamedImplementation(selection.impl, evidence, structs); err != nil {
				return valType{}, false, err
			}
			for _, dictionary := range selection.impl.dictionaries {
				if !interfaceProvides(dictionary, class) || !unionTargetServes(implementationTarget(dictionary), evidence) ||
					!implementationEvidenceAllows(evidence, dictionary, iface) {
					continue
				}
				if chosen != nil {
					return valType{}, false, fmt.Errorf("%s and %s both match %s for %s", name, selection.name.Name, iface.name, value)
				}
				chosen, name = dictionary, selection.name.Name
				value.arguments, value.elem = evidence.arguments, evidence.elem
				selection.used = true
			}
		}
		if chosen != nil {
			value, used = withSelectedCallDictionary(value, chosen, class), true
		} else if iface.composite {
			// A composite is proved by its constituents (§10.1.5).
			constituents := make([]string, len(iface.bases))
			for index, base := range iface.bases {
				constituents[index] = base.className
			}
			selected, applied, err := selectCallUsing(value, constituents, structs, ifaces, selections, depth)
			if err != nil {
				return valType{}, false, err
			}
			value, used = selected, used || applied
		} else if composed, ok, err := composeCallUsing(value, iface, selections, depth); err != nil {
			return valType{}, false, err
		} else if ok {
			value, used = composed, true
		}
		if pairs := selections[0].pairs; pairs != nil {
			pairs.note(incoming, iface.name, chosen != nil)
		}
	}
	return value, used, nil
}

func withSelectedCallDictionary(value valType, chosen *ifaceLayout, class string) valType {
	dictionaries := []*ifaceLayout{chosen}
	for _, dictionary := range value.dictionaries {
		if dictionary != chosen && !interfaceProvides(dictionary, class) && !interfaceProvides(chosen, dictionary.className) {
			dictionaries = append(dictionaries, dictionary)
		}
	}
	value.dictionaries = dictionaries
	return value
}

func hasSelectedNamedProtocol(value valType, protocol string) bool {
	for _, dictionary := range value.dictionaries {
		if impl := dictionary.implementation; impl != nil && impl.definition != nil && impl.definition.ImplName != nil &&
			interfaceHasProtocol(dictionary, protocol, map[*ifaceLayout]bool{}) {
			return true
		}
	}
	return false
}
