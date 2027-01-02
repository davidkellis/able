package graal

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// `fn show_all<T>(xs: Array T) where Array T: Display` bounds a type made with
// a type parameter. The call proves the bound for its own T, in its own scope,
// and keeps the proven type among the specialization's type arguments under a
// name no source can spell. The body receives the implementations chosen there
// as evidence, like a default body does (§10.3.4).

const appliedWherePrefix = "where "

// appliedWhereTarget reports a where clause's subject that is no parameter
// itself but mentions one of names.
func appliedWhereTarget(subject ast.TypeExpression, names []string) bool {
	if subject == nil {
		return false
	}
	if _, simple := subject.(*ast.SimpleTypeExpression); simple {
		return false
	}
	for _, name := range names {
		if mentionsType(subject, name, nil) {
			return true
		}
	}
	return false
}

// splitWhere separates the clauses for parameters from those for types made
// with one.
func splitWhere(where []*ast.WhereClauseConstraint, names []string) (plain, applied []*ast.WhereClauseConstraint) {
	for _, clause := range where {
		if clause != nil && appliedWhereTarget(clause.TypeParam, names) {
			applied = append(applied, clause)
		} else if clause != nil {
			plain = append(plain, clause)
		}
	}
	return plain, applied
}

// proveAppliedWhere adds what the applied clauses of where prove to bound.
// Their names belong to the declaration, whose scope is active; the
// implementations are those the caller sees.
func proveAppliedWhere(where []*ast.WhereClauseConstraint, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, caller *globalScope, evidence receivedEvidence, selections []callUsingSelection) error {
	_, applied := splitWhere(where, slices.Collect(maps.Keys(bound)))
	for _, clause := range applied {
		value, err := resolveTypeEnv(clause.TypeParam, structs, ifaces, bound)
		if err != nil {
			return err
		}
		var classes []string
		for _, constraint := range clause.Constraints {
			class, err := constraintClass(constraint, structs, ifaces, bound)
			if err != nil {
				return err
			}
			classes = append(classes, class)
		}
		declaration, own := activeGlobals, bodyEvidence
		activeGlobals, bodyEvidence = caller, evidence
		proven, err := bindCallUsing(value, classes, structs, ifaces, selections)
		activeGlobals, bodyEvidence = declaration, own
		if err != nil {
			return fmt.Errorf("%s: %w", ast.TypeLabel(clause.TypeParam), err)
		}
		bound[appliedWherePrefix+strconv.Itoa(len(appliedWhereNames(bound)))] = proven
	}
	return nil
}

// proveAppliedWhere proves the bounds of an implementation, and those of the
// struct it is for, on types made with their parameters.
func (template *interfaceImplTemplate) proveAppliedWhere(target valType, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) bool {
	where := template.definition.WhereClause
	if len(where) != 0 && proveAppliedWhere(where, bound, structs, ifaces, activeGlobals, bodyEvidence, nil) != nil {
		return false
	}
	var kept []valType
	if keptApplied.template == template {
		kept = keptApplied.values
	}
	return proveStructAppliedBounds(target, bound, kept, activeGlobals, nil) == nil
}

// appliedWhereKey distinguishes what was proved, in the name of an
// implementation's functions.
func appliedWhereKey(bound map[string]valType) string {
	names := appliedWhereNames(bound)
	if len(names) == 0 {
		return ""
	}
	var proven []valType
	for _, name := range names {
		proven = append(proven, bound[name])
	}
	return ":where:" + dictionarySpecKey(valType{arguments: proven})
}

// proveStructAppliedBounds proves a struct's own bounds on types made with its
// parameters for a method on it, whose body has them without writing them.
func proveStructAppliedBounds(receiver valType, bound map[string]valType, kept []valType, caller *globalScope, selections []callUsingSelection) error {
	layout := layoutByClassName(nil, receiver.class)
	if receiver.kind != kindStruct || layout == nil || layout.template == nil {
		return nil
	}
	_, applied := splitWhere(layout.template.where, layout.template.typeParams)
	if len(applied) == 0 {
		return nil
	}
	if len(kept) == len(applied) {
		bindStructAppliedValues(bound, kept)
		return nil
	}
	own := map[string]valType{}
	for i, argument := range structArguments(receiver, layout) {
		own[layout.template.typeParams[i]] = argument
	}
	declared := currentTypes()
	defer declared.activate()
	if home := layout.template.home; home != nil {
		home.types.activate()
	}
	structs, ifaces := captureTemplateScope(layout.template)
	if err := proveAppliedWhere(applied, own, structs, ifaces, caller, bodyEvidence, selections); err != nil {
		if len(selections) == 0 {
			return nil // No implementation is visible here; the body looks for one.
		}
		return err
	}
	var proven []valType
	for _, name := range appliedWhereNames(own) {
		proven = append(proven, own[name])
	}
	bindStructAppliedValues(bound, proven)
	return nil
}

// appliedWhereNames lists the entries proveAppliedWhere added.
func appliedWhereNames(bound map[string]valType) []string {
	var names []string
	for name := range bound {
		if strings.HasPrefix(name, appliedWherePrefix) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func appliedWhereEvidence(bound map[string]valType) []*ifaceLayout {
	var evidence []*ifaceLayout
	for _, name := range appliedWhereNames(bound) {
		evidence = append(evidence, bound[name].dictionaries...)
	}
	return evidence
}

// withBodyEvidence adds the implementations a body received for value's very
// type: its own where clause decides before what its package sees.
func withBodyEvidence(value valType) valType {
	var received []*ifaceLayout
	for _, iface := range bodyEvidence.implementations {
		if iface.implementation != nil && implementationTarget(iface).same(value) && !slices.ContainsFunc(value.dictionaries, func(own *ifaceLayout) bool { return interfaceProvides(own, iface.className) }) {
			received = append(received, iface)
		}
	}
	if len(received) != 0 {
		value.dictionaries = append(slices.Clone(value.dictionaries), received...)
	}
	return value
}
