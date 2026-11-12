package graal

import "fmt"

// Semantic proofs form a declaration-owned graph. Repeated dependencies share
// nodes; scope-dependent pointer identities never enter the serialized graph.
type polymorphicDictionaryNode struct {
	Class         string            `json:"class"`
	Identity      string            `json:"identity"`
	Family        string            `json:"family"`
	Origin        string            `json:"origin,omitempty"`
	Declaration   string            `json:"declaration,omitempty"`
	Target        string            `json:"target"`
	TargetType    dynamicGlobalType `json:"target_type"`
	InterfaceType dynamicGlobalType `json:"interface_type"`
	Parts         []string          `json:"parts,omitempty"`
}

func recordPolymorphicDictionaries(value valType, path string, record *polymorphicSource) bool {
	// Definition values have a separate target descriptor. Until that boundary
	// records target proofs, refuse it rather than silently erasing evidence.
	if value.kind == kindDefinition && dictionarySpecKey(definitionTypes[value.class]) != "" {
		return false
	}
	arguments, variants := polymorphicTypeChildren(value)
	for index, argument := range arguments {
		if !recordPolymorphicDictionaries(argument, path+fmt.Sprint("/argument:", index), record) {
			return false
		}
	}
	for index, variant := range variants {
		if !recordPolymorphicDictionaries(variant, path+fmt.Sprint("/variant:", index), record) {
			return false
		}
	}
	if value.elem != nil && !recordPolymorphicDictionaries(*value.elem, path+"/element", record) {
		return false
	}
	var ids []string
	for _, dictionary := range value.dictionaries {
		id, ok := recordPolymorphicProof(dictionary, record)
		if !ok {
			return false
		}
		ids = append(ids, id)
	}
	if len(ids) > 0 {
		if record.Dictionaries == nil {
			record.Dictionaries = map[string][]string{}
		}
		record.Dictionaries[path] = ids
	}
	return true
}

func recordPolymorphicProof(dictionary *ifaceLayout, record *polymorphicSource) (string, bool) {
	if dictionary == nil || dictionary.isOpaqueProof || dictionary.implementation == nil {
		return "", false
	}
	impl := dictionary.implementation
	if impl.definition == nil && len(dictionary.proofParts) == 0 {
		return "", false
	}
	if len(dictionary.concreteBaseLayouts) > 0 && len(dictionary.proofParts) == 0 {
		return "", false
	}
	target := implementationTarget(dictionary)
	view := valType{kind: kindInterface, class: dictionary.className, arguments: dictionary.args}
	node := polymorphicDictionaryNode{Class: dictionary.className, Identity: implementationIdentity(dictionary), Family: foreignInterfaceIdentity(dictionary), Target: foreignTypeIdentity(target, map[string]bool{}), TargetType: describeDynamicGlobalType(target), InterfaceType: describeDynamicGlobalType(view)}
	if impl.definition != nil {
		node.Origin = foreignNominalDeclaration(impl.filename, impl.definition)
		node.Declaration = dynamicDeclarationKey(impl.definition)
	}
	id := foreignIdentity([]string{node.Class, node.Identity, node.Family, node.Origin, node.Declaration, node.Target, dictionarySpecKey(view)})
	if _, known := record.Proofs[id]; known {
		return id, true
	}
	if record.Proofs == nil {
		record.Proofs = map[string]polymorphicDictionaryNode{}
	}
	// Reserve before visiting dependency proofs, including cycles. Restoration
	// still requires a concrete implementation; cycles are never their own proof.
	record.Proofs[id] = node
	for _, part := range dictionary.proofParts {
		child, ok := recordPolymorphicProof(part, record)
		if !ok {
			return "", false
		}
		node.Parts = append(node.Parts, child)
	}
	record.Proofs[id] = node
	if !recordPolymorphicDictionaries(target, "proof:"+id+"/target", record) || !recordPolymorphicDictionaries(view, "proof:"+id+"/interface", record) {
		return "", false
	}
	return id, true
}

// Match the same semantic children emitted by describeDynamicGlobalType.
func polymorphicTypeChildren(value valType) (arguments, variants []valType) {
	arguments = value.arguments
	switch value.kind {
	case kindStruct:
		if layout := allStructs[value.class]; layout != nil {
			arguments = nominalArguments(value, layout)
		}
	case kindInterface:
		if iface := allIfaces[value.class]; iface != nil && len(arguments) == 0 {
			arguments = iface.args
		}
	case kindUnion:
		if layout := allUnions[value.class]; layout != nil {
			if layout.declaration != nil {
				arguments = unionArguments(value, layout)
			} else if layout.source == "" {
				variants = value.variants
				if len(variants) == 0 {
					variants = layout.variants
				}
			}
		}
	}
	return arguments, variants
}

