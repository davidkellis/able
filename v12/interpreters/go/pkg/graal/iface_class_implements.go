package graal

func implementsErrorType(typ valType, structs map[string]*structLayout) bool {
	evidenceReads++
	if typ.kind == kindInterface && typ.class == errorClass || extendsError(typ) {
		return true
	}
	layout := layoutByClassName(structs, typ.class)
	return typ.kind == kindStruct && layout != nil && layout.implementsError
}

func typeImplementsClass(got valType, class string, structs map[string]*structLayout) bool {
	evidenceReads++
	for _, dictionary := range got.dictionaries {
		if interfaceProvides(dictionary, class) {
			return true
		}
	}
	if got.kind == kindInterface && (got.class == class || ifaceExtends(got.class, class)) {
		return true
	}
	if futureIsAwaitable(got, valType{kind: kindInterface, class: class}) {
		return true
	}
	if class == errorClass && valueError(got, structs) {
		return true
	}
	defer seekImplementation(got, class)()
	// Reject unrelated interfaces before checking package visibility and captured evidence.
	for _, layout := range implementationLayoutsFor(got, structs) {
		if class == errorClass && layout.implementsError {
			return true
		}
		for _, bound := range layout.methodImpls {
			if interfaceProvides(bound.iface, class) && dictionaryAllows(got, bound.iface) {
				return true
			}
		}
		for _, impl := range layout.genericImpls {
			via := impl.via
			if via == nil {
				via = impl.method.owner
			}
			if via != nil && interfaceProvides(via, class) && dictionaryAllows(got, via) {
				return true
			}
		}
	}
	if iface := allIfaces[class]; iface != nil && (iface.composite || iface.template != nil) {
		_, err := selectTypeInterfaceImplementation(got, iface, structs)
		if err == nil {
			return true
		}
		if iface.composite {
			return false
		}
	}
	if outcomeHasStructuralEquality(got, class, structs) {
		return true
	}
	follows, err := followUnionMembers(got, allIfaces[class], structs)
	return follows && err == nil
}

// ambientClasses are the classes of the runtime of which each package has its
// own layout.
var ambientClasses = map[string]bool{}

func (layout *structLayout) makeAmbient() {
	layout.ambient = true
	ambientClasses[layout.className] = true
}

func layoutByClassName(structs map[string]*structLayout, class string) *structLayout {
	layout := allStructs[class]
	if layout != nil && !ambientClasses[class] {
		if own := structs[layout.name]; own != nil && own.className == class {
			return own
		}
		return layout
	}
	for _, own := range structs {
		if own.className == class {
			return own
		}
	}
	return layout
}
