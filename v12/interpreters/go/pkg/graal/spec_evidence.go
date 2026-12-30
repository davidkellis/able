package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// A specialization key records the evidence (dictionaries) a bound type
// argument carries, at any depth, only where the template can observe it:
// a dictionary for an interface the template requires of that parameter (or
// one providing it), and any dictionary a call site could not find again by
// ordinary lookup (a named or composed impl, an opaque proof, a contextual
// impl, or one not visible where the template is declared). Static typing
// keeps a body from using other evidence, so values that differ only in it
// share one JVM method. Each caller still sees the shared method through its
// own types (sharedSpec).
type specDemand struct {
	classes map[string][]string // interfaces required of each type parameter
	all     map[string]bool     // parameters whose bounds depend on other bindings
	site    *globalScope        // where the template looks implementations up
}

// specDemand of nil keeps every dictionary: return types inferred from the
// body are inferred once per specialization, so those templates do not share.
func (tmpl *fnSig) specDemand() *specDemand {
	if tmpl.inferReturn || tmpl.fn == nil || tmpl.fn.ReturnType == nil {
		return nil
	}
	demand := &specDemand{classes: map[string][]string{}, all: map[string]bool{}, site: activeGlobals}
	for name, required := range tmpl.constraints {
		demand.require(name, required...)
	}
	if tmpl.home != nil {
		demand.site = tmpl.home.types.globals
	}
	for name, bounds := range tmpl.dependentBounds {
		demand.all[name] = len(bounds) != 0
	}
	return demand
}

func (d *specDemand) require(name string, classes ...string) {
	d.classes[name] = append(d.classes[name], classes...)
}

// key is the specialization key part for parameter name bound to value.
func (d *specDemand) key(name string, value valType) string {
	if d == nil || d.all[name] {
		return typeKey(value) + dictionarySpecKey(value)
	}
	previous := activeGlobals
	activeGlobals = d.site
	defer func() { activeGlobals = previous }()
	defer outsideImportRegions()()
	return typeKey(value) + dictionarySpecKey(observedEvidence(value, d.classes[name]))
}

func observedEvidence(value valType, classes []string) valType {
	var kept []*ifaceLayout
	for _, dictionary := range value.dictionaries {
		if !defaultEvidence(dictionary) || demanded(dictionary, classes) {
			kept = append(kept, dictionary)
		}
	}
	value.dictionaries = kept
	value.arguments = observedEvidenceAll(value.arguments, classes)
	value.variants = observedEvidenceAll(value.variants, classes)
	if value.elem != nil {
		elem := observedEvidence(*value.elem, classes)
		value.elem = &elem
	}
	return value
}

func observedEvidenceAll(values []valType, classes []string) []valType {
	if len(values) == 0 {
		return values
	}
	kept := make([]valType, len(values))
	for i, value := range values {
		kept[i] = observedEvidence(value, classes)
	}
	return kept
}

func demanded(dictionary *ifaceLayout, classes []string) bool {
	for _, class := range classes {
		if interfaceProvides(dictionary, class) {
			return true
		}
	}
	return false
}

// defaultEvidence reports whether ordinary lookup at the active site finds
// dictionary again, with no choice made by a caller anywhere inside it.
func defaultEvidence(dictionary *ifaceLayout) bool {
	if dictionary.isOpaqueProof || len(dictionary.proofParts) != 0 {
		return false
	}
	impl := dictionary.implementation
	if impl == nil {
		return true
	}
	if impl.name != "" || impl.contextual || !implementationVisible(dictionary) {
		return false
	}
	return defaultEvidenceOnly(impl.target)
}

func defaultEvidenceOnly(value valType) bool {
	for _, dictionary := range value.dictionaries {
		if !defaultEvidence(dictionary) {
			return false
		}
	}
	for _, argument := range value.arguments {
		if !defaultEvidenceOnly(argument) {
			return false
		}
	}
	for _, variant := range value.variants {
		if !defaultEvidenceOnly(variant) {
			return false
		}
	}
	return value.elem == nil || defaultEvidenceOnly(*value.elem)
}

// specViews maps "view:" and a call's full specialization key to the
// signature it uses: the specialization made for it, or a view of one shared
// under its pruned key.
var specViews = map[string]*fnSig{}

