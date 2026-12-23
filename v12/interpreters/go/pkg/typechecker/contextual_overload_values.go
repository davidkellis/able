package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// A callable context supplies parameter types for selecting a declaration.
// Select before checking the result type: return types never rank overloads.
func (c *Checker) contextualFunctionValue(expr ast.Expression, actual Type, expected FunctionType) ([]Diagnostic, Type) {
	var declarations []FunctionType
	switch value := actual.(type) {
	case FunctionOverloadType:
		declarations = value.Overloads
	case FunctionType:
		declarations = []FunctionType{value}
	default:
		return nil, actual
	}
	call := &ast.FunctionCall{Callee: expr}
	var candidates []overloadCandidate
	for _, fn := range declarations {
		if len(fn.Params) != len(expected.Params) {
			continue
		}
		inst, _, diags := c.instantiateOverloadCandidate(fn, call, expected.Params, expected.Return)
		if len(diags) != 0 || len(inst.TypeParams) != 0 ||
			!invariantTypeArgumentsEquivalentWithUnknown(inst.Params, expected.Params, false) {
			continue
		}
		if len(c.evaluateObligations(inst.Obligations)) != 0 {
			continue
		}
		// The selected monomorphic value has discharged these requirements.
		inst.Where = nil
		inst.Obligations = nil
		candidates = append(candidates, overloadCandidate{
			fn: fn, inst: inst, params: inst.Params,
			isGeneric: len(fn.TypeParams) != 0, specificity: signatureSpecificityScore(fn.Params),
		})
	}
	message := ""
	if len(candidates) == 0 {
		message = "typechecker: no overloads match callable context"
	} else {
		best, ambiguous := c.selectBestOverload(candidates)
		if ambiguous {
			message = ambiguousOverloadMessage(tiedOverloadLabels("", candidates))
		} else if exactTypeEquivalent(best.inst, expected) {
			return nil, best.inst
		} else {
			message = fmt.Sprintf("typechecker: callable value has type %s, expected %s",
				formatTypeForReturnDiagnostic(best.inst), formatTypeForReturnDiagnostic(expected))
		}
	}
	return []Diagnostic{{Severity: SeverityError, Code: DiagnosticCodeCallableSignatureMismatch,
		Message: message, Node: expr}}, expected
}
