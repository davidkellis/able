package graal

import (
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// designatedValue attaches to value the dictionaries that the designations in
// effect at node make implicit for it. Like a per-call selection, an attached
// named dictionary hides the unnamed implementations of its interface. An
// inner designation hides an outer one for the same interface. A dictionary
// the value already carries (its type parameter's bound) is replaced only by
// a blanket designation, whose own prerequisite that dictionary then proves.
func (g *gen) designatedValue(node ast.Node, value valType) valType {
	scope := designationRegionOf[node]
	if scope == nil {
		return value
	}
	return g.designatedValueIn(scope, value, 0)
}

// inRegion makes the designations and block imports in effect at node current
// until the returned call. Synthesized nodes, which no region lists, stay in
// the current one.
func (g *gen) inRegion(node ast.Node) func() {
	leaveImports := enterImportRegion(node)
	scope := designationRegionOf[node]
	if scope == nil || scope == g.region {
		return leaveImports
	}
	previous := g.region
	g.region = scope
	return func() {
		g.region = previous
		leaveImports()
	}
}

// regionEvidence gives a value converted to a type that holds an interface
// the implementations designated where the conversion is written.
func (g *gen) regionEvidence(got, want valType) valType {
	if g.region == nil || got.kind == kindInterface || got.same(want) || !holdsInterface(want) {
		return got
	}
	return g.designatedMembers(got)
}

func (g *gen) designatedMembers(got valType) valType {
	if (got.kind == kindOption || got.kind == kindResult) && got.elem != nil {
		elem := g.designatedMembers(*got.elem)
		got.elem = &elem
	} else if got.kind == kindUnion {
		if layout := unionValueLayout(got); layout != nil {
			got.variants = make([]valType, len(layout.variants))
			for index, variant := range layout.variants {
				got.variants[index] = g.designatedMembers(variant)
			}
		}
	}
	return g.designatedValueIn(g.region, got, 0)
}

func holdsInterface(want valType) bool {
	if want.kind == kindInterface {
		return true
	}
	if (want.kind == kindOption || want.kind == kindResult) && want.elem != nil {
		return holdsInterface(*want.elem)
	}
	if want.kind == kindUnion {
		for _, member := range patternAlternatives(want) {
			if member.kind != kindUnion && holdsInterface(member) {
				return true
			}
		}
	}
	return false
}

const maxDesignationDepth = 8

func (g *gen) designatedValueIn(scope *designationScope, value valType, depth int) valType {
	if value.kind == kindInterface || value.kind == kindVoid || value.kind == kindNever || value.kind == kindDyn || depth > maxDesignationDepth {
		return value
	}
	if err := ensureInterfaceImpls(value, g.structs); err != nil {
		return value
	}
	original := value
	attached := map[string]bool{} // interfaces an inner designation supplies
	designations := g.effectiveDesignations(scope)
	if scope.call {
		designations = g.effectiveDesignations(&designationScope{names: scope.names})
		if scope.parent != nil {
			value = g.designatedValueIn(scope.parent, value, depth)
		}
	}
	for _, impl := range designations {
		evidence := namedPrerequisiteEvidence(impl, value)
		if composed, err := prerequisitesFrom(impl, evidence, designationSelections(designations), depth); err == nil {
			evidence = composed
		}
		if err := ensureNamedImplementation(impl, evidence, g.structs); err != nil {
			continue
		}
		for _, dictionary := range sortedNamedDictionaries(impl) {
			if !unionTargetContains(implementationTarget(dictionary), evidence) || !implementationEvidenceAllows(evidence, dictionary) {
				continue
			}
			if attached[dictionary.className] || carriesFamily(original, impl) ||
				boundDictionaryProvides(original, dictionary.className) && !blanketImplementation(impl) {
				continue
			}
			for class := range proofClasses([]*ifaceLayout{dictionary}) {
				attached[class] = true
			}
			value.arguments, value.elem = evidence.arguments, evidence.elem
			value = withSelectedCallDictionary(value, dictionary, dictionary.className)
		}
	}
	if len(value.dictionaries) != len(original.dictionaries) || len(original.dictionaries) != 0 {
		return value
	}
	// A composite proof built here (Pair Point: Ord through Pair's derived
	// implementation, or a method set's bound on Wrap Point) proves its
	// obligations on the type arguments in this region too: designate them,
	// so the implementation or method set is specialized for them.
	var arguments []valType
	for index, argument := range original.arguments {
		designated := g.designatedValueIn(scope, argument, depth+1)
		if !sameDictionaries(designated, argument) {
			if arguments == nil {
				arguments = append([]valType(nil), value.arguments...)
			}
			arguments[index] = designated
		}
	}
	if arguments != nil {
		value.arguments = arguments
	}
	if value.kind == kindArray && original.elem != nil {
		if elem := g.designatedValueIn(scope, *original.elem, depth+1); !sameDictionaries(elem, *original.elem) {
			value.elem = &elem
		}
	}
	return value
}

func sameDictionaries(a, b valType) bool {
	if len(a.dictionaries) != len(b.dictionaries) || len(a.arguments) != len(b.arguments) {
		return false
	}
	for index := range a.dictionaries {
		if a.dictionaries[index] != b.dictionaries[index] {
			return false
		}
	}
	for index := range a.arguments {
		if !sameDictionaries(a.arguments[index], b.arguments[index]) {
			return false
		}
	}
	return a.elem == nil || b.elem == nil || a.elem == b.elem || sameDictionaries(*a.elem, *b.elem)
}

// carriesFamily reports a value impl already applies to: a named
// implementation never proves its own prerequisite.
func carriesFamily(value valType, impl *namedImplementation) bool {
	for _, dictionary := range value.dictionaries {
		if impl.template != nil && dictionary.implementation != nil && dictionary.implementation.family == impl.template {
			return true
		}
	}
	return false
}

// boundDictionaryProvides reports a value typed by a type parameter whose
// bound supplies class: specialization carries the bound's dictionaries.
// Parametricity (§10.2.5) lets only a blanket designation, whose target
// unifies with the parameter itself, replace them.
func boundDictionaryProvides(value valType, class string) bool {
	for _, dictionary := range value.dictionaries {
		if interfaceProvides(dictionary, class) {
			return true
		}
	}
	return false
}

// blanketImplementation reports `impl<T> I for T`.
func blanketImplementation(impl *namedImplementation) bool {
	target, ok := impl.definition.TargetType.(*ast.SimpleTypeExpression)
	if !ok || target == nil || target.Name == nil {
		return false
	}
	for _, param := range impl.definition.GenericParams {
		if param != nil && param.Name != nil && param.Name.Name == target.Name.Name {
			return true
		}
	}
	return false
}

func sortedNamedDictionaries(impl *namedImplementation) []*ifaceLayout {
	keys := make([]string, 0, len(impl.dictionaries))
	for key := range impl.dictionaries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	dictionaries := make([]*ifaceLayout, 0, len(keys))
	for _, key := range keys {
		dictionaries = append(dictionaries, impl.dictionaries[key])
	}
	return dictionaries
}

// designationImplementation resolves a designated name where it is written.
// The checker has already rejected names that are not visible named
// implementations.
func (g *gen) designationImplementation(name *ast.Identifier) *namedImplementation {
	parts := strings.Split(name.Name, ".")
	var reference ast.Expression = ast.ID(parts[0])
	for _, part := range parts[1:] {
		reference = ast.Member(reference, part)
	}
	impl, ok, err := g.namedImplementationNamespace(reference)
	if !ok || err != nil {
		return nil
	}
	return impl
}

// callDesignations returns the designations in effect at a generic call, which
// supply the bounds of the type arguments inferred for it, directly or through
// composite proofs. They apply to the inferred type arguments, wherever those
// occur in the parameters (T, Array T, () -> T). A per-call `using` selection,
// bound afterwards, replaces a designated dictionary of the same interface.
func (g *gen) callDesignations(call *ast.FunctionCall) func(valType) valType {
	site := callDesignationSite(call)
	if site == nil {
		return nil
	}
	scope := designationRegionOf[site]
	if scope.call && len(call.Using) != 0 {
		scope = scope.parent // the clause's own selections are bound afterwards
	}
	return func(value valType) valType {
		if scope == nil {
			return value
		}
		return g.designatedValueIn(scope, value, 0)
	}
}

// callDesignationSite finds the region node of a call. Lowering normalizes
// calls into shallow copies, which keep the original callee node.
func callDesignationSite(call *ast.FunctionCall) ast.Node {
	if call == nil {
		return nil
	}
	if designationRegionOf[call] != nil {
		return call
	}
	if call.Callee != nil && designationRegionOf[call.Callee] != nil {
		return call.Callee
	}
	return nil
}

// emitDesignatedLiteralPattern tests a literal pattern with the designated
// equality implementation for the subject's type, when one is in effect.
func (g *gen) emitDesignatedLiteralPattern(pattern *ast.LiteralPattern, subject valType, next string, load func()) (bool, error) {
	if designationRegionOf[pattern] == nil {
		return false, nil
	}
	value := g.designatedValue(pattern, subject)
	partial := hasSelectedNamedProtocol(value, "PartialEq") && !hasSelectedNamedProtocol(value, "Eq")
	if !partial && !hasSelectedNamedProtocol(value, "Eq") {
		return false, nil
	}
	args := []ast.Expression{pattern.Literal}
	protocol := "Eq"
	if partial {
		protocol = "PartialEq"
	}
	candidate, err := g.protocolMethod(value, protocol, "eq", args, pattern)
	if err != nil || candidate == nil {
		return err != nil, err
	}
	load()
	if _, err := g.emitProtocolMethod(candidate, value, pattern); err != nil {
		return true, err
	}
	g.a.ifBranch(0x99, next)
	return true, nil
}

// selectedProtocolAllows keeps a syntax protocol on a selected named
// implementation: an unnamed implementation of another interface that
// merely extends the protocol (Numeric for Add) is hidden by it too.
func selectedProtocolAllows(value valType, protocol string, iface *ifaceLayout) bool {
	for _, dictionary := range value.dictionaries {
		if namedDictionary(dictionary) && interfaceHasProtocol(dictionary, protocol, map[*ifaceLayout]bool{}) {
			return namedDictionary(iface)
		}
	}
	return true
}

func namedDictionary(dictionary *ifaceLayout) bool {
	impl := dictionary.implementation
	return impl != nil && impl.definition != nil && impl.definition.ImplName != nil
}
