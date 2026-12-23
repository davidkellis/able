package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// structPatternView shows a struct pattern the declaration behind an applied
// subject type: `Node i32` as the struct with its fields instantiated, a
// generic union as its members, and `!T` as T or Error.
func (c *Checker) structPatternView(typ Type) Type {
	switch value := unwrapPatternCoverageAlias(typ).(type) {
	case AppliedType:
		switch base := unwrapPatternCoverageAlias(value.Base).(type) {
		case StructType:
			if base.StructName == "Result" && len(value.Arguments) == 1 {
				return UnionLiteralType{Members: []Type{value.Arguments[0], c.lookupErrorType()}}
			}
			return appliedStructType(base, value.Arguments)
		case UnionType:
			return instantiateUnionTypeArgs(base, value.Arguments)
		}
	case NullableType:
		return NullableType{Inner: c.structPatternView(value.Inner)}
	}
	return typ
}

func appliedStructType(base StructType, args []Type) StructType {
	if len(base.TypeParams) != len(args) || len(args) == 0 {
		return base
	}
	subst := make(map[string]Type, len(args))
	for i, param := range base.TypeParams {
		subst[param.Name] = args[i]
	}
	out := base
	out.Fields = make(map[string]Type, len(base.Fields))
	for name, field := range base.Fields {
		out.Fields[name] = substituteType(field, subst)
	}
	out.Positional = make([]Type, len(base.Positional))
	for i, field := range base.Positional {
		out.Positional[i] = substituteType(field, subst)
	}
	return out
}

// structPatternShape matches a pattern's field forms to the struct it
// destructures: `{ a, b }` reads by name or by position, as the struct is
// declared (spec 5.2.3, 5.2.4).
func structPatternShape(pat *ast.StructPattern, info StructType) []Diagnostic {
	if len(info.Positional) == 0 {
		for _, field := range pat.Fields {
			if field != nil && field.FieldName == nil && len(info.Fields) > 0 {
				return []Diagnostic{{
					Message: fmt.Sprintf("typechecker: struct '%s' has named fields; a pattern names each one (spec 5.2.3)", info.StructName),
					Node:    pat,
				}}
			}
		}
		return nil
	}
	if len(pat.Fields) != len(info.Positional) {
		return []Diagnostic{{
			Message: fmt.Sprintf("typechecker: struct field count mismatch in destructuring: '%s' has %d positional field(s), the pattern has %d (spec 5.2.4)", info.StructName, len(info.Positional), len(pat.Fields)),
			Node:    pat,
		}}
	}
	for _, field := range pat.Fields {
		if field == nil || field.FieldName == nil {
			continue
		}
		if target := field.FieldTarget(); field.Binding != nil || target == nil || target.Name != field.FieldName.Name {
			if _, discard := field.Pattern.(*ast.WildcardPattern); discard && field.Binding == nil {
				continue
			}
			return []Diagnostic{{
				Message: fmt.Sprintf("typechecker: struct '%s' has positional fields; '%s' is not a field name (spec 5.2.4)", info.StructName, field.FieldName.Name),
				Node:    field,
			}}
		}
	}
	return nil
}

// structFieldsMayMatch reports whether every nested pattern can match some
// value of its field's type; a pattern with one that cannot is impossible
// (spec 5.2.8). A wrong field name or count is reported by the shape check.
func (c *Checker) structFieldsMayMatch(env *Environment, pat *ast.StructPattern, info StructType) bool {
	if !structPatternShapeFits(pat, info) {
		return true
	}
	for i, field := range pat.Fields {
		if field == nil {
			continue
		}
		var typ Type
		if len(info.Positional) > 0 {
			typ = info.Positional[i]
		} else if field.FieldName != nil {
			typ = info.Fields[field.FieldName.Name]
		}
		if !c.patternMayMatchType(env, field.Pattern, typ) {
			return false
		}
	}
	return true
}

func (c *Checker) patternMayMatchType(env *Environment, pattern ast.Pattern, typ Type) bool {
	components, known := c.patternCoverageComponents(typ)
	if !known || pattern == nil {
		return true
	}
	for _, component := range components {
		if c.patternMayMatch(env, pattern, component) {
			return true
		}
	}
	return false
}

// impossiblePattern reports a struct pattern on the left of a
// declaration, assignment or condition with a field pattern no value of the
// field's type can match, and a discard that no value passes. A discard does
// not convert: `_: void` tests for void.
func (c *Checker) impossiblePattern(env *Environment, s *ast.AssignmentExpression, value Type) []Diagnostic {
	pattern, ok := s.Left.(ast.Pattern)
	switch left := s.Left.(type) {
	case *ast.StructPattern:
	case *ast.TypedPattern:
		_, ok = left.Pattern.(*ast.WildcardPattern)
	default:
		ok = false
	}
	if !ok || s.PatternChecked || value == nil || isUnknownType(value) || c.patternMayMatchType(env, pattern, value) {
		return nil
	}
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: pattern can never match a value of type %s (spec 5.2.8)", typeName(value)),
		Node:    s.Left,
	}}
}