func restorePolymorphicType(wire dynamicGlobalType, path string, record *polymorphicSource, scope *pkgScope) (valType, error) {
	value, err := wire.restoreChildren(scope, func(child dynamicGlobalType, component string) (valType, error) {
		return restorePolymorphicType(child, path+component, record, scope)
	})
	if err != nil {
		return valType{}, err
	}
	if value.kind == kindStruct && dictionarySpecKey(valType{arguments: value.arguments}) != "" {
		layout := allStructs[value.class]
		if layout == nil || layout.template == nil || layout.template.home == nil {
			return valType{}, fmt.Errorf("retained nominal argument proofs require the original field declarations")
		}
	}
	ids := record.Dictionaries[path]
	for _, id := range ids {
		selected, err := restorePolymorphicProof(id, record, scope)
		if err != nil {
			return valType{}, err
		}
		if !unionTargetContains(implementationTarget(selected), value) {
			return valType{}, fmt.Errorf("retained implementation proof does not cover its captured value")
		}
		for _, existing := range value.dictionaries {
			if existing.className == selected.className && existing != selected {
				return valType{}, fmt.Errorf("conflicting retained implementation dictionaries")
			}
		}
		value.dictionaries = append(value.dictionaries, selected)
	}
	if len(ids) > 0 {
		if record.restoredDictionaries == nil {
			record.restoredDictionaries = map[string]bool{}
		}
		record.restoredDictionaries[path] = true
	}
	return value, nil
}

func restorePolymorphicProof(id string, record *polymorphicSource, scope *pkgScope) (*ifaceLayout, error) {
	if proof := record.restoredProofs[id]; proof != nil {
		return proof, nil
	}
	node, known := record.Proofs[id]
	if !known {
		return nil, fmt.Errorf("retained implementation proof node is unavailable")
	}
	if record.restoringProofs[id] {
		return nil, fmt.Errorf("retained implementation proof cycle requires an original conformance anchor")
	}
	if record.restoringProofs == nil {
		record.restoringProofs = map[string]bool{}
	}
	record.restoringProofs[id] = true
	defer delete(record.restoringProofs, id)
	target, err := restorePolymorphicType(node.TargetType, "proof:"+id+"/target", record, scope)
	if err != nil {
		return nil, err
	}
	view, err := restorePolymorphicType(node.InterfaceType, "proof:"+id+"/interface", record, scope)
	if err != nil {
		return nil, err
	}
	want, err := interfaceValueLayout(view, scope.structs, scope.ifaces)
	if err != nil {
		return nil, err
	}
	if view.kind != kindInterface || want == nil || want.className != node.Class || foreignInterfaceIdentity(want) != node.Family || foreignTypeIdentity(target, map[string]bool{}) != node.Target {
		return nil, fmt.Errorf("retained implementation proof identity changed")
	}
	var selected *ifaceLayout
	if len(node.Parts) > 0 {
		var choices []*ifaceLayout
		for _, part := range node.Parts {
			choice, err := restorePolymorphicProof(part, record, scope)
			if err != nil {
				return nil, err
			}
			choices = append(choices, choice)
		}
		selected, err = compositeImplementationFromChoices(target, want, choices, scope.structs)
		if err != nil {
			return nil, err
		}
	} else {
		if node.Origin == "" || node.Declaration == "" {
			return nil, fmt.Errorf("retained implementation proof lacks an original declaration")
		}
		if err := ensureInterfaceImpls(target, scope.structs, want); err != nil {
			return nil, err
		}
		matches := map[*ifaceLayout]bool{}
		for _, layout := range implementationLayoutsFor(target, scope.structs) {
			candidates := map[*ifaceLayout]bool{}
			for _, method := range layout.methodImpls {
				candidates[method.iface] = true
			}
			for _, method := range layout.genericImpls {
				candidate := method.via
				if candidate == nil {
					candidate = method.method.owner
				}
				candidates[candidate] = true
			}
			for candidate := range candidates {
				if retainedProofMatches(candidate, node, target, view) {
					matches[candidate] = true
				}
			}
		}
		for candidate := range matches {
			if implementationIdentity(candidate) == node.Identity {
				selected = candidate
				break
			}
		}
		if selected == nil {
			if len(matches) != 1 {
				return nil, fmt.Errorf("retained dictionary %s has %d exact declaration/target matches", node.Class, len(matches))
			}
			for candidate := range matches {
				selected = candidate
			}
		}
	}
	if record.restoredProofs == nil {
		record.restoredProofs = map[string]*ifaceLayout{}
	}
	record.restoredProofs[id] = selected
	return selected, nil
}

func retainedProofMatches(candidate *ifaceLayout, node polymorphicDictionaryNode, target, view valType) bool {
	if candidate == nil || candidate.implementation == nil {
		return false
	}
	impl := candidate.implementation
	if impl.definition == nil || candidate.className != node.Class || foreignInterfaceIdentity(candidate) != node.Family || foreignNominalDeclaration(impl.filename, impl.definition) != node.Origin || dynamicDeclarationKey(impl.definition) != node.Declaration {
		return false
	}
	actual := implementationTarget(candidate)
	return foreignTypeIdentity(actual, map[string]bool{}) == node.Target && dictionarySpecKey(actual) == dictionarySpecKey(target) && dictionarySpecKey(valType{arguments: candidate.args}) == dictionarySpecKey(valType{arguments: view.arguments})
}

func validatePolymorphicDictionaries(record *polymorphicSource) error {
	for path := range record.Dictionaries {
		if !record.restoredDictionaries[path] {
			return fmt.Errorf("retained implementation proof has an unknown type path %s", path)
		}
	}
	for id := range record.Proofs {
		if record.restoredProofs[id] == nil {
			return fmt.Errorf("retained implementation proof has an unused node")
		}
	}
	return nil
}