// sharedSpec finds the signature a call with keys (key, full) uses among
// specs. own builds the caller's signature under its own bindings. A view
// keeps the shared method's JVM name and descriptor with the caller's
// parameter and return types; it is never queued for emission. When the
// descriptors differ, the call gets its own specialization. With no signature
// to use, sharedSpec returns the key to build one under; the caller records
// what it builds in views under "view:"+full.
func sharedSpec(specs func(string) *fnSig, views map[string]*fnSig, key, full string, own func(string) (*fnSig, error)) (*fnSig, string, error) {
	if view := views["view:"+full]; view != nil && specs(view.jvm) != nil {
		return view, "", nil
	}
	shared := specs(key)
	if shared == nil {
		return nil, key, nil
	}
	mine, err := own(key)
	if err != nil {
		return nil, "", err
	}
	if mine.desc != shared.desc {
		key = full + "_exact"
		return specs(key), key, nil
	}
	view := *shared
	view.shared = shared
	view.params, view.ret, view.self, view.subst = mine.params, mine.ret, mine.self, mine.subst
	views["view:"+full] = &view
	return &view, "", nil
}

// sharedSpec looks up tmpl's specialization for bound among specs.
func (tmpl *fnSig) sharedSpec(bound map[string]valType, specs func(string) *fnSig, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*fnSig, string, error) {
	full := specJVM(specBase(tmpl), tmpl.typeParams, bound, nil)
	demand := tmpl.specDemand()
	if demand == nil {
		return specs(full), full, nil
	}
	key := specJVM(specBase(tmpl), tmpl.typeParams, bound, demand)
	return sharedSpec(specs, specViews, key, full, func(key string) (*fnSig, error) {
		return buildSpec(tmpl, bound, structs, ifaces, key)
	})
}

func (tmpl *fnSig) noteSpec(bound map[string]valType, spec *fnSig) {
	specViews["view:"+specJVM(specBase(tmpl), tmpl.typeParams, bound, nil)] = spec
}

// specDemand collects what m's specialization can observe: the bounds of its
// methods block, its own bounds and the receiver struct's declared bounds.
func (m *methodTarget) specDemand(receiver valType, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*specDemand, error) {
	if m.fn.ReturnType == nil {
		return nil, nil
	}
	demand := &specDemand{classes: map[string][]string{}, all: map[string]bool{}, site: m.site}
	for _, scope := range []struct {
		parameters []*ast.GenericParameter
		where      []*ast.WhereClauseConstraint
	}{{m.ownerParams, m.where}, {m.fn.GenericParams, m.fn.WhereClause}} {
		classes, err := methodScopeConstraints(scope.parameters, scope.where, bound, structs, ifaces)
		if err != nil {
			return nil, err
		}
		for name, required := range classes {
			demand.require(name, required...)
		}
	}
	demand.requireStructBounds(m.target, m.ownerParams, receiver, bound)
	return demand, nil
}

// requireStructBounds adds the declared bounds of receiver's struct, which a
// body declared for target relies on as implied bounds (and which choose the
// capture route of a value that keeps its choice).
func (d *specDemand) requireStructBounds(target ast.TypeExpression, parameters []*ast.GenericParameter, receiver valType, bound map[string]valType) {
	if receiver.kind != kindStruct {
		return
	}
	layout := layoutByClassName(nil, receiver.class)
	if layout == nil || layout.template == nil || !declaresBounds(layout.template.paramNodes, layout.template.where) {
		return
	}
	bounds := layoutCaptureBounds(layout)
	applied, _ := target.(*ast.GenericTypeExpression)
	if bounds != nil && applied != nil && len(applied.Arguments) == len(layout.template.typeParams) {
		owners := make([]string, len(applied.Arguments))
		for i, argument := range applied.Arguments {
			name, _ := typeNameOf(argument)
			for _, parameter := range parameters {
				if parameter != nil && parameter.Name != nil && parameter.Name.Name == name {
					owners[i] = name
				}
			}
		}
		if !slices.Contains(owners, "") {
			for i, name := range layout.template.typeParams {
				d.require(owners[i], bounds[name]...)
			}
			return
		}
	}
	for name := range bound {
		d.all[name] = true // the struct's bounds do not map onto the declaration's parameters
	}
}

func declaresBounds(parameters []*ast.GenericParameter, where []*ast.WhereClauseConstraint) bool {
	for _, parameter := range parameters {
		if parameter != nil && len(parameter.Constraints) != 0 {
			return true
		}
	}
	return len(where) != 0
}

// implementationSpecKey names the materialization of a generic impl for
// target: its parameters' evidence as the impl's bounds observe it.
func implementationSpecKey(impl *ast.ImplementationDefinition, target valType, bound map[string]valType, constraints map[string][]string, site *globalScope) string {
	demand := &specDemand{classes: map[string][]string{}, all: map[string]bool{}, site: site}
	for name, required := range constraints {
		demand.require(name, required...)
	}
	demand.requireStructBounds(impl.TargetType, impl.GenericParams, target, bound)
	bound = mergeSubst(bound, map[string]valType{"Self": target})
	return specJVM(typeKey(target), append(implParameterNames(impl), "Self"), bound, demand)
}
