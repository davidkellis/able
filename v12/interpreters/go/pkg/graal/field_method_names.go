package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// checkFieldMethodNames rejects an inherent method that takes a receiver and
// is named like a field of its struct (§9.4). The checker reports it with both
// positions; this covers code defined at run time.
func checkFieldMethodNames(filename string, module *ast.Module, structs map[string]*structLayout) error {
	for _, stmt := range module.Body {
		block, ok := stmt.(*ast.MethodsDefinition)
		if !ok || block == nil {
			continue
		}
		name, fields := targetStructFields(module, block.TargetType, structs)
		if len(fields) == 0 {
			continue
		}
		for _, fn := range block.Definitions {
			if fn != nil && fn.ID != nil && fields[fn.ID.Name] && !methodIsStatic(fn, block.TargetType) {
				return fmt.Errorf("%s:%d: method '%s' has the name of a field of struct '%s'; rename one of them (spec 9.4)", filename, lineOf(fn), fn.ID.Name, name)
			}
		}
	}
	return nil
}

// targetStructFields lists the named fields of the struct a methods target
// denotes, directly or through aliases.
func targetStructFields(module *ast.Module, target ast.TypeExpression, structs map[string]*structLayout) (string, map[string]bool) {
	for depth := 0; depth < 64; depth++ {
		if generic, ok := target.(*ast.GenericTypeExpression); ok && generic != nil {
			target = generic.Base
		}
		name, ok := typeNameOf(target)
		if !ok {
			return "", nil
		}
		fields := map[string]bool{}
		// The module's own layouts have no fields yet.
		for _, stmt := range module.Body {
			if def, ok := stmt.(*ast.StructDefinition); ok && def.ID != nil && def.ID.Name == name {
				for _, field := range def.Fields {
					if field != nil && field.Name != nil {
						fields[field.Name.Name] = true
					}
				}
				return name, fields
			}
		}
		if template := structTemplates[name]; template != nil {
			if !template.positional {
				for _, field := range template.fields {
					fields[field.name] = true
				}
			}
			return name, fields
		}
		if layout := structs[name]; layout != nil {
			if !layout.positional {
				for _, field := range layout.fields {
					fields[field.name] = true
				}
			}
			return name, fields
		}
		if template := aliasTemplates[name]; template != nil {
			target = template.target
		} else if target = typeAliases[name]; target == nil {
			return "", nil
		}
	}
	return "", nil
}
