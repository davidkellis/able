package graal

import "able/interpreter-go/pkg/ast"

// An omitted generic application in a struct pattern is supplied by the
// subject, never by the first globally instantiated type with that spelling.
func (g *gen) patternNominalMatches(name string, layout *structLayout) bool {
	if layout == nil {
		return false
	}
	if known := g.namedStruct(name); known != nil {
		return known.className == layout.className
	}
	if template := structTemplates[name]; template != nil {
		return layout.template == template
	}
	if template := aliasTemplates[name]; template != nil {
		args := make([]ast.TypeExpression, len(template.params))
		params := map[string]bool{}
		for i, param := range template.params {
			params[param] = true
			args[i] = ast.Ty(param)
		}
		pattern := ast.NewGenericTypeExpression(ast.Ty(name), args)
		return bindExactTypePattern(pattern, layoutSelfType(layout), map[string]valType{}, params, g.structs, g.ifaces) == nil
	}
	return false
}

func (g *gen) structPatternLayout(pattern *ast.StructPattern, subject valType) (*structLayout, error) {
	if subject.kind == kindStruct {
		layout := g.layoutByClass(subject.class)
		if pattern.StructType == nil || pattern.StructType.Name == "" || g.patternNominalMatches(pattern.StructType.Name, layout) {
			return g.valueStructLayout(subject, layout)
		}
		return nil, nil
	}
	if pattern.StructType == nil {
		return g.unnamedPatternLayout(pattern, subject)
	}
	if subject.kind == kindUnion || subject.kind == kindOption || subject.kind == kindResult {
		var found *structLayout
		variants := patternAlternatives(subject)
		for _, variant := range variants {
			if variant.kind != kindStruct {
				continue
			}
			layout := g.layoutByClass(variant.class)
			if !g.patternNominalMatches(pattern.StructType.Name, layout) {
				continue
			}
			if found != nil && found.className != layout.className {
				return nil, g.fail(pattern, "generic struct pattern needs an explicit type to distinguish subject variants")
			}
			var err error
			found, err = g.valueStructLayout(variant, layout)
			if err != nil {
				return nil, err
			}
		}
		if found != nil {
			return found, nil
		}
	}
	return g.namedStruct(pattern.StructType.Name), nil
}

func (g *gen) unnamedPatternLayout(pattern *ast.StructPattern, subject valType) (*structLayout, error) {
	var found *structLayout
	for _, variant := range patternAlternatives(subject) {
		if variant.kind != kindStruct {
			continue
		}
		layout := g.layoutByClass(variant.class)
		if layout == nil || pattern.IsPositional != layout.positional {
			continue
		}
		matches := true
		if pattern.IsPositional {
			matches = len(pattern.Fields) == len(layout.fields)
		} else {
			for _, field := range pattern.Fields {
				present := false
				for _, decl := range layout.fields {
					present = present || field != nil && field.FieldName != nil && field.FieldName.Name == decl.name
				}
				matches = matches && present
			}
		}
		if !matches {
			continue
		}
		if found != nil && found.className != layout.className {
			return nil, g.fail(pattern, "unnamed pattern matches multiple nominal types; use a type name")
		}
		var err error
		found, err = g.valueStructLayout(variant, layout)
		if err != nil {
			return nil, err
		}
	}
	if found == nil {
		return nil, g.fail(pattern, "struct patterns on a polymorphic subject need a type name")
	}
	return found, nil
}
