package graal

import "able/interpreter-go/pkg/ast"

type sharedStorageInference struct {
	owner    *gen
	types    map[string]valType
	visiting map[string]bool
	base     *gen // scanned once: a binding may have thousands of writes
}

func (g *gen) inferSharedStorage(name string, initial valType) (valType, error) {
	plan := &sharedStorageInference{owner: g, types: map[string]valType{}, visiting: map[string]bool{}}
	return plan.storage(name, initial)
}

func (p *sharedStorageInference) storage(name string, initial valType) (valType, error) {
	if p.visiting[name] {
		return initial, nil
	}
	p.types[name] = initial
	p.visiting[name] = true
	defer delete(p.visiting, name)
	if typ, ok := p.literalOperandType(name); ok {
		initial = typ
		p.types[name] = typ
	}
	variants := []valType{initial}
	changed, differingNumeric, untyped := false, false, false
	initialLeaves := sharedStorageAlternatives([]valType{initial})
	var initialNumbers []valType
	var numeric *valType
	noteNumeric := func(typ valType) {
		if numeric == nil {
			copy := typ
			numeric = &copy
		} else {
			differingNumeric = differingNumeric || !typ.same(*numeric)
		}
	}
	for _, leaf := range initialLeaves {
		if storageNumeric(leaf) {
			initialNumbers = append(initialNumbers, leaf)
			noteNumeric(leaf)
		}
	}
	// Static code keeps a binding's declared numeric type (spec 5.1.3); only a
	// binding declared from an untyped literal takes a write's width.
	numericRetype := dynamicCode || p.owner.sharedLiteralDeclaration(name)
	if !dynamicCode && numericRetype && storageNumeric(initial) && initial.kind != kindWide {
		if typ, ok := p.pendingLiteralStorage(name, initial); ok {
			p.types[name] = typ
			return typ, nil
		}
		p.types[name] = initial
	}
	for _, write := range p.owner.sharedLocals.writes[name] {
		typ, err := p.writeType(write)
		if err != nil {
			if checked, ok := p.owner.checkedLiteralType(name); dynamicCode && ok && storageNumeric(initial) && storageNumeric(checked) {
				return checked, nil
			}
			return initial, nil // Retain ordinary diagnostics for unresolved contexts.
		}
		if typ.kind == kindVoid || typ.kind == kindNever {
			continue
		}
		variants = append(variants, typ)
		changed = changed || !p.owner.keepsBindingType(typ, initial)
		changed = changed || p.owner.inferredUnitDiscard(typ, initial)
		for _, leaf := range sharedStorageAlternatives([]valType{typ}) {
			if !storageNumeric(leaf) {
				continue
			}
			exact := false
			for _, before := range initialNumbers {
				exact = exact || before.same(leaf)
			}
			changed = changed || numericRetype && len(initialNumbers) != 0 && !exact
			noteNumeric(leaf)
		}
		untyped = untyped || localIntegerLiteralTail(write.assignment.Right)
	}
	// A plain unsuffixed write can adopt the preceding numeric value's width.
	// Keep its existing context until shared numeric literal adoption is planned.
	if !changed || differingNumeric && untyped {
		return initial, nil
	}
	for _, variant := range variants {
		if variant.kind == kindFieldValue {
			p.types[name] = fieldValueType()
			return fieldValueType(), nil
		}
	}
	typ, err := p.owner.unionOf(sharedStorageAlternatives(variants))
	if err == nil {
		p.types[name] = typ
	}
	return typ, err
}

func (p *sharedStorageInference) dependency(name string) (valType, bool, error) {
	if typ, ok := p.types[name]; ok {
		return typ, true, nil
	}
	if annotation := p.owner.sharedLocals.annotations[name]; annotation != nil {
		typ, err := resolveTypeEnv(annotation, p.owner.structs, p.owner.ifaces, p.owner.subst)
		return valueType(typ), true, err
	}
	if bound, ok := p.owner.lookupBinding(name); ok {
		if len(p.owner.sharedLocals.writes[name]) != 0 {
			typ, err := p.storage(name, bound.typ)
			return typ, true, err
		}
		return bound.typ, true, nil
	}
	state := p.owner.sharedLocals
	if param := state.parameters[name]; param != nil {
		_, typ, err := paramType(param, p.owner.structs, p.owner.fn.self, p.owner.ifaces, p.owner.subst)
		return typ, true, err
	}
	decl := state.declarations[name]
	if decl == nil || p.visiting[name] {
		return valType{}, false, nil
	}
	p.visiting[name] = true
	typ, err := p.writeType(sharedStorageWrite{assignment: decl, name: name})
	delete(p.visiting, name)
	if err != nil {
		return valType{}, true, err
	}
	if len(state.writes[name]) != 0 {
		typ, err = p.storage(name, typ)
	}
	if err == nil {
		p.types[name] = typ
	}
	return typ, true, err
}

// Infer in an independent frame. Looking ahead supplies types, never values,
// initialization, real local slots or capture publication in the owner frame.
func (p *sharedStorageInference) expression(expr ast.Expression) (valType, error) {
	probe, err := p.frame(expr)
	if err != nil {
		return valType{}, err
	}
	return probe.inferStoredValue(expr)
}

func (p *sharedStorageInference) frame(expr ast.Expression) (*gen, error) {
	g := p.owner
	if p.base == nil {
		base := g.inferenceContext(g.fn)
		base.localVersions = &localVersionState{}
		base.initScanState(g.fn.fn)
		base.sharedLocals = nil
		for name, imported := range g.dynNames {
			base.dynNames[name] = imported
		}
		base.paramSlots, base.nextSlot = g.paramSlots, g.nextSlot
		base.returnedBindings = g.returnedBindings
		p.base = base
	}
	probe := new(gen)
	*probe = *p.base
	probe.bindings = make(map[string]binding, len(p.base.bindings)+len(g.bindings))
	for name, bound := range p.base.bindings {
		probe.bindings[name] = bound
	}
	for name, bound := range g.bindings {
		probe.bindings[name] = bound
	}
	probe.overlay = map[string]binding{}
	for name, bound := range g.overlay {
		probe.overlay[name] = bound
	}
	for _, name := range lambdaFree(&ast.LambdaExpression{Body: expr}) {
		typ, found, err := p.dependency(name)
		if err != nil {
			return nil, err
		}
		if found {
			probe.overlay[name] = binding{slot: -1, typ: typ}
		}
	}
	return probe, nil
}
