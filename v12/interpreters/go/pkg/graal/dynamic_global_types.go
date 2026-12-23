package graal

import "fmt"

// Declaration-owned type data crosses compiler processes without retaining a
// compiler pointer or re-evaluating the expression that initialized a global.
type dynamicGlobalType struct {
	Kind       kindTag                `json:"kind"`
	Class      string                 `json:"class,omitempty"`
	Name       string                 `json:"name,omitempty"`
	Origin     string                 `json:"origin,omitempty"`
	Identity   string                 `json:"identity"`
	Bits       int                    `json:"bits,omitempty"`
	Unsigned   bool                   `json:"unsigned,omitempty"`
	Character  bool                   `json:"character,omitempty"`
	Elem       *dynamicGlobalType     `json:"elem,omitempty"`
	Args       []dynamicGlobalType    `json:"args,omitempty"`
	Variants   []dynamicGlobalType    `json:"variants,omitempty"`
	Generator  bool                   `json:"generator,omitempty"`
	OpenValue  bool                   `json:"open_value,omitempty"`
	Definition *dynamicDefinitionType `json:"definition,omitempty"`
}

func describeDynamicGlobalType(value valType) dynamicGlobalType {
	wire := dynamicGlobalType{Kind: value.kind, Class: value.class, Bits: value.integerBits,
		Unsigned: value.unsigned, Character: value.character, Identity: foreignTypeIdentity(value, map[string]bool{})}
	wire.Generator = generatorFamilyFor(value) != nil
	wire.OpenValue = value.openValue
	args := value.arguments
	switch value.kind {
	case kindDefinition:
		wire.Definition = describeDynamicDefinition(value)
	case kindStruct:
		if layout := allStructs[value.class]; layout != nil {
			wire.Name, wire.Origin = layout.name, layout.declaration
			if layout.template != nil {
				wire.Name = layout.template.name
			}
			args = nominalArguments(value, layout)
		}
	case kindInterface:
		if iface := allIfaces[value.class]; iface != nil {
			wire.Name, wire.Origin = iface.name, foreignInterfaceFamily(iface)
			if len(args) == 0 {
				args = iface.args
			}
		}
	case kindUnion:
		if union := allUnions[value.class]; union != nil {
			wire.Name, wire.Origin = union.name, union.source
			if union.declaration != nil {
				wire.Name = union.declaration.name
				if len(args) == 0 {
					for _, name := range union.declaration.params {
						args = append(args, union.subst[name])
					}
				}
			} else if union.source == "" {
				wire.Name = ""
				variants := value.variants
				if len(variants) == 0 {
					variants = union.variants
				}
				for _, variant := range variants {
					wire.Variants = append(wire.Variants, describeDynamicGlobalType(variant))
				}
			}
		}
	}
	for _, argument := range args {
		wire.Args = append(wire.Args, describeDynamicGlobalType(argument))
	}
	if value.elem != nil {
		element := describeDynamicGlobalType(*value.elem)
		wire.Elem = &element
	}
	return wire
}

func (wire dynamicGlobalType) restore(scope *pkgScope) (valType, error) {
	return wire.restoreChildren(scope, func(child dynamicGlobalType, _ string) (valType, error) {
		return child.restore(scope)
	})
}

