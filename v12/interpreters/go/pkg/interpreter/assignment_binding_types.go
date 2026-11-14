package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) convertBindingAssignment(name string, value runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	if annotation := env.BindingType(name); annotation != nil {
		return i.assignmentTypedPatternValue(annotation, bytecodeMaterializeRawValue(bytecodeSlotReadValue(value)), env)
	}
	return value, nil
}

func (i *Interpreter) rememberPatternBindingTypes(pattern ast.Pattern, env *runtime.Environment) {
	switch p := pattern.(type) {
	case *ast.TypedPattern:
		if p.TypeAnnotation == nil {
			i.rememberPatternBindingTypes(p.Pattern, env)
			return
		}
		if name, ok := resolvePatternTargetName(p.Pattern); ok {
			annotation := i.canonicalizeTypeExpressionCached(p.TypeAnnotation, env, i.typeExpressionReferencesAliasCached(p.TypeAnnotation))
			annotation = resolveRuntimeTypeBindings(annotation, env, make(map[string]struct{}))
			env.SetBindingType(name, annotation)
		}
		i.rememberPatternBindingTypes(p.Pattern, env)
	case *ast.StructPattern:
		for _, field := range p.Fields {
			if field != nil {
				i.rememberPatternBindingTypes(field.Pattern, env)
			}
		}
	case *ast.ArrayPattern:
		for _, item := range p.Elements {
			i.rememberPatternBindingTypes(item, env)
		}
		if p.RestPattern != nil {
			i.rememberPatternBindingTypes(p.RestPattern, env)
		}
	}
}

// staticPatternBindingTypes maps each identifier of a destructuring
// assignment that the checker recorded a binding type for (spec 5.1.3: an
// unannotated binding keeps its declared type) to that type.
func (i *Interpreter) staticPatternBindingTypes(pattern ast.Pattern, into map[string]ast.TypeExpression) map[string]ast.TypeExpression {
	switch p := pattern.(type) {
	case *ast.Identifier:
		if p != nil {
			if expected := i.staticAssignmentDestinationType(p); expected != nil {
				if into == nil {
					into = make(map[string]ast.TypeExpression)
				}
				into[p.Name] = expected
			}
		}
	case *ast.TypedPattern:
		if p != nil {
			into = i.staticPatternBindingTypes(p.Pattern, into)
		}
	case *ast.StructPattern:
		if p != nil {
			for _, field := range p.Fields {
				if field != nil {
					into = i.staticPatternBindingTypes(field.Pattern, into)
					if field.Binding != nil {
						into = i.staticPatternBindingTypes(field.Binding, into)
					}
				}
			}
		}
	case *ast.ArrayPattern:
		if p != nil {
			for _, element := range p.Elements {
				into = i.staticPatternBindingTypes(element, into)
			}
			if p.RestPattern != nil {
				into = i.staticPatternBindingTypes(p.RestPattern, into)
			}
		}
	}
	return into
}
