package graal

import (
	"reflect"

	"able/interpreter-go/pkg/ast"
)

func inheritSyntaxSource(source, target ast.Node) {
	ast.SetSpan(target, source.Span())
	if path := sourceOrigins[source]; path != "" {
		sourceOrigins[target] = path
	}
	inheritDesignationRegion(source, target)
	if frames := inlineSourceOrigins[source]; len(frames) != 0 {
		inlineSourceOrigins[target] = append([]ast.Node(nil), frames...)
	}
}

// Compiler branch specialization must not share mutable identifiers or lambda
// annotations. Keep spans and module origins on every copied AST node.
func cloneSyntax[T ast.Node](node T) T {
	return cloneSyntaxValue(reflect.ValueOf(node)).Interface().(T)
}

func cloneSyntaxValue(value reflect.Value) reflect.Value {
	if !value.IsValid() {
		return value
	}
	var copy reflect.Value
	switch value.Kind() {
	case reflect.Pointer:
		if value.IsNil() {
			return value
		}
		copy = reflect.New(value.Type().Elem())
		copy.Elem().Set(cloneSyntaxValue(value.Elem()))
	case reflect.Interface:
		if value.IsNil() {
			return value
		}
		copy = reflect.New(value.Type()).Elem()
		copy.Set(cloneSyntaxValue(value.Elem()))
	case reflect.Struct:
		copy = reflect.New(value.Type()).Elem()
		copy.Set(value)
		for i := 0; i < value.NumField(); i++ {
			if value.Type().Field(i).PkgPath == "" {
				copy.Field(i).Set(cloneSyntaxValue(value.Field(i)))
			}
		}
	case reflect.Slice:
		if value.IsNil() {
			return value
		}
		copy = reflect.MakeSlice(value.Type(), value.Len(), value.Len())
		for i := 0; i < value.Len(); i++ {
			copy.Index(i).Set(cloneSyntaxValue(value.Index(i)))
		}
	default:
		return value
	}
	if value.CanInterface() && copy.CanInterface() {
		if original, ok := value.Interface().(ast.Node); ok && value.Type().Comparable() {
			if path := sourceOrigins[original]; path != "" {
				sourceOrigins[copy.Interface().(ast.Node)] = path
			}
			if frames := inlineSourceOrigins[original]; len(frames) != 0 {
				inlineSourceOrigins[copy.Interface().(ast.Node)] = append([]ast.Node(nil), frames...)
			}
			inheritDesignationRegion(original, copy.Interface().(ast.Node))
		}
	}
	return copy
}
