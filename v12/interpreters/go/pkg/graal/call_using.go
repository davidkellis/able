package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

type callUsingSelection struct {
	name *ast.Identifier
	impl *namedImplementation
	used bool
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

func bindCallDictionaries(tmpl *fnSig, explicit []ast.TypeExpression, argTypes []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType, selections []callUsingSelection, initial ...map[string]valType) (map[string]valType, error) {
	bound, err := inferCallTypeBindings(tmpl, explicit, argTypes, structs, ifaces, subst, initial...)
	if err != nil {
		return nil, err
	}
	callerGlobals := activeGlobals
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
		got, err := bindCallUsing(bound[name], classes, structs, ifaces, selections)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		bound[name] = got
	}
	return bound, nil
}

func checkUnusedCallUsing(selections []callUsingSelection) error {
	for _, selection := range selections {
		if !selection.used {
			return fmt.Errorf("%s matches no direct bound of this call", selection.name.Name)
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
	return selections, nil
}

func bindCallUsing(value valType, classes []string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, selections []callUsingSelection) (valType, error) {
	if len(selections) == 0 {
		return bindConstraintDictionaries(value, classes, structs, ifaces)
	}
	if err := ensureInterfaceImpls(value, structs); err != nil {
		return valType{}, err
	}
	incoming := value
	var seenEq, seenHash, choseEq, choseHash bool
	for _, class := range classes {
		iface := interfaceLayoutForClass(ifaces, class)
		if iface == nil {
			continue
		}
		var chosen *ifaceLayout
		var name string
		for index := range selections {
			selection := &selections[index]
			evidence := namedPrerequisiteEvidence(selection.impl, incoming)
			if err := ensureNamedImplementation(selection.impl, evidence, structs); err != nil {
				return valType{}, err
			}
			for _, dictionary := range selection.impl.dictionaries {
				if !interfaceProvides(dictionary, class) || !unionTargetContains(implementationTarget(dictionary), evidence) ||
					!implementationEvidenceAllows(evidence, dictionary, iface) {
					continue
				}
				if chosen != nil {
					return valType{}, fmt.Errorf("%s and %s both match %s for %s", name, selection.name.Name, iface.name, value)
				}
				chosen, name = dictionary, selection.name.Name
				selection.used = true
			}
		}
		if chosen != nil {
			value = withSelectedCallDictionary(value, chosen, class)
		}
		switch iface.name {
		case "Eq":
			seenEq, choseEq = true, choseEq || chosen != nil
		case "Hash":
			seenHash, choseHash = true, choseHash || chosen != nil
		}
	}
	if seenEq && seenHash && choseEq != choseHash {
		return valType{}, fmt.Errorf("using must select both Eq and Hash for %s", value)
	}
	return bindConstraintDictionaries(value, classes, structs, ifaces)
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
