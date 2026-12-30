package graal

import "sort"

// openTextPrepared maps a prepared layout to whether its access to fields by
// name was prepared too.
var openTextPrepared map[*structLayout]bool

func openTextReady(layout *structLayout) bool {
	fields, prepared := openTextPrepared[layout]
	return layout.primitiveType != nil || prepared && (fields || leavesOutOpenFields())
}

// Nominal field codecs can be the first use of a composite packer, whose lazy
// formatter can require a generic Display body. Close those normal dependencies
// before Program is serialized, rather than selecting methods by nominal class.
func (g *gen) drainFormattingEntries(methods *[]methodInfo) error {
	if openTextPrepared == nil {
		openTextPrepared = map[*structLayout]bool{}
	}
	for {
		for _, layout := range allFormattingLayouts() {
			if openTextReady(layout) {
				continue
			}
			fields := !leavesOutOpenFields()
			openTextPrepared[layout] = fields
			if err := withLayoutTypes(layout, func() (err error) {
				if fields {
					_, err = emitNominalFields(newConstPool(), layout)
				}
				if err == nil {
					_, _, err = emitErrorPayload(newConstPool(), layout)
				}
				return err
			}); err != nil {
				return err
			}
		}
		if err := emitQueuedImpls(g.file, g.a.pool, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs, methods); err != nil {
			return err
		}
		if err := g.drainGenericLambdaEntries(methods); err != nil {
			return err
		}
		complete := len(blanketPending) == 0
		for _, layout := range allFormattingLayouts() {
			complete = complete && openTextReady(layout)
		}
		if complete {
			return nil
		}
	}
}

// withLayoutTypes runs emit with the types that the declaration of layout sees.
func withLayoutTypes(layout *structLayout, emit func() error) error {
	previous := currentTypes()
	defer previous.activate()
	if layout.owner != nil && layout.owner.home != nil {
		layout.owner.home.types.activate()
	}
	if layout.template != nil && layout.template.home != nil {
		layout.template.home.types.activate()
	}
	return emit()
}

func allFormattingLayouts() []*structLayout {
	layouts := append([]*structLayout(nil), pendingStructs...)
	for _, layout := range allStructs {
		layouts = append(layouts, layout)
	}
	sort.Slice(layouts, func(i, j int) bool { return layouts[i].className < layouts[j].className })
	return layouts
}
