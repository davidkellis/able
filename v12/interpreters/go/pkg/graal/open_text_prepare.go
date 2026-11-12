package graal

import "sort"

var openTextPrepared map[*structLayout]bool

// Nominal field codecs can be the first use of a composite packer, whose lazy
// formatter can require a generic Display body. Close those normal dependencies
// before Program is serialized, rather than selecting methods by nominal class.
func (g *gen) drainFormattingEntries(methods *[]methodInfo) error {
	if openTextPrepared == nil {
		openTextPrepared = map[*structLayout]bool{}
	}
	for {
		for _, layout := range allFormattingLayouts() {
			if layout.primitiveType != nil || openTextPrepared[layout] {
				continue
			}
			openTextPrepared[layout] = true
			previous := currentTypes()
			if layout.owner != nil && layout.owner.home != nil {
				layout.owner.home.types.activate()
			}
			if layout.template != nil && layout.template.home != nil {
				layout.template.home.types.activate()
			}
			_, err := emitNominalFields(newConstPool(), layout)
			if err == nil {
				_, _, err = emitErrorPayload(newConstPool(), layout)
			}
			previous.activate()
			if err != nil {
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
			complete = complete && (layout.primitiveType != nil || openTextPrepared[layout])
		}
		if complete {
			return nil
		}
	}
}

func allFormattingLayouts() []*structLayout {
	layouts := append([]*structLayout(nil), pendingStructs...)
	for _, layout := range allStructs {
		layouts = append(layouts, layout)
	}
	sort.Slice(layouts, func(i, j int) bool { return layouts[i].className < layouts[j].className })
	return layouts
}
