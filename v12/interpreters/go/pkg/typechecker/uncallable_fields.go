package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// uncallableFieldNote explains a call `value.name()` that found only a field
// which is not callable, and no method of that name (§9.4).
func (c *Checker) uncallableFieldNote(callee ast.Expression) string {
	member, ok := callee.(*ast.MemberAccessExpression)
	if !ok || member == nil {
		return ""
	}
	name, ok := member.Member.(*ast.Identifier)
	if !ok || name == nil {
		return ""
	}
	object := c.infer[member.Object]
	if nullable, ok := object.(NullableType); ok {
		object = nullable.Inner
	}
	var fields map[string]Type
	switch owner := object.(type) {
	case StructType:
		fields = owner.Fields
	case StructInstanceType:
		fields = owner.Fields
	}
	if fields[name.Name] == nil {
		return ""
	}
	note := fmt.Sprintf("; '%s' is a field of %s, which has no method of that name here", name.Name, formatType(object))
	if hint := c.hiddenMethodHint(object, name.Name); hint != "" {
		note += ": " + hint
	}
	return note
}

// arrayField is the type of a field of the kernel's Array struct.
func (c *Checker) arrayField(name string) (Type, bool) {
	if c.preludeEnv == nil || name == "storage_handle" {
		return nil, false
	}
	declared, ok := c.preludeEnv.Lookup("Array")
	if !ok {
		return nil, false
	}
	array, ok := declared.(StructType)
	if !ok {
		return nil, false
	}
	field := array.Fields[name]
	return field, field != nil
}
