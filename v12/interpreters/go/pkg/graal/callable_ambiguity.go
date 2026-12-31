package graal

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
)

// callableAmbiguity reports a call that several equally specific callables
// match (spec 7.7, 9.4). Selection may run without the call's node; the
// innermost expression being compiled then supplies the location.
type callableAmbiguity struct {
	file       string
	node       ast.Node
	candidates []string
}

func (e *callableAmbiguity) Error() string {
	return fmt.Sprintf("%s:%d: ambiguous overload; candidates: %s", e.file, lineOf(e.node), strings.Join(e.candidates, ", "))
}

// undeterminedOwner is a call through a generic type's name that leaves one of
// its type parameters open.
type undeterminedOwner struct {
	file, parameter, owner, method string
	node                           ast.Node
}

func (e *undeterminedOwner) Error() string {
	return fmt.Sprintf("%s:%d: cannot infer type parameter %s of %s: nothing in this call of %s.%s determines it", e.file, lineOf(e.node), e.parameter, e.owner, e.owner, e.method)
}

func locateAmbiguity(err error, node ast.Node) {
	var undetermined *undeterminedOwner
	if err != nil && errors.As(err, &undetermined) && lineOf(undetermined.node).line == 0 {
		undetermined.node = node
	}
	var ambiguity *callableAmbiguity
	if err != nil && errors.As(err, &ambiguity) && lineOf(ambiguity.node).line == 0 {
		ambiguity.node = node
	}
}

// ambiguousCallable lists the candidates no other candidate beats.
func (g *gen) ambiguousCallable(candidates []*callableCandidate, node ast.Node) error {
	var labels []string
	for i, candidate := range candidates {
		beaten := false
		for j, other := range candidates {
			beaten = beaten || i != j && g.callableMoreSpecific(other, candidate)
		}
		if !beaten {
			labels = append(labels, callableLabel(candidate))
		}
	}
	sort.Strings(labels) // method targets are found in map order
	return &callableAmbiguity{file: g.file, node: node, candidates: labels}
}

func callableLabel(candidate *callableCandidate) string {
	switch {
	case candidate.declaration != nil:
		target := targetBaseName(candidate.declaration.target)
		if _, ok := derive.RangeTarget(candidate.declaration.target); ok {
			target = "Range"
		}
		label := target + "." + ast.FunctionLabel(candidate.declaration.fn)
		if site := candidate.declaration.site; site != nil && site.home != nil && site.home.full != "" {
			label = site.home.full + "." + label
		}
		return label
	case candidate.bound != nil && candidate.bound.iface != nil:
		if sig := candidate.bound.method.sig; sig != nil {
			return candidate.bound.iface.name + "." + ast.SignatureLabel(sig)
		}
		return candidate.bound.iface.name + "." + candidate.bound.method.name
	case candidate.sig != nil && candidate.sig.fn != nil:
		return ast.FunctionLabel(candidate.sig.fn)
	case candidate.closure != nil:
		return candidate.closure.name
	}
	return "_"
}
