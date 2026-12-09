package graal

import (
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// designatedValue attaches to value the dictionaries that the designations in
// effect at node make implicit for it. Like a per-call selection, an attached
// named dictionary hides the unnamed implementations of its interface. An
// inner designation hides an outer one for the same interface, and a named
// dictionary the value already carries (a caller's selection) is kept.
func (g *gen) designatedValue(node ast.Node, value valType) valType {
	scope := designationRegionOf[node]
	if scope == nil || value.kind == kindInterface || value.kind == kindVoid || value.kind == kindNever || value.kind == kindDyn {
		return value
	}
	if err := ensureInterfaceImpls(value, g.structs); err != nil {
		return value
	}
	for ; scope != nil; scope = scope.parent {
		for _, name := range scope.names {
			impl := g.designationImplementation(name)
			if impl == nil {
				continue
			}
			evidence := namedPrerequisiteEvidence(impl, value)
			if err := ensureNamedImplementation(impl, evidence, g.structs); err != nil {
				continue
			}
			for _, dictionary := range sortedNamedDictionaries(impl) {
				if !unionTargetContains(implementationTarget(dictionary), evidence) || !implementationEvidenceAllows(evidence, dictionary) {
					continue
				}
				if namedDictionaryProvides(value, dictionary.className) {
					continue
				}
				value = withSelectedCallDictionary(value, dictionary, dictionary.className)
			}
		}
	}
	return value
}

// designatedValueFor is designatedValue limited to the given interface
// classes, as a generic call's bound selects only what the bound requires.
func (g *gen) designatedValueFor(node ast.Node, value valType, classes []string) valType {
	for _, dictionary := range g.designatedValue(node, value).dictionaries {
		if !containsDictionary(value.dictionaries, dictionary) && providesAnyClass(dictionary, classes) {
			value = withSelectedCallDictionary(value, dictionary, dictionary.className)
		}
	}
	return value
}

func providesAnyClass(dictionary *ifaceLayout, classes []string) bool {
	for _, class := range classes {
		if interfaceProvides(dictionary, class) {
			return true
		}
	}
	return false
}

func containsDictionary(dictionaries []*ifaceLayout, wanted *ifaceLayout) bool {
	for _, dictionary := range dictionaries {
		if dictionary == wanted {
			return true
		}
	}
	return false
}

func namedDictionaryProvides(value valType, class string) bool {
	for _, dictionary := range value.dictionaries {
		if namedDictionary(dictionary) && interfaceProvides(dictionary, class) {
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

// designateCallBindings lets the designations in effect at a generic call
// supply its direct bounds. Per-call `using` selections, already bound, win.
func (g *gen) designateCallBindings(tmpl *fnSig, call *ast.FunctionCall, bound map[string]valType) {
	site := callDesignationSite(call)
	if site == nil {
		return
	}
	for _, name := range tmpl.typeParams {
		classes := tmpl.constraints[name]
		if value, ok := bound[name]; ok && len(classes) != 0 {
			bound[name] = g.designatedValueFor(site, value, classes)
		}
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
