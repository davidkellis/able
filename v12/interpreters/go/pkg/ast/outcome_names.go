package ast

import "reflect"

// ResolveOutcomeNames rewrites `Option T` and `Result T` to `?T` and `!T`,
// which they name implicitly (spec 11.2), unless the package declares or
// imports the name.
func ResolveOutcomeNames(module *Module) {
	if module == nil {
		return
	}
	implicit := map[string]bool{"Option": true, "Result": true}
	used := false
	Walk(module, func(node Node) bool {
		switch n := node.(type) {
		case *GenericTypeExpression:
			used = used || outcomeName(n, implicit) != ""
		case *ImportStatement:
			if n.IsWildcard {
				clear(implicit) // The wildcard may bind either name.
			}
			for _, selector := range n.Selectors {
				if selector != nil {
					hideOutcomeName(implicit, selector.Name)
					hideOutcomeName(implicit, selector.Alias)
				}
			}
		case *DynImportStatement:
			for _, selector := range n.Selectors {
				if selector != nil {
					hideOutcomeName(implicit, selector.Name)
					hideOutcomeName(implicit, selector.Alias)
				}
			}
		case *StructDefinition:
			hideOutcomeName(implicit, n.ID)
		case *UnionDefinition:
			hideOutcomeName(implicit, n.ID)
		case *InterfaceDefinition:
			hideOutcomeName(implicit, n.ID)
		case *TypeAliasDefinition:
			hideOutcomeName(implicit, n.ID)
		case *GenericParameter:
			hideOutcomeName(implicit, n.Name)
		}
		return true
	})
	if !used || len(implicit) == 0 {
		return
	}
	expression := reflect.TypeFor[TypeExpression]()
	rewrite := func(slot reflect.Value) {
		if slot.Type() != expression || slot.IsNil() || !slot.CanSet() {
			return
		}
		generic, ok := slot.Interface().(*GenericTypeExpression)
		if !ok {
			return
		}
		var short TypeExpression
		switch outcomeName(generic, implicit) {
		case "Option":
			short = NewNullableTypeExpression(generic.Arguments[0])
		case "Result":
			short = NewResultTypeExpression(generic.Arguments[0])
		default:
			return
		}
		SetSpan(short, generic.Span())
		slot.Set(reflect.ValueOf(short))
	}
	Walk(module, func(node Node) bool {
		value := reflect.ValueOf(node)
		if value.Kind() != reflect.Pointer || value.IsNil() || value.Elem().Kind() != reflect.Struct {
			return true
		}
		value = value.Elem()
		for i := range value.NumField() {
			field := value.Field(i)
			rewrite(field)
			if field.Kind() == reflect.Slice && field.Type().Elem() == expression {
				for j := range field.Len() {
					rewrite(field.Index(j))
				}
			}
		}
		return true
	})
}

func hideOutcomeName(names map[string]bool, id *Identifier) {
	if id != nil {
		delete(names, id.Name)
	}
}

func outcomeName(generic *GenericTypeExpression, names map[string]bool) string {
	base, ok := generic.Base.(*SimpleTypeExpression)
	if !ok || base == nil || base.Name == nil || len(generic.Arguments) != 1 || !names[base.Name.Name] {
		return ""
	}
	return base.Name.Name
}
