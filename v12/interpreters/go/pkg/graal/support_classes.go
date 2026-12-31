package graal

import "fmt"

// Nominal field codecs and interface views can introduce adapters after the
// initial class pass. Drain their dependencies before closing the archive.
func drainSupportClasses(classes map[string][]byte, arrays map[string]valType, structs []*structLayout) error {
	for {
		before := len(classes)
		add := func(name string, emit func() ([]byte, error)) error {
			if _, exists := classes[name+".class"]; exists {
				return nil
			}
			body, err := emit()
			if err != nil {
				return err
			}
			if len(body) == 0 {
				return fmt.Errorf("missing generated class body: %s", name)
			}
			classes[name+".class"] = body
			return nil
		}
		for _, layout := range append(append([]*structLayout(nil), structs...), pendingStructs...) {
			if layout.primitiveType == nil {
				if layout.retained || activeDeadCode.keepsEntries() {
					for _, field := range layout.fields {
						noteArrayType(arrays, field.typ)
					}
				}
				if err := add(layout.className, func() ([]byte, error) { return emitStructClass(layout) }); err != nil {
					return err
				}
			}
		}
		for _, union := range allUnions {
			for _, variant := range union.variants {
				noteArrayType(arrays, variant) // its factory's descriptor names the class
			}
			if err := add(union.className, func() ([]byte, error) { return emitUnionClass(union) }); err != nil {
				return err
			}
		}
		for _, iface := range allIfaces {
			if iface.className != "" && iface.className != errorClass {
				if err := add(iface.className, func() ([]byte, error) { return emitIfaceClass(iface) }); err != nil {
					return err
				}
			}
		}
		for _, iface := range allIfaces {
			for _, method := range iface.methods {
				if separateSlot(method) {
					if err := add(slotClass(method), func() ([]byte, error) { return emitSlotClass(method) }); err != nil {
						return err
					}
				}
			}
		}
		for name, call := range slotCalls {
			if err := add(name, func() ([]byte, error) { return emitSlotCallClass(name, call) }); err != nil {
				return err
			}
		}
		for name, elem := range arrays {
			if err := add(name, func() ([]byte, error) { return emitArrayClass(name, elem) }); err != nil {
				return err
			}
		}
		for name, spec := range foreignInterfaceBridges {
			if err := add(name, func() ([]byte, error) { return emitForeignInterfaceBridge(name, spec) }); err != nil {
				return err
			}
		}
		for name, view := range interfaceViews {
			if err := add(name, func() ([]byte, error) { return emitInterfaceViewClass(name, view) }); err != nil {
				return err
			}
		}
		for name, typ := range funcIfaces {
			if err := add(name, func() ([]byte, error) { return emitFuncIface(typ) }); err != nil {
				return err
			}
		}
		for _, class := range lambdaClasses {
			if err := add(class.name, func() ([]byte, error) { return class.body, nil }); err != nil {
				return err
			}
		}
		if len(classes) == before {
			return nil
		}
	}
}
