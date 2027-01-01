package graal

import (
	"errors"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// failureRule says which values `!`, `!!` and `or` take for a failure. In
// generic code the declaration decides (spec 11.2.2): for `x: !T` a nil that T
// brings is a success. The checker has seen the declaration; the compiler sees
// the type arguments.
type failureRule struct{ onNil, onError bool }

var everyFailure = failureRule{onNil: true, onError: true}

func (r failureRule) every() bool { return r == everyFailure }

func (r failureRule) fails(typ valType) bool {
	return typ.kind == kindNil && r.onNil || typ.kind != kindNil && r.onError
}

// failureRule is the rule for site, an `!`, `!!` or `or` whose operand has type
// operand in this instance.
func (g *gen) failureRule(site ast.Node, operand valType) failureRule {
	if len(g.subst) == 0 {
		return everyFailure
	}
	if onNil, onError := g.outcomeFailures(operand); !onNil || !onError || hasOpenOutcome(operand) {
		return everyFailure
	}
	if checkedLaterUse.failures == nil && checkedLaterUse.loadBound == nil {
		return everyFailure
	}
	key := g.checkedFactKey(failureFactName(site))
	needFacts(&checkedLaterUse.failures, &checkedLaterUse.partial.failures, key,
		func(library *libraryFacts) map[boundReceiverKey]failureRule { return library.failures },
		checkedLaterUse.loadBound, declaredFailureTable)
	if rule, ok := checkedLaterUse.failures[key]; ok {
		return rule
	}
	return everyFailure
}

// failureFactName stands for the operator in tables of the checker's facts.
func failureFactName(site ast.Node) *ast.Identifier {
	name := ast.NewIdentifier("!")
	ast.SetSpan(name, site.Span())
	return name
}

func declaredFailureTable(result typechecker.CheckResult) map[boundReceiverKey]failureRule {
	table := map[boundReceiverKey]failureRule{}
	for _, facts := range result.Failures {
		for site, fact := range facts {
			if site.Span().Start.Line != 0 {
				table[boundReceiverKeyOf(failureFactName(site), fact.File)] = failureRule{onNil: fact.Nil, onError: fact.Error}
			}
		}
	}
	return table
}

var errDeclaredFailure = errors.New("the declaration decides what fails")

// everyFailureOperand infers operands for which a producer can tell success
// from failure by itself (outcome_sink.go).
func (g *gen) everyFailureOperand(site ast.Node) func(ast.Expression) (valType, error) {
	return func(operand ast.Expression) (valType, error) {
		typ, err := g.inferType(operand)
		if err == nil && !g.failureRule(site, typ).every() {
			err = errDeclaredFailure
		}
		return typ, err
	}
}

// failsUnder reports whether a value of typ can be a failure under rule.
func (g *gen) failsUnder(rule failureRule, typ valType) bool {
	onNil, onError := g.outcomeFailures(typ)
	return onNil && rule.onNil || onError && rule.onError
}

// withoutDeclaredFailure is typ without the alternatives that rule takes for
// failures.
func (g *gen) withoutDeclaredFailure(rule failureRule, typ valType) (valType, error) {
	if !g.failsUnder(rule, typ) {
		return typ, nil
	}
	switch typ.kind {
	case kindOption, kindResult:
		inner, err := g.withoutDeclaredFailure(rule, *typ.elem)
		if err != nil || rule.onNil == (typ.kind == kindOption) {
			return inner, err
		}
		if typ.kind == kindOption {
			return nullableTypeOf(inner), nil
		}
		return outcomeType(kindResult, inner), nil
	case kindUnion:
		var rest []valType
		for _, member := range unionMembers(typ) {
			kept, err := g.withoutDeclaredFailure(rule, member)
			if err != nil {
				return valType{}, err
			}
			if kept.kind != kindNever {
				rest = append(rest, kept)
			}
		}
		switch len(rest) {
		case 0:
			return valType{kind: kindNever}, nil
		case 1:
			return rest[0], nil
		}
		return g.unionOf(rest)
	}
	return valType{kind: kindNever}, nil
}
