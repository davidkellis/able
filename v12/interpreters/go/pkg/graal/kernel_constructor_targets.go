package graal

import "able/interpreter-go/pkg/ast"

// Classify the declaration behind a constructor qualifier. Only the actual
// kernel declaration (or the implicit language Array family) owns its ABI;
// transparent aliases and copied definition values preserve that identity.
func (g *gen) kernelConstructorKind(name string) kindTag {
	if b, ok := g.lookupBinding(name); ok {
		return definitionKinds[b.typ.class]
	}
	if activeGlobals != nil {
		if field := activeGlobals.byID[name]; field != nil {
			if field.infer() != nil {
				return kindVoid
			}
			return definitionKinds[field.typ.class]
		}
	}
	if name == "Self" && g.fn != nil && g.fn.kernelDelegate && g.fn.self.kind == kindArray {
		return kindArray
	}
	return kernelTypeFamily(name, map[string]bool{}, g.structs)
}

func (g *gen) syncConstructorKind(mem *ast.MemberAccessExpression) kindTag {
	if qualified, ok := mem.Object.(*ast.MemberAccessExpression); ok && !qualified.Safe {
		// `cc.Channel.new(1)`: a type named through its package alias.
		owner, plain := qualified.Object.(*ast.Identifier)
		member, named := qualified.Member.(*ast.Identifier)
		if !plain || !named || g.aliases[owner.Name] == nil {
			return kindVoid
		}
		if _, bound := g.lookupBinding(owner.Name); bound {
			return kindVoid
		}
		if kind := kernelTypeFamily(owner.Name+"."+member.Name, map[string]bool{}, g.structs); kind == kindChannel || kind == kindMutex {
			return kind
		}
		return kindVoid
	}
	object, ok := mem.Object.(*ast.Identifier)
	if !ok {
		return kindVoid
	}
	if kind := g.kernelConstructorKind(object.Name); kind == kindChannel || kind == kindMutex {
		return kind
	}
	if _, bound := g.lookupBinding(object.Name); bound || g.structs[object.Name] != nil ||
		structTemplates[object.Name] != nil || typeAliases[object.Name] != nil || aliasTemplates[object.Name] != nil ||
		g.aliases[object.Name] != nil || g.fns[object.Name] != nil || g.generics[object.Name] != nil {
		return kindVoid
	}
	// Undeclared names retain the prototype's implicit kernel constructors.
	switch object.Name {
	case "Channel":
		return kindChannel
	case "Mutex":
		return kindMutex
	}
	return kindVoid
}

func kernelTypeFamily(name string, seen map[string]bool, structs map[string]*structLayout) kindTag {
	if template := structTemplates[name]; template != nil {
		return template.kernelKind
	}
	if layout := structs[name]; layout != nil {
		if layout.primitiveType != nil {
			return layout.primitiveType.kind
		}
		return kindVoid
	}
	target := typeAliases[name]
	home := aliasHomes[name]
	if template := aliasTemplates[name]; template != nil {
		target, home = template.target, template.home
	}
	if target != nil {
		key := name
		if home != nil {
			key = home.full + ":" + name
		}
		if seen[key] {
			return kindVoid
		}
		seen[key] = true
		defer delete(seen, key)
		previous := currentTypes()
		defer previous.activate()
		if home != nil {
			home.types.activate()
			structs = home.structs
		}
		if applied, ok := target.(*ast.GenericTypeExpression); ok {
			target = applied.Base
		}
		if next, ok := typeNameOf(target); ok {
			return kernelTypeFamily(next, seen, structs)
		}
		return kindVoid
	}
	if name == "Array" {
		return kindArray
	}
	return kindVoid
}
