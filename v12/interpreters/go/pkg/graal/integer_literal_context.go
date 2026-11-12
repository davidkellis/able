package graal

// Retain integer-context priority; a float context resolves an unsuffixed
// integer only when no integer alternative already supplies its type.
func contextualNumericLiteralType(want valType) (valType, bool) {
	if integer, ok := contextualIntegerType(want); ok {
		return integer, true
	}
	if want.floating() {
		return want, true
	}
	if (want.kind == kindOption || want.kind == kindResult) && want.elem != nil {
		return contextualNumericLiteralType(*want.elem)
	}
	if want.kind != kindUnion {
		return valType{}, false
	}
	layout := unionValueLayout(want)
	if layout == nil {
		return valType{}, false
	}
	var floating valType
	for _, variant := range layout.variants {
		if variant.floating() {
			if floating.floating() {
				return valType{}, false
			}
			floating = variant
		} else if variant.integer() || variant.kind == kindOption || variant.kind == kindResult || variant.kind == kindUnion || variant.kind == kindInterface && variant.class != errorClass {
			return valType{}, false
		}
	}
	return floating, floating.floating()
}

// Project only an unambiguous integer context. Open interface alternatives and
// multiple integer alternatives keep ordinary literal defaulting/union rules.
func contextualIntegerType(want valType) (valType, bool) {
	if want.integer() {
		return want, true
	}
	if (want.kind == kindOption || want.kind == kindResult) && want.elem != nil {
		return contextualIntegerType(*want.elem)
	}
	if want.kind != kindUnion {
		return valType{}, false
	}
	layout := unionValueLayout(want)
	if layout == nil {
		return valType{}, false
	}
	var integer valType
	for _, variant := range layout.variants {
		if variant.integer() {
			if integer.integer() {
				return valType{}, false
			}
			integer = variant
		} else if variant.kind == kindOption || variant.kind == kindResult || variant.kind == kindUnion || variant.kind == kindInterface && variant.class != errorClass {
			return valType{}, false
		}
	}
	return integer, integer.integer()
}
