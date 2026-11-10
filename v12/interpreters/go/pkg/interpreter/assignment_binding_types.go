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
