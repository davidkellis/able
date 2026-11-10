package interpreter

import "able/interpreter-go/pkg/ast"

func (i *Interpreter) enforceConstraintSpecsForPackage(constraints []constraintSpec, typeArgs map[string]ast.TypeExpression, packageName string) error {
	for _, spec := range constraints {
		subject := substituteTypeParamsWithMap(spec.subject, typeArgs)
		if err := i.enforceConstraintSpecSubjectForPackage(spec, subject, packageName); err != nil {
			return err
		}
	}
	return nil
}
