package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) noteExpectedChannel(expr ast.Expression, want valType) {
	call, ok := expr.(*ast.FunctionCall)
	if !ok {
		return
	}
	mem, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return
	}
	object, _ := mem.Object.(*ast.Identifier)
	member, _ := mem.Member.(*ast.Identifier)
	if object != nil && member != nil && g.syncConstructorKind(mem) == kindChannel && member.Name == "new" {
		channel, found := contextualChannelType(want)
		if !found {
			return
		}
		if g.channelNews == nil {
			g.channelNews = map[*ast.MemberAccessExpression]valType{}
		}
		g.channelNews[mem] = *channel.elem
	}
}

// Outcomes and aliases expose the same unique constructor result context.
// Future is a distinct handle type and supplies no Channel element evidence.
func contextualChannelType(want valType) (valType, bool) {
	var selected valType
	found, ambiguous := false, false
	// Distinct specializations may share a carrier but have different arms.
	visiting := map[*valType]bool{}
	var visit func(valType)
	visit = func(value valType) {
		switch value.kind {
		case kindChannel:
			if value.elem == nil {
				ambiguous = true
				return
			}
			if found && (!selected.same(value) || dictionarySpecKey(selected) != dictionarySpecKey(value)) {
				ambiguous = true
			}
			selected, found = value, true
		case kindOption, kindResult:
			if value.elem != nil {
				visit(*value.elem)
			}
		case kindUnion:
			layout := unionValueLayout(value)
			if layout == nil || len(layout.variants) == 0 || visiting[&layout.variants[0]] {
				ambiguous = true
				return
			}
			visiting[&layout.variants[0]] = true
			for _, variant := range layout.variants {
				visit(variant)
			}
			delete(visiting, &layout.variants[0])
		case kindInterface:
			if value.class != errorClass {
				ambiguous = true
			}
		}
	}
	visit(want)
	return selected, found && !ambiguous
}

func (g *gen) channelConstructorElement(mem *ast.MemberAccessExpression) (valType, bool) {
	if element, found := g.channelNews[mem]; found {
		return element, true
	}
	if g.hinted {
		if channel, found := contextualChannelType(g.hint); found {
			return *channel.elem, true
		}
	}
	return valType{}, false
}
