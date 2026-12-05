package programlower

import (
	"fmt"
	"sort"
	"strings"
)

// FlowRejection is the stable, production-neutral explanation for one
// function whose frozen body is suitable only for preflight. It is deliberately
// kept outside ProgramImage: diagnostics do not participate in execution or
// change the semantic ABI.
type FlowRejection struct {
	Package    string
	Function   string
	SourcePath string
	Category   string
	Detail     string
}

const (
	FlowRejectionDynamicBoundary         = "explicit-dynamic-boundary"
	FlowRejectionUnsupportedAST          = "unsupported-ast-node"
	FlowRejectionUnsupportedMatchPattern = "unsupported-match-pattern"
	FlowRejectionUnsupportedForPattern   = "unsupported-for-pattern"
	FlowRejectionUnsupportedAssignment   = "unsupported-assignment-target"
	FlowRejectionUnsupportedParameter    = "unsupported-parameter-pattern"
	FlowRejectionGuardedMatch            = "guarded-match-clause"
	FlowRejectionLabeledControl          = "labeled-control"
	FlowRejectionUnsupportedExpression   = "unsupported-expression"
	FlowRejectionUnsupportedStatement    = "unsupported-statement"
	FlowRejectionIncompatibleMove        = "incompatible-register-move"
	FlowRejectionFlowLowering            = "flow-lowering"
)

func dynamicFlowRejection(
	packageName, function, sourcePath string,
	features []string,
) FlowRejection {
	sort.Strings(features)
	features = compactStrings(features)
	detail := "dynamic feature"
	if len(features) != 0 {
		detail += ": " + strings.Join(features, ", ")
	}
	return FlowRejection{
		Package: packageName, Function: function, SourcePath: sourcePath,
		Category: FlowRejectionDynamicBoundary, Detail: detail,
	}
}

func classifyFlowRejection(
	packageName, function, sourcePath string,
	err error,
) FlowRejection {
	detail := strings.TrimSpace(err.Error())
	detail = strings.TrimPrefix(detail, "semanticabi flow: ")
	category := FlowRejectionFlowLowering
	switch {
	case strings.HasPrefix(detail, "unsupported AST node "):
		category = FlowRejectionUnsupportedAST
	case strings.HasPrefix(detail, "unsupported match pattern "):
		category = FlowRejectionUnsupportedMatchPattern
	case strings.HasPrefix(detail, "unsupported for pattern "):
		category = FlowRejectionUnsupportedForPattern
	case strings.HasPrefix(detail, "unsupported assignment target "):
		category = FlowRejectionUnsupportedAssignment
	case strings.HasPrefix(detail, "unsupported parameter pattern "):
		category = FlowRejectionUnsupportedParameter
	case strings.HasPrefix(detail, "guarded match clause "):
		category = FlowRejectionGuardedMatch
	case strings.HasPrefix(detail, "labeled break ") ||
		strings.HasPrefix(detail, "labeled continue "):
		category = FlowRejectionLabeledControl
	case strings.HasPrefix(detail, "unsupported expression "):
		category = FlowRejectionUnsupportedExpression
	case strings.HasPrefix(detail, "unsupported statement "):
		category = FlowRejectionUnsupportedStatement
	case strings.Contains(detail, "moves incompatible register types "):
		category = FlowRejectionIncompatibleMove
	}
	return FlowRejection{
		Package: packageName, Function: function, SourcePath: sourcePath,
		Category: category, Detail: detail,
	}
}

func sortFlowRejections(values []FlowRejection) {
	sort.Slice(values, func(left, right int) bool {
		a, b := values[left], values[right]
		switch {
		case a.Package != b.Package:
			return a.Package < b.Package
		case a.Function != b.Function:
			return a.Function < b.Function
		case a.Category != b.Category:
			return a.Category < b.Category
		case a.Detail != b.Detail:
			return a.Detail < b.Detail
		default:
			return a.SourcePath < b.SourcePath
		}
	})
}

func validateFlowRejections(
	preflightFunctions int,
	values []FlowRejection,
) error {
	if len(values) != preflightFunctions {
		return fmt.Errorf(
			"semanticabi program lowering: rejection coverage mismatch: preflight=%d reasons=%d",
			preflightFunctions,
			len(values),
		)
	}
	for _, value := range values {
		if value.Package == "" || value.Function == "" ||
			value.SourcePath == "" || value.Category == "" ||
			value.Detail == "" {
			return fmt.Errorf(
				"semanticabi program lowering: incomplete rejection reason for %s.%s",
				value.Package,
				value.Function,
			)
		}
	}
	return nil
}

func compactStrings(values []string) []string {
	if len(values) < 2 {
		return values
	}
	result := values[:1]
	for _, value := range values[1:] {
		if value != result[len(result)-1] {
			result = append(result, value)
		}
	}
	return result
}
