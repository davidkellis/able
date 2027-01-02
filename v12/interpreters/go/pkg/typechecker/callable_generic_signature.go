package typechecker

import "able/interpreter-go/pkg/ast"

// Resolve the whole binder before its bounds so parameters may refer to peers.
func (c *Checker) callableGenericSignature(parameters []*ast.GenericParameter, where []*ast.WhereClauseConstraint) ([]GenericParamSpec, []WhereConstraintSpec) {
	var typeParams []GenericParamSpec
	var whereSpecs []WhereConstraintSpec

	if len(parameters) > 0 || len(where) > 0 {
		tempParams := make([]GenericParamSpec, 0, len(parameters))
		for _, param := range parameters {
			if param == nil || param.Name == nil || param.Name.Name == "" {
				continue
			}
			tempParams = append(tempParams, GenericParamSpec{Name: param.Name.Name})
		}
		if len(tempParams) > 0 {
			c.pushConstraintScope(tempParams, nil)
		}
		for _, param := range parameters {
			if param == nil || param.Name == nil || param.Name.Name == "" {
				continue
			}
			name := param.Name.Name
			constraints := make([]Type, 0, len(param.Constraints))
			constraintNodes := make([]ast.TypeExpression, 0, len(param.Constraints))
			for _, constraint := range param.Constraints {
				if constraint == nil || constraint.InterfaceType == nil {
					continue
				}
				constraints = append(constraints, c.resolveConstraint(constraint.InterfaceType))
				constraintNodes = append(constraintNodes, constraint.InterfaceType)
			}
			typeParams = append(typeParams, GenericParamSpec{
				Name:            name,
				Constraints:     constraints,
				ConstraintNodes: constraintNodes,
				IsInferred:      param.IsInferred,
				Places:          param.Places,
			})
		}
		for _, clause := range where {
			if clause == nil || clause.TypeParam == nil {
				continue
			}
			label := formatTypeExpressionNode(clause.TypeParam)
			subject := c.resolveTypeReference(clause.TypeParam)
			constraints := make([]Type, 0, len(clause.Constraints))
			constraintNodes := make([]ast.TypeExpression, 0, len(clause.Constraints))
			for _, constraint := range clause.Constraints {
				if constraint == nil || constraint.InterfaceType == nil {
					continue
				}
				constraints = append(constraints, c.resolveConstraint(constraint.InterfaceType))
				constraintNodes = append(constraintNodes, constraint.InterfaceType)
			}
			whereSpecs = append(whereSpecs, WhereConstraintSpec{
				TypeParam:       label,
				Subject:         subject,
				Constraints:     constraints,
				ConstraintNodes: constraintNodes,
			})
		}
		completeConstructorBounds(typeParams, whereSpecs)
		if len(tempParams) > 0 {
			c.popConstraintScope()
		}
	}
	return typeParams, whereSpecs
}
