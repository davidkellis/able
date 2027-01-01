package typechecker

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// noteCompletingAssignments marks the assignments that end a callable whose
// result is a union with void, such as `!void`, with that result: the value of
// one that fits no other member is dropped there (spec 4.1.7).
func (c *Checker) noteCompletingAssignments(body ast.Expression, result Type) {
	completes := !isVoidType(result) && slices.ContainsFunc(expectedMembers(result), isVoidType)
	ast.ResultAssignments(body, func(expr *ast.AssignmentExpression) {
		if completes {
			if c.completingAssignments == nil {
				c.completingAssignments = map[*ast.AssignmentExpression]Type{}
			}
			c.completingAssignments[expr] = result
		} else {
			delete(c.completingAssignments, expr) // another expected type tried before
		}
	})
}

// checkAssignmentValue checks an assignment whose value may be used and
// records that value's type.
func (c *Checker) checkAssignmentValue(env *Environment, expr *ast.AssignmentExpression) []Diagnostic {
	diags := c.checkStatement(env, expr)
	expected := c.completingAssignments[expr]
	value, known := c.infer.get(expr)
	if expected != nil && known && c.dropsAssignedValue(expr, value, expected) {
		c.infer.set(expr, StructType{StructName: "void"})
		if c.droppedAssignments != nil && typeHasTypeParameter(value) {
			c.droppedAssignments[expr] = c.nodeOrigins[expr]
		}
	}
	return diags
}

// dropsAssignedValue reports that no value the assignment stores fits a member
// of the expected union. The error of a failed index write is no such value: it
// is the result where the union can hold it and is raised otherwise.
func (c *Checker) dropsAssignedValue(expr *ast.AssignmentExpression, value, expected Type) bool {
	if containsUnknownType(value) || !typeHasTypeParameter(value) && c.typeAssignableInExpectedContext(value, expected) {
		return false
	}
	if _, indexed := expr.Left.(*ast.IndexExpression); indexed {
		if stored, ok := resultSuccessType(value); ok {
			value = stored
		}
	}
	stored := expectedMembers(value)
	if stored == nil {
		stored = []Type{value}
	}
	return !slices.ContainsFunc(stored, func(member Type) bool { return c.storedValueFits(member, expected) })
}

// storedValueFits judges a type parameter in scope by its bounds: a T that may
// be an Error in some call is none here.
func (c *Checker) storedValueFits(value, expected Type) bool {
	if param, ok := value.(TypeParameterType); ok {
		return slices.ContainsFunc(expectedMembers(expected), func(member Type) bool {
			if other, same := member.(TypeParameterType); same {
				return other.ParameterName == param.ParameterName
			}
			iface, args, ok := interfaceFromType(member)
			return ok && c.parameterImplements(param, iface, args)
		})
	}
	rigid := map[string]Type{}
	for _, name := range typeParameterNames(value) {
		rigid[name] = StructType{StructName: "type parameter " + name}
	}
	if len(rigid) != 0 {
		value, expected = substituteType(value, rigid), substituteType(expected, rigid)
	}
	return c.typeAssignableInExpectedContext(value, expected) || c.typeAssignableToExpectedInterfaceMember(value, expected)
}
