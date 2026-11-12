package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// A union parameter is matched as a set. Concrete alternatives consume their
// matching types; a remaining type variable receives the unmatched alternatives.
// Nominal generic members stay invariant and must infer a unique binding.
func bindUnionTypePattern(pattern *ast.UnionTypeExpression, got valType, bound map[string]valType, params map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) error {
	remaining := patternAlternatives(got)
	var variables []ast.TypeExpression
	for _, member := range flattenUnionVariants(pattern.Members) {
		if name, ok := typeNameOf(member); ok && params[name] {
			variables = append(variables, member)
			continue
		}
		matches := []int{}
		var chosen map[string]valType
		for i, variant := range remaining {
			trial := map[string]valType{}
			for name, typ := range bound {
				trial[name] = typ
			}
			if err := bindTypeExpr(member, variant, trial, params, structs, ifaces, subst); err != nil {
				continue
			}
			if chosen != nil && !sameTypeBindings(chosen, trial) {
				return fmt.Errorf("union pattern has ambiguous generic bindings")
			}
			chosen = trial
			matches = append(matches, i)
		}
		if chosen != nil {
			for name, typ := range chosen {
				bound[name] = typ
			}
			keep := remaining[:0]
			next := 0
			for i, variant := range remaining {
				if next < len(matches) && matches[next] == i {
					next++
				} else {
					keep = append(keep, variant)
				}
			}
			remaining = keep
		}
	}
	if len(variables) == 0 {
		if len(remaining) != 0 {
			return fmt.Errorf("argument does not match union alternatives")
		}
		return nil
	}
	if len(variables) != 1 {
		return fmt.Errorf("union pattern cannot uniquely infer multiple type variables")
	}
	if len(remaining) == 0 {
		return nil // Another argument can still provide the missing type evidence.
	}
	typ := remaining[0]
	if len(remaining) > 1 {
		typ = internInlineUnion(remaining)
	}
	return bindTypeExpr(variables[0], typ, bound, params, structs, ifaces, subst)
}

func sameTypeBindings(left, right map[string]valType) bool {
	if len(left) != len(right) {
		return false
	}
	for name, typ := range left {
		if other, ok := right[name]; !ok || !typ.same(other) {
			return false
		}
	}
	return true
}

func internInlineUnion(variants []valType) valType {
	names := make([]string, len(variants))
	for i, variant := range variants {
		names[i] = variantKey(variant)
	}
	key := "inline:" + strings.Join(names, "_or_")
	if union := compileUnions[key]; union != nil {
		return unionValueType(union, nil, variants)
	}
	union := &unionLayout{name: key, className: "able/prog/Ui_" + strings.Join(names, "_or_"), variants: eraseUnionVariants(variants)}
	registerUnion(key, union)
	return unionValueType(union, nil, variants)
}
