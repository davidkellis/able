package graal

import (
	"fmt"
	"strings"
)

// fixedClasses are the generated classes that every program can use.
func fixedClasses(main *fnSig) map[string]func() ([]byte, error) {
	classes := map[string]func() ([]byte, error){
		entryTaskClass: func() ([]byte, error) { return emitEntryTaskClass(main) },
		globalErrorClass: func() ([]byte, error) {
			return emitStructClass(&structLayout{name: "$UninitializedBindingError", className: globalErrorClass,
				implementsError: true, fields: []structField{{name: "message", typ: stringType()}}})
		},
		futureErrorClass: func() ([]byte, error) {
			return emitStructClass(&structLayout{name: "FutureError", className: futureErrorClass, implementsError: true,
				fields: []structField{{name: "details", typ: stringType()}}})
		},
		raisedClass:        emitRaisedClass,
		outcomeClass:       emitOutcomeClass,
		errorClass:         emitErrorInterface,
		armClass:           emitArmClass,
		stringClass:        emitStringClass,
		limitsClass:        emitLimitsClass,
		charsClass:         emitStrCharsClass,
		bytesClass:         emitStrBytesClass,
		graphemeClass:      emitGraphemeClass,
		graphemesClass:     emitStrGraphemesClass,
		interfaceViewClass: emitInterfaceViewMarker,
		unitClass:          emitUnitClass,
		truthClass:         emitTruthClass,
	}
	for class, field := range cellFields {
		classes[class] = func() ([]byte, error) { return emitCellClass(class, field) }
	}
	return classes
}

// indexSize grows with every class that the lowering or an emitted class asks
// for.
func (c *closedBuild) indexSize() int {
	size := len(*c.spawns) + len(allUnions) + len(funcIfaces) + len(lambdaClasses) + len(interfaceViews) +
		len(foreignInterfaceBridges) + len(allIfaces) + len(c.arrays) + len(pendingStructs) + len(definitionValues) + len(largeStringImages) + len(slotCalls)
	for _, family := range genericLambdaFamilyOrder {
		size += 1 + len(family.members)
	}
	return size
}

// classIndex returns how to make each class of the program but Program.
func (c *closedBuild) classIndex() (map[string]func() ([]byte, error), error) {
	runtime, err := ensureDynClasses()
	if err != nil {
		return nil, err
	}
	index := fixedClasses(c.main)
	index[exitStatusTableClass] = c.exits
	image := func(name string, body []byte) {
		index[name] = func() ([]byte, error) { return body, nil }
	}
	for _, layout := range append(append([]*structLayout(nil), c.structOrder...), pendingStructs...) {
		if layout.retained {
			for _, field := range layout.fields {
				noteArrayType(c.arrays, field.typ)
			}
		}
	}
	for _, union := range allUnions {
		for _, variant := range union.variants {
			noteArrayType(c.arrays, variant) // its factory's descriptor names the class
		}
		index[union.className] = func() ([]byte, error) { return emitUnionClass(union) }
	}
	for _, site := range *c.spawns {
		index[site.className] = func() ([]byte, error) { return c.emitSpawnClass(site) }
	}
	for class, typ := range funcIfaces {
		index[class] = func() ([]byte, error) { return emitFuncIface(typ) }
	}
	for _, lambda := range lambdaClasses {
		image(lambda.name, lambda.body)
	}
	for _, family := range genericLambdaFamilyOrder {
		index[family.typ.class] = func() ([]byte, error) { return emitGenericLambdaFamily(family), nil }
		for _, plan := range family.members {
			if plan.class {
				index[plan.storage] = func() ([]byte, error) {
					if err := c.flushGenericLambdaEntries(); err != nil {
						return nil, err
					}
					return emitGenericLambdaClass(plan)
				}
			}
		}
	}
	if openArraysNeeded {
		index[openArraysClass] = func() ([]byte, error) { return c.emitOpenArraysClass(c.arrays) }
	}
	for class, bridge := range foreignInterfaceBridges {
		index[class] = func() ([]byte, error) { return emitForeignInterfaceBridge(class, bridge) }
	}
	for name, view := range interfaceViews {
		index[name] = func() ([]byte, error) { return emitInterfaceViewClass(name, view) }
	}
	for name, body := range runtime {
		if class, found := strings.CutSuffix(name, ".class"); found {
			image(class, body)
		}
	}
	for _, iface := range allIfaces {
		if iface.className != "" && iface.className != errorClass {
			index[iface.className] = func() ([]byte, error) { return emitIfaceClass(iface) }
		}
	}
	if separateSlots() {
		for _, iface := range allIfaces {
			for _, method := range iface.methods {
				if separateSlot(method) {
					index[slotClass(method)] = func() ([]byte, error) { return emitSlotClass(method) }
				}
			}
		}
		for class, call := range slotCalls {
			index[class] = func() ([]byte, error) { return emitSlotCallClass(class, call) }
		}
	}
	for class, elem := range c.arrays {
		index[class] = func() ([]byte, error) { return emitArrayClass(class, elem) }
	}
	for _, layout := range append(append([]*structLayout(nil), c.structOrder...), pendingStructs...) {
		if layout.primitiveType == nil {
			index[layout.className] = func() (body []byte, err error) {
				err = withLayoutTypes(layout, func() error {
					body, err = emitStructClass(layout)
					return err
				})
				return body, err
			}
		}
	}
	for class := range definitionValues {
		index[class] = func() ([]byte, error) { return emitDefinitionClass(class) }
	}
	for class, body := range largeStringImages {
		image(class, body)
	}
	for name, body := range c.hosts {
		class := strings.TrimSuffix(name, ".class")
		if index[class] != nil {
			return nil, fmt.Errorf("Java host prelude conflicts with emitted class %s", name)
		}
		image(class, body)
	}
	return index, nil
}

func (c *closedBuild) fromJava(name string) bool {
	runtime, _ := ensureDynClasses()
	return runtime[name+".class"] != nil || c.hosts[name+".class"] != nil
}

// entry gives the metadata that code of a closed program may read. Other
// metadata serves code loaded at run time.
func (c *closedBuild) entry(name string) (body []byte, reason string, found bool) {
	switch name {
	case sourceSitesPath:
		return sourceMetadata(), "", true
	case nominalViewsPath:
		return nominalViewMetadata(), "", true
	case dynamicSemanticTypesPath:
		return dynamicSemanticTypeMetadata(), "", true
	case nativeOSResource:
		runtime, err := ensureDynClasses()
		return runtime[name], "", err == nil && len(runtime[name]) != 0
	}
	if name == linkedLibraryPath {
		return nil, "", false // only a program with run-time code has it
	}
	if strings.HasPrefix(name, "META-INF/able-") {
		return nil, name, true
	}
	return nil, "", false
}
