package graal

import (
	"crypto/sha256"
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// A `using` clause or declaration can choose a named implementation for the
// bound of a constructor parameter (§10.3.5). The constructor carries it, and
// each of its applications then has the dictionary of it that an ordinary type
// argument would have.

// constructorCall is what a call says about its constructor parameters.
type constructorCall struct {
	params        []*ast.GenericParameter
	signature     []ast.TypeExpression
	structs       map[string]*structLayout
	ifaces        map[string]*ifaceLayout
	caller, site  *globalScope
	evidence      receivedEvidence
	selections    []callUsingSelection
	designateType func(valType) valType
}

// selectNamed finds the named implementations that the call chooses for the
// constructor's bounds, and keeps of those it came with what the bounds use.
func (call *constructorCall) selectNamed(name string, constructor *selfConstructor, bound map[string]valType) error {
	designate := call.designateType
	if designate == nil {
		designate = constructor.designate
	}
	constructor.designate = nil
	if len(constructor.named) == 0 && len(call.selections) == 0 && designate == nil || len(constructor.bounds) == 0 {
		return nil
	}
	open := call.appliedOpenPlaces(name, constructor.arity, bound)
	value, err := constructor.apply(open, call.structs, call.ifaces)
	if err != nil {
		return err
	}
	previous := activeGlobals
	activeGlobals = call.caller
	defer func() { activeGlobals = previous }()
	if designate != nil {
		value = designate(value)
	}
	classes, err := call.boundClasses(constructor, open)
	if err != nil {
		return err
	}
	if len(call.selections) != 0 {
		// The bases are proved by what proves the bound itself.
		if value, _, err = selectCallUsing(value, classes, call.structs, call.ifaces, call.selections, 0); err != nil {
			return err
		}
	}
	constructor.named = nil
	for _, template := range namedConstructorTemplates(value) {
		if slices.ContainsFunc(value.dictionaries, func(dictionary *ifaceLayout) bool {
			return dictionary.implementation != nil && dictionary.implementation.family == template &&
				slices.ContainsFunc(classes, func(class string) bool { return interfaceProvides(dictionary, class) })
		}) {
			constructor.named = append(constructor.named, template)
		}
	}
	return nil
}

// proveLoadedBounds reports a constructor without an implementation that a
// bound asks for, in code loaded at run time: no checker has seen the call.
func (call *constructorCall) proveLoadedBounds(name string, constructor *selfConstructor, bound map[string]valType) error {
	if call.caller == nil || call.caller.home == nil || !call.caller.home.dynamicSource {
		return nil
	}
	open := call.appliedOpenPlaces(name, constructor.arity, bound)
	value, err := constructor.apply(open, call.structs, call.ifaces)
	if err != nil {
		return err
	}
	classes, err := call.boundClasses(constructor, open)
	if err != nil {
		return err
	}
	previous := activeGlobals
	activeGlobals = call.caller
	defer func() { activeGlobals = previous }()
	for i, class := range classes {
		if !typeImplementsClass(value, class, call.structs) {
			return fmt.Errorf("%s: %s does not implement %s", name, value, constructor.bounds[i].iface.name)
		}
	}
	return nil
}

// boundClasses are the interfaces of the bounds for one application.
func (call *constructorCall) boundClasses(constructor *selfConstructor, open []valType) ([]string, error) {
	var classes []string
	for _, bound := range constructor.bounds {
		iface, err := instantiateInterface("", bound.iface, slices.Concat(bound.args, open), call.structs, call.ifaces)
		if err != nil {
			return nil, err
		}
		classes = append(classes, iface.className)
	}
	return classes, nil
}

// appliedOpenPlaces are the types of an application of the parameter in the
// signature, for which the listed implementations are tried.
func (call *constructorCall) appliedOpenPlaces(name string, places int, bound map[string]valType) []valType {
	var open []valType
	for _, expr := range call.signature {
		ast.EachTypeUse(expr, func(used *ast.SimpleTypeExpression, applied *ast.GenericTypeExpression) {
			if open != nil || applied == nil || used.Name.Name != name || len(applied.Arguments) != places {
				return
			}
			var args []valType
			for _, arg := range applied.Arguments {
				typ, err := resolveTypeEnv(arg, call.structs, call.ifaces, bound)
				if err != nil {
					return
				}
				args = append(args, typ)
			}
			open = args
		})
	}
	for len(open) < places {
		open = append(open, integerType(32, false))
	}
	return open
}

// namedConstructorTemplates are the named implementations for constructors that
// a value's type carries.
func namedConstructorTemplates(value valType) []*interfaceImplTemplate {
	var named []*interfaceImplTemplate
	for _, dictionary := range value.dictionaries {
		if !namedDictionary(dictionary) || dictionary.implementation.family == nil || slices.Contains(named, dictionary.implementation.family) {
			continue
		}
		if _, places := interfaceConstructor(dictionary.implementation.family.iface); places != 0 {
			named = append(named, dictionary.implementation.family)
		}
	}
	return named
}

// withNamed gives an application of the constructor its dictionaries of the
// named implementations.
func (constructor *selfConstructor) withNamed(value valType, structs map[string]*structLayout) (valType, error) {
	for _, template := range constructor.named {
		if err := template.ensureNamed(value, structs); err != nil {
			return value, err
		}
		for _, dictionary := range sortedNamedDictionaries(&namedImplementation{dictionaries: template.materializations}) {
			if implementationTarget(dictionary).same(value) && implementationEvidenceAllows(value, dictionary) {
				value = withSelectedCallDictionary(value, dictionary, dictionary.className)
				break
			}
		}
	}
	return value, nil
}

// namedKey distinguishes the specializations for other implementations.
func (constructor *selfConstructor) namedKey() string {
	if len(constructor.named) == 0 {
		return ""
	}
	digest := sha256.New()
	for _, template := range constructor.named {
		digest.Write([]byte(template.identity()))
	}
	return fmt.Sprintf("_using_%x", digest.Sum(nil)[:8])
}

// holdNamed notes the dictionaries in value that a constructor of this body
// carries: callerEvidence keeps them.
func holdNamed(value valType, subst map[string]valType, held map[*ifaceLayout]bool) {
	var templates []*interfaceImplTemplate
	for _, typ := range subst {
		if typ.kind == kindConstructor {
			templates = append(templates, typ.constructor.named...)
		}
	}
	if len(templates) == 0 {
		return
	}
	found := map[*ifaceLayout]bool{}
	collectChosen(value, found)
	for dictionary := range found {
		if dictionary.implementation != nil && slices.Contains(templates, dictionary.implementation.family) {
			held[dictionary] = true
		}
	}
}
