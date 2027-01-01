package ast

// PatternNames lists the names that the left side of a declaration or
// assignment binds, in source order.
func PatternNames(target AssignmentTarget) []*Identifier {
	var names []*Identifier
	var pattern func(Pattern)
	pattern = func(p Pattern) {
		switch p := p.(type) {
		case *Identifier:
			if p.Name != "_" {
				names = append(names, p)
			}
		case *TypedPattern:
			pattern(p.Pattern)
		case *ArrayPattern:
			for _, item := range p.Elements {
				pattern(item)
			}
			pattern(p.RestPattern)
		case *StructPattern:
			for _, field := range p.Fields {
				if field == nil {
					continue
				}
				pattern(field.Pattern)
				if field.Binding != nil {
					pattern(field.Binding)
				}
			}
		}
	}
	if p, ok := target.(Pattern); ok {
		pattern(p)
	}
	return names
}

// OwnNames are the names a module declares at package level. They take
// precedence over those of `import pkg.*` (spec 13.4). An assignment with `=`
// writes an imported variable of the name, so it does not count.
func OwnNames(module *Module) map[string]bool {
	names := map[string]bool{}
	if module == nil {
		return names
	}
	for _, stmt := range module.Body {
		var id *Identifier
		switch def := stmt.(type) {
		case *InterfaceDefinition:
			id = def.ID
		case *StructDefinition:
			id = def.ID
		case *UnionDefinition:
			id = def.ID
		case *TypeAliasDefinition:
			id = def.ID
		case *FunctionDefinition:
			id = def.ID
		case *ImplementationDefinition:
			id = def.ImplName
		case *ExternFunctionBody:
			if def.Signature != nil {
				id = def.Signature.ID
			}
		case *AssignmentExpression:
			if def.Operator == AssignmentDeclare {
				for _, name := range PatternNames(def.Left) {
					names[name.Name] = true
				}
			}
		}
		if id != nil {
			names[id.Name] = true
		}
	}
	return names
}

// SelectedNames are the names that a selective import binds.
func SelectedNames(imp *ImportStatement) []string {
	var names []string
	for _, selector := range imp.Selectors {
		if selector == nil || selector.Name == nil {
			continue
		}
		if selector.Alias != nil && selector.Alias.Name != "" {
			names = append(names, selector.Alias.Name)
		} else {
			names = append(names, selector.Name.Name)
		}
	}
	return names
}
