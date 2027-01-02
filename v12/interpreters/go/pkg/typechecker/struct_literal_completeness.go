package typechecker

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// structLiteralShapeDiagnostics reports a literal that does not give every
// field a value, or that updates a struct without named fields (spec 4.5.2,
// 4.5.3). Unknown and repeated fields are reported where they are written.
func structLiteralShapeDiagnostics(info StructType, expr *ast.StructLiteral) []Diagnostic {
	message := ""
	switch {
	case len(expr.FunctionalUpdateSources) != 0:
		if len(info.Positional) == 0 {
			return nil
		}
		message = fmt.Sprintf("`...` updates a struct with named fields; the fields of %s are positional (spec 4.5.3)", info.StructName)
	case len(info.Positional) != 0:
		if len(expr.Fields) >= len(info.Positional) {
			return nil
		}
		message = fmt.Sprintf("struct %s has %d fields, got %d", info.StructName, len(info.Positional), len(expr.Fields))
	default:
		given := map[string]bool{}
		for _, field := range expr.Fields {
			if field == nil || field.Name == nil {
				return nil // reported as a field without a name
			}
			given[field.Name.Name] = true
		}
		var missing []string
		for _, name := range slices.Sorted(maps.Keys(info.Fields)) {
			if !given[name] {
				missing = append(missing, "'"+name+"'")
			}
		}
		if len(missing) == 0 {
			return nil
		}
		noun := "field"
		if len(missing) > 1 {
			noun = "fields"
		}
		message = fmt.Sprintf("struct %s needs a value for %s %s", info.StructName, noun, strings.Join(missing, ", "))
	}
	return []Diagnostic{{Message: "typechecker: " + message, Node: expr}}
}

// literalBoundDiagnostics checks the type arguments of a struct literal, from
// its fields or written, against the struct's constraints.
func (c *Checker) literalBoundDiagnostics(info StructType, args []Type, expr *ast.StructLiteral) []Diagnostic {
	constrained := structParamConstraints(info)
	var obligations []ConstraintObligation
	for i, param := range info.TypeParams {
		use, ok := constrained[param.Name]
		if !ok || i >= len(args) || args[i] == nil || typeMentionsUnknown(args[i]) || typeHasTypeParameter(args[i]) {
			continue
		}
		for _, constraint := range use.constraints {
			obligations = append(obligations, ConstraintObligation{
				Owner: "struct " + use.owner, TypeParam: use.param, Constraint: constraint, Subject: args[i], Node: expr,
			})
		}
	}
	if bounds := appliedStructBounds(info); len(bounds) != 0 && len(args) == len(info.TypeParams) {
		subst := map[string]Type{}
		for i, param := range info.TypeParams {
			subst[param.Name] = argumentOrUnknown(args, i)
		}
		for _, use := range bounds {
			subject := substituteType(use.written, subst)
			if typeMentionsUnknown(subject) || typeHasTypeParameter(subject) {
				continue
			}
			for _, constraint := range substituteTypes(use.constraints, subst) {
				obligations = append(obligations, ConstraintObligation{
					Owner: "struct " + use.owner, TypeParam: use.param, Constraint: constraint, Subject: subject, Node: expr,
				})
			}
		}
	}
	return c.evaluateObligations(obligations)
}
