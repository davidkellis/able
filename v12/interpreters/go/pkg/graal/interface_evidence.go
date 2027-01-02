package graal

import "slices"

// Interface class identity and slots depend on physical types. Each use keeps
// its own captured argument proofs, as do nominal fields and union alternatives.
func erasedInterfaceArguments(args []valType) []valType {
	out := make([]valType, len(args))
	for i, arg := range args {
		out[i] = eraseTypeEvidence(arg)
	}
	return out
}

func interfaceArgumentBinding(existing, argument valType) valType {
	if existing.same(argument) && !conflictingTypeEvidence(existing, argument) {
		return mergeTypeEvidence(argument, existing)
	}
	return argument
}

func eraseInterfaceMethodEvidence(method ifaceMethod) ifaceMethod {
	method.params = append([]valType(nil), method.params...)
	for i, param := range method.params {
		method.params[i] = eraseTypeEvidence(param)
	}
	method.ret = eraseTypeEvidence(method.ret)
	method.ifaceSubst = eraseNominalBindings(method.ifaceSubst)
	method.methodSubst = eraseNominalBindings(method.methodSubst)
	return method
}

func eraseInterfaceLayoutEvidence(iface *ifaceLayout) {
	for i, method := range iface.methods {
		iface.methods[i] = eraseInterfaceMethodEvidence(method)
	}
	for i, method := range iface.genericMethods {
		iface.genericMethods[i] = eraseInterfaceMethodEvidence(method)
	}
	for i, base := range iface.bases {
		if base.abi != nil {
			iface.bases[i] = base.abi
		}
	}
}

func interfaceValueLayout(value valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*ifaceLayout, error) {
	iface := interfaceLayoutForClass(ifaces, value.class)
	if iface == nil {
		return nil, nil
	}
	if iface.abi != nil {
		iface = iface.abi
	}
	if len(value.arguments) != 0 {
		key := dictionarySpecKey(valType{arguments: value.arguments})
		if specific := iface.valueSpecs[key]; specific != nil {
			return specific, nil
		}
		return semanticInterfaceLayout(iface, value.arguments, structs, ifaces)
	}
	return iface, nil
}

func semanticInterfaceLayout(abi *ifaceLayout, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*ifaceLayout, error) {
	key := dictionarySpecKey(valType{arguments: args})
	if key == "" {
		return abi, nil
	}
	if specific := abi.valueSpecs[key]; specific != nil {
		return specific, nil
	}
	copy := *abi
	copy.abi = abi
	copy.args = append([]valType(nil), args...)
	copy.methods = nil
	copy.genericMethods = nil
	copy.bases = nil
	copy.selfBases = nil
	copy.methodSpecs = map[string]ifaceMethod{}
	copy.methodErrors = nil
	copy.slotSpecs = nil
	copy.valueSpecs = nil
	if abi.valueSpecs == nil {
		abi.valueSpecs = map[string]*ifaceLayout{}
	}
	abi.valueSpecs[key] = &copy
	bound := map[string]valType{}
	for i, name := range abi.template.typeParams {
		bound[name] = args[i]
	}
	structs, ifaces, leave := enterInterfaceTypes(abi, structs, ifaces)
	defer leave()
	for _, sig := range abi.template.sigs {
		method, err := ifaceMethodFrom("", sig, structs, ifaces, abi, bound)
		if err != nil {
			delete(abi.valueSpecs, key)
			return nil, err
		}
		method.context = &copy
		keepMethod(&copy, method)
	}
	if err := applyInterfaceBases("", &copy, abi.template.baseExprs, bound, structs, ifaces); err != nil {
		delete(abi.valueSpecs, key)
		return nil, err
	}
	return &copy, nil
}

func interfaceMethodContext(method ifaceMethod) *ifaceLayout {
	if method.context != nil {
		return method.context
	}
	return method.owner
}

// Shared slots carry ABI shapes. Lookup uses the metadata cached for this
// receiver's argument context, including a method's own concrete arguments.
func interfaceValueMethod(iface *ifaceLayout, method ifaceMethod) ifaceMethod {
	if method.specialization == "" {
		return method
	}
	for _, template := range iface.genericMethods {
		if template.owner == method.owner && template.sig == method.sig {
			if actual, ok := interfaceMethodContext(template).methodSpecs[method.specialization]; ok {
				return actual.under(method)
			}
		}
	}
	return method
}

func publishInterfaceSpecialization(template, concrete ifaceMethod) {
	context := interfaceMethodContext(template)
	publishSpecialized(context, concrete)
	slot := eraseInterfaceMethodEvidence(concrete)
	seen := map[*ifaceLayout]bool{}
	for _, iface := range allIfaces {
		if iface == nil || seen[iface] {
			continue
		}
		seen[iface] = true
		if inherited, ok := inheritedGeneric(iface, template); ok && iface != context {
			publishSpecialized(iface, slot.under(inherited))
		}
		for _, specific := range iface.valueSpecs {
			if specific == context {
				continue
			}
			for _, method := range specific.genericMethods {
				if method.owner == template.owner && method.sig == template.sig && interfaceMethodContext(method) == context {
					publishSpecialized(specific, concrete.under(method))
					break
				}
			}
		}
	}
}

// withdrawSpecialization undoes publishInterfaceSpecialization.
func withdrawSpecialization(context *ifaceLayout, key string) {
	withdraw := func(iface *ifaceLayout) {
		failed := func(method ifaceMethod) bool { return method.specialization == key }
		if slices.ContainsFunc(iface.methods, failed) {
			iface.methods = slices.DeleteFunc(slices.Clone(iface.methods), failed)
		}
	}
	withdraw(context)
	for _, iface := range allIfaces {
		if iface == nil {
			continue
		}
		withdraw(iface)
		for _, specific := range iface.valueSpecs {
			withdraw(specific)
		}
	}
}

func implementationMethodSignature(method ifaceMethod, signature *fnSig) ifaceMethod {
	offset := 1
	if method.static {
		offset = 0
	}
	method.params = append([]valType(nil), signature.params[offset:]...)
	method.ret = signature.ret
	return method
}

func interfaceArguments(value valType, layout *ifaceLayout) []valType {
	if len(value.arguments) == len(layout.args) {
		return value.arguments
	}
	return layout.args
}