// Restore semantic children before materializing the enclosing native type.
// Retained polymorphic captures use this to supply their exact argument proofs.
func (wire dynamicGlobalType) restoreChildren(scope *pkgScope, restore func(dynamicGlobalType, string) (valType, error)) (valType, error) {
	value := valType{kind: wire.Kind, class: wire.Class, integerBits: wire.Bits, unsigned: wire.Unsigned, character: wire.Character, openValue: wire.OpenValue}
	for index, argument := range wire.Args {
		arg, err := restore(argument, fmt.Sprint("/argument:", index))
		if err != nil {
			return valType{}, err
		}
		value.arguments = append(value.arguments, arg)
	}
	if wire.Elem != nil {
		element, err := restore(*wire.Elem, "/element")
		if err != nil {
			return valType{}, err
		}
		value.elem = &element
	}
	switch wire.Kind {
	case kindStruct:
		var layout *structLayout
		if known := allStructs[wire.Class]; known != nil && known.declaration == wire.Origin {
			layout = known
		}
		if layout == nil {
			for _, template := range structTemplates {
				if template.name == wire.Name && template.declaration == wire.Origin {
					var err error
					layout, err = instantiateStruct(template, value.arguments, scope.structs, scope.ifaces)
					if err != nil {
						return valType{}, err
					}
					break
				}
			}
		}
		if layout == nil {
			if template := loadedStructTemplate(wire, scope); template != nil {
				structs, ifaces := captureTemplateScope(template)
				var err error
				if layout, err = instantiateStruct(template, value.arguments, structs, ifaces); err != nil {
					return valType{}, err
				}
			}
		}
		if layout == nil {
			var err error
			layout, err = restoreDynamicNominal(wire, value.arguments, scope)
			if err != nil {
				return valType{}, err
			}
		}
		value.class = layout.className
	case kindInterface:
		// Error is a language/runtime capability even without a source interface
		// declaration in this compilation. Other interfaces retain provenance.
		if wire.Class == errorClass && wire.Name == "" && wire.Origin == "" && len(wire.Args) == 0 {
			value = errorType()
			break
		}
		var layout *ifaceLayout
		for _, known := range scope.ifaces {
			if known.template != nil || known.origin != nil {
				continue
			}
			if known.name != wire.Name || foreignInterfaceFamily(known) != wire.Origin {
				continue
			}
			if len(known.typeParams) > 0 && known.template == nil {
				var err error
				layout, err = instantiateInterface(scope.full, known, value.arguments, scope.structs, scope.ifaces)
				if err != nil {
					return valType{}, err
				}
			} else {
				layout = known
			}
			break
		}
		if layout == nil {
			return valType{}, fmt.Errorf("retained global interface declaration %s is unavailable", wire.Name)
		}
		value.class = layout.className
	case kindUnion:
		if wire.Name != "" {
			var found bool
			if known := allUnions[wire.Class]; known != nil && known.source == wire.Origin {
				value = unionValueType(known, value.arguments, known.variants)
				found = true
			}
			for _, template := range unionTemplates {
				if found {
					break
				}
				if template.name == wire.Name && template.source == wire.Origin {
					var err error
					value, err = instantiateUnion(template, value.arguments, scope.structs, scope.ifaces)
					if err != nil {
						return valType{}, err
					}
					found = true
					break
				}
			}
			if !found {
				for _, union := range allUnions {
					if union.name == wire.Name && union.source == wire.Origin {
						value = unionType(union)
						found = true
						break
					}
				}
			}
			if !found {
				var err error
				value, err = restoreDynamicUnion(wire, value.arguments, scope)
				if err != nil {
					return valType{}, err
				}
			}
		} else {
			var variants []valType
			for index, item := range wire.Variants {
				variant, err := restore(item, fmt.Sprint("/variant:", index))
				if err != nil {
					return valType{}, err
				}
				variants = append(variants, variant)
			}
			value = internInlineUnion(variants)
		}
	case kindFunc:
		if value.elem == nil {
			return valType{}, fmt.Errorf("retained callable has no result type")
		}
		value = funcType(value.arguments, *value.elem)
	case kindArray:
		if value.elem != nil {
			value = arrayType(*value.elem)
		}
	case kindIter:
		if wire.Generator && value.elem != nil {
			var err error
			value, err = generatorType(*value.elem, scope.structs, scope.ifaces)
			if err != nil {
				return valType{}, err
			}
		}
	case kindDefinition:
		var err error
		value, err = restoreDynamicDefinition(wire.Definition, scope)
		if err != nil {
			return valType{}, err
		}
	case kindPolyFunc:
		return valType{}, fmt.Errorf("retained global compile-time callable is not supported")
	}
	if foreignTypeIdentity(value, map[string]bool{}) != wire.Identity {
		return valType{}, fmt.Errorf("retained global type identity changed for %s", wire.Name)
	}
	if value.class != wire.Class {
		return valType{}, fmt.Errorf("retained global representation changed for %s", wire.Name)
	}
	return value, nil
}
