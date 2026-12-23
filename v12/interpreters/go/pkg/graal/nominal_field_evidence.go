package graal

import "able/interpreter-go/pkg/ast"

// The canonical layout determines JVM identity and storage. Captured evidence
// belongs to each use of its type arguments, rather than to that shared layout.
func nominalArguments(value valType, layout *structLayout) []valType {
	if layout == nil || layout.template == nil {
		return nil
	}
	if len(value.arguments) == len(layout.template.typeParams) {
		return append([]valType(nil), value.arguments...)
	}
	args := make([]valType, len(layout.template.typeParams))
	for i, name := range layout.template.typeParams {
		args[i] = layout.subst[name]
	}
	return args
}

func (g *gen) memberValueField(receiver valType, layout *structLayout, member ast.Expression) (structField, error) {
	field, err := g.memberField(layout, member)
	if err != nil || layout.template == nil || len(receiver.arguments) == 0 {
		return field, err
	}
	template := layout.template
	bound := map[string]valType{}
	for i, name := range template.typeParams {
		bound[name] = receiver.arguments[i]
	}
	previous := currentTypes()
	defer previous.activate()
	structs, ifaces := g.structs, g.ifaces
	if template.home != nil {
		template.home.types.activate()
		structs, ifaces = template.home.structs, template.home.ifaces
	}
	for _, declaration := range template.fields {
		if declaration.name != field.name {
			continue
		}
		typ, err := resolveTypeEnv(declaration.typ, structs, ifaces, bound)
		if err != nil {
			return structField{}, err
		}
		typ = valueType(typ)
		if !typ.same(field.typ) && !(sameCallableRepresentation(typ, field.typ) &&
			equivalentCallableMember(eraseTypeEvidence(typ), eraseTypeEvidence(field.typ), structs)) {
			if template.erased {
				// An erased layout stores open values whatever the arguments;
				// reads project them (erasedFieldType).
				return field, nil
			}
			return structField{}, g.fail(member, "field evidence changed its JVM carrier")
		}
		field.typ = typ
		return field, nil
	}
	return field, nil
}

// erasedFieldType is the type a field of an erased layout has for this
// receiver's arguments (`Nested i32`'s value is an i32) when the field
// stores an open value and those arguments are known.
func (g *gen) erasedFieldType(receiver valType, layout *structLayout, field structField) (valType, bool) {
	template := layout.template
	if template == nil || !template.erased || field.typ.kind != kindFieldValue || len(receiver.arguments) != len(template.typeParams) {
		return valType{}, false
	}
	bound := map[string]valType{}
	for i, name := range template.typeParams {
		if mentionsOpenValue(receiver.arguments[i]) {
			return valType{}, false
		}
		bound[name] = receiver.arguments[i]
	}
	previous := currentTypes()
	defer previous.activate()
	structs, ifaces := g.structs, g.ifaces
	if template.home != nil {
		template.home.types.activate()
		structs, ifaces = template.home.structs, template.home.ifaces
	}
	for _, declaration := range template.fields {
		if declaration.name != field.name {
			continue
		}
		typ, err := resolveTypeEnv(declaration.typ, structs, ifaces, bound)
		if err != nil || mentionsOpenValue(typ) {
			return valType{}, false
		}
		return valueType(typ), true
	}
	return valType{}, false
}

func mentionsOpenValue(typ valType) bool {
	if typ.kind == kindFieldValue || typ.kind == kindDyn {
		return true
	}
	if typ.elem != nil && mentionsOpenValue(*typ.elem) {
		return true
	}
	for _, group := range [][]valType{typ.arguments, typ.variants} {
		for _, member := range group {
			if mentionsOpenValue(member) {
				return true
			}
		}
	}
	return false
}

// Layout caches contain storage types, never one instantiation's private proof.
func eraseTypeEvidence(value valType) valType {
	value.dictionaries = nil
	value.constructor = nil
	if value.elem != nil {
		element := eraseTypeEvidence(*value.elem)
		value.elem = &element
	}
	if len(value.arguments) != 0 {
		value.arguments = append([]valType(nil), value.arguments...)
		for i, arg := range value.arguments {
			value.arguments[i] = eraseTypeEvidence(arg)
		}
	}
	value.variants = eraseUnionVariants(value.variants)
	// `T | End` for a named union T: the layout belongs to that T.
	value.groups = eraseUnionVariants(value.groups)
	return value
}

func eraseNominalBindings(bound map[string]valType) map[string]valType {
	out := make(map[string]valType, len(bound))
	for name, value := range bound {
		out[name] = eraseTypeEvidence(value)
	}
	return out
}

func (g *gen) valueStructLayout(receiver valType, layout *structLayout) (*structLayout, error) {
	if layout.template == nil || len(receiver.arguments) == 0 {
		return layout, nil
	}
	copy := *layout
	copy.fields = make([]structField, len(layout.fields))
	for i, field := range layout.fields {
		var member ast.Expression = ast.ID(field.name)
		if layout.positional {
			member = ast.Int(int64(i))
		}
		resolved, err := g.memberValueField(receiver, layout, member)
		if err != nil {
			return nil, err
		}
		copy.fields[i] = resolved
	}
	return &copy, nil
}

// Function interface caches hold ABI shapes. Each function value retains the
// semantic parameter/result evidence used by its own calls and field access.
func knownFunctionShape(value valType) (funcShape, bool) {
	shape, found := funcShapes[value.class]
	if !found {
		return shape, false
	}
	if len(value.arguments) == len(shape.params) {
		shape.params = value.arguments
	}
	if value.elem != nil {
		shape.ret = *value.elem
	}
	shape.params = append([]valType(nil), shape.params...)
	return shape, true
}

func functionShape(value valType) funcShape {
	shape, _ := knownFunctionShape(value)
	return shape
}

func (g *gen) noteStructLiteralType(expr *ast.StructLiteral, typ valType) {
	if g.structLiteralTypes == nil {
		g.structLiteralTypes = map[*ast.StructLiteral]valType{}
	}
	g.structLiteralTypes[expr] = typ
}

func (g *gen) structLiteralType(expr *ast.StructLiteral, layout *structLayout) valType {
	if typ, ok := g.structLiteralTypes[expr]; ok && typ.class == layout.className {
		return typ
	}
	return valType{kind: kindStruct, class: layout.className}
}
