package graal

import "fmt"

// Eligibility depends on both captured proofs and the caller's visible impls.
// The scope pointer stays in the compiler cache, never in emitted identities.
func implementationEligibilityKey(value valType) string {
	if region := currentImportRegion(); scopeKey.text == "" || scopeKey.globals != activeGlobals || scopeKey.region != region {
		scopeKey.globals, scopeKey.region = activeGlobals, region
		scopeKey.text = fmt.Sprintf(":scope:%p", activeGlobals)
		if region != nil {
			scopeKey.text += fmt.Sprintf(":block:%p", region)
		}
	}
	return typeKey(value) + dictionarySpecKey(value) + scopeKey.text
}

// scopeKey names the caller's scope, which seldom changes.
var scopeKey struct {
	globals *globalScope
	region  *importRegion
	text    string
}

func implementationContractKey(iface *ifaceLayout) string {
	return ":interface:" + iface.className + dictionarySpecKey(valType{arguments: iface.args})
}

func sameImplementationDeclaration(left, right *ifaceLayout) bool {
	return left != nil && right != nil && left.implementation != nil && right.implementation != nil &&
		left.implementation.declarationID != "" && left.implementation.declarationID == right.implementation.declarationID
}

func implementationReceiverType(layout *structLayout, iface *ifaceLayout) valType {
	carrier := layoutSelfType(layout)
	if target := implementationTarget(iface); target.same(carrier) {
		return target
	}
	return carrier
}

// A shared carrier can host several specializations of one declaration. Only
// the specialization compatible with this value's captured/visible proofs
// participates in lookup. Looking at cached fields must not invent evidence.
func implementationEvidenceAllows(value valType, iface *ifaceLayout, requested ...*ifaceLayout) bool {
	if iface == nil || iface.implementation == nil {
		return true
	}
	// Extra proofs may create another specialization of this declaration. The
	// caller selects its exact materialization, rather than every compatible
	// subset; unrelated constraints must not create overload ambiguity.
	if family := iface.implementation.family; family != nil {
		key := implementationEligibilityKey(value)
		if iface.implementation.contextual {
			// An earlier upcast must not make its inferred contract available
			// to later calls with no expected interface.
			return len(requested) > 0 && family.selections[key+implementationContractKey(requested[0])] == iface
		}
		if selected := family.selections[key]; selected != nil && selected != iface {
			return false
		}
	}
	target := iface.implementation.target
	if target.same(value) {
		return typeEvidenceAvailable(value, target)
	}
	if target.kind == kindUnion {
		for _, variant := range patternAlternatives(target) {
			if variant.same(value) {
				return typeEvidenceAvailable(value, variant)
			}
		}
	}
	return true
}

func typeEvidenceAvailable(value, required valType) bool {
	for _, want := range required.dictionaries {
		// The value may carry several dictionaries that provide want's
		// interface (an Eq also provides PartialEq); one must be want itself.
		found, other := false, false
		for _, captured := range value.dictionaries {
			if interfaceProvides(captured, want.className) {
				if captured == want || want.implementation == nil {
					found = true
				} else {
					other = true
				}
			}
		}
		if !found && other {
			return false
		}
		if !found && (want.isOpaqueProof || !implementationVisible(want)) {
			return false
		}
	}
	if value.elem != nil && required.elem != nil && !typeEvidenceAvailable(*value.elem, *required.elem) {
		return false
	}
	arguments := value.arguments
	if len(arguments) == 0 && value.kind == kindStruct {
		if layout := allStructs[value.class]; layout != nil {
			arguments = nominalArguments(value, layout)
		}
	}
	if len(arguments) == 0 && value.kind == kindUnion {
		if layout := allUnions[value.class]; layout != nil {
			arguments = unionArguments(value, layout)
		}
	}
	if len(arguments) != len(required.arguments) {
		for _, argument := range required.arguments {
			if !typeEvidenceAvailable(valType{}, argument) {
				return false
			}
		}
	}
	if len(arguments) == len(required.arguments) {
		for i, argument := range arguments {
			if !typeEvidenceAvailable(argument, required.arguments[i]) {
				return false
			}
		}
	}
	if len(value.variants) == len(required.variants) {
		for i, variant := range value.variants {
			if !typeEvidenceAvailable(variant, required.variants[i]) {
				return false
			}
		}
	}
	return true
}

// Self bounds use proofs already carried by the actual receiver. Copy only the
// declared obligations: copying its own implementation dictionary into the
// target would create another specialization of that same dictionary.
func implementationSelfEvidence(target, value valType, classes []string) valType {
	if !target.same(value) {
		return target
	}
	target.dictionaries = append([]*ifaceLayout(nil), target.dictionaries...)
	for _, dictionary := range value.dictionaries {
		for _, class := range classes {
			if interfaceProvides(dictionary, class) {
				found := false
				for _, existing := range target.dictionaries {
					found = found || existing == dictionary
				}
				if !found {
					target.dictionaries = append(target.dictionaries, dictionary)
				}
				break
			}
		}
	}
	return target
}
