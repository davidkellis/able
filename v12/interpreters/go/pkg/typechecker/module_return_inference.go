package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Omitted return types of package-level functions (spec §7.1.1). Functions
// are inferred callee first; functions that call one another (a cycle, or a
// function that calls itself) are inferred together: each member's return
// type grows to contain every result its body produces, where a call to a
// member contributes that member's current return type, until none grows. A
// member whose every path recurses into the cycle returns void. Bodies are
// checked speculatively here; the module pass checks them for real against
// the published signatures.

// A result such as `[f(n - 1)]` has no finite type: each pass nests the
// previous one. Inference gives up after a few passes per member or once the
// type's description passes maxInferredReturnLabel.
const (
	extraReturnInferencePasses = 8
	maxInferredReturnLabel     = 2048
)

type returnInferenceUnit struct {
	members   []*ast.FunctionDefinition
	recursive bool
}

// inferModuleReturns publishes the inferred return type of every
// package-level function whose return type is omitted, and reports cycles
// that nothing outside them calls.
func (c *Checker) inferModuleReturns(env *Environment, module *ast.Module, fileDesignations map[string]*designationSet) []Diagnostic {
	candidates := c.returnInferenceCandidates(module)
	if len(candidates) == 0 {
		return nil
	}
	units := returnInferenceUnits(module, candidates)

	spec := c.speculativeChecker()
	spec.bodyResults = map[*ast.FunctionDefinition]Type{}
	specEnv := env.Extend()
	var touched []ast.Node
	for _, stmt := range module.Body {
		if assignment, ok := stmt.(*ast.AssignmentExpression); ok {
			touched = append(touched, assignment)
		}
	}
	for _, def := range candidates {
		touched = append(touched, def)
	}
	saved := saveCallAnnotations(touched...)
	defer saved.restore()
	// Package-level bindings first, so bodies see their types.
	for _, stmt := range module.Body {
		if assignment, ok := stmt.(*ast.AssignmentExpression); ok {
			spec.designations = spec.topLevelDesignationsFor(fileDesignations, stmt)
			spec.checkStatement(specEnv, assignment)
		}
	}

	c.inferredReturns = map[*ast.FunctionDefinition]struct{}{}
	var diags []Diagnostic
	for _, unit := range units {
		diags = append(diags, c.inferUnitReturns(spec, specEnv, unit, fileDesignations)...)
	}
	return append(diags, c.uncalledCycleDiagnostics(module, units)...)
}

func (c *Checker) returnInferenceCandidates(module *ast.Module) []*ast.FunctionDefinition {
	var out []*ast.FunctionDefinition
	for _, stmt := range module.Body {
		def, ok := stmt.(*ast.FunctionDefinition)
		if !ok || def == nil || def.ID == nil || def.ReturnType != nil || isEntryMain(def) {
			continue
		}
		if def.Body == nil || len(def.Body.Body) == 0 {
			continue
		}
		if _, dup := c.duplicateFunctions[def]; dup {
			continue
		}
		if _, collected := c.functionDecls[def]; !collected {
			continue
		}
		out = append(out, def)
	}
	return out
}

// returnInferenceUnits orders the candidates' strongly connected components
// of the call graph callee first (Tarjan's algorithm emits them that way).
func returnInferenceUnits(module *ast.Module, candidates []*ast.FunctionDefinition) []returnInferenceUnit {
	byName := map[string][]*ast.FunctionDefinition{}
	for _, def := range candidates {
		byName[def.ID.Name] = append(byName[def.ID.Name], def)
	}
	edges := map[*ast.FunctionDefinition][]*ast.FunctionDefinition{}
	self := map[*ast.FunctionDefinition]bool{}
	for _, def := range candidates {
		seen := map[*ast.FunctionDefinition]bool{}
		for name := range referencedNames(def.Body) {
			for _, callee := range byName[name] {
				if callee == def {
					self[def] = true
				}
				if !seen[callee] {
					seen[callee] = true
					edges[def] = append(edges[def], callee)
				}
			}
		}
	}
	index := map[*ast.FunctionDefinition]int{}
	low := map[*ast.FunctionDefinition]int{}
	onStack := map[*ast.FunctionDefinition]bool{}
	var stack []*ast.FunctionDefinition
	var units []returnInferenceUnit
	next := 0
	var visit func(def *ast.FunctionDefinition)
	visit = func(def *ast.FunctionDefinition) {
		index[def], low[def] = next, next
		next++
		stack = append(stack, def)
		onStack[def] = true
		for _, callee := range edges[def] {
			if _, visited := index[callee]; !visited {
				visit(callee)
				low[def] = min(low[def], low[callee])
			} else if onStack[callee] {
				low[def] = min(low[def], index[callee])
			}
		}
		if low[def] != index[def] {
			return
		}
		var members []*ast.FunctionDefinition
		for {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[top] = false
			members = append(members, top)
			if top == def {
				break
			}
		}
		// Source order, for stable diagnostics.
		ordered := make([]*ast.FunctionDefinition, 0, len(members))
		for _, candidate := range candidates {
			for _, member := range members {
				if member == candidate {
					ordered = append(ordered, member)
				}
			}
		}
		units = append(units, returnInferenceUnit{members: ordered, recursive: len(ordered) > 1 || self[def]})
	}
	for _, def := range candidates {
		if _, visited := index[def]; !visited {
			visit(def)
		}
	}
	return units
}

// referencedNames collects the identifiers a node mentions.
func referencedNames(node ast.Node) map[string]struct{} {
	names := map[string]struct{}{}
	ast.Walk(node, func(n ast.Node) bool {
		if id, ok := n.(*ast.Identifier); ok && id != nil {
			names[id.Name] = struct{}{}
		}
		return true
	})
	return names
}

func (c *Checker) inferUnitReturns(spec *Checker, env *Environment, unit returnInferenceUnit, fileDesignations map[string]*designationSet) []Diagnostic {
	current := map[*ast.FunctionDefinition]Type{}
	for _, def := range unit.members {
		current[def] = UnknownType{}
	}
	pass := func() bool {
		grew := false
		for _, def := range unit.members {
			spec.designations = spec.topLevelDesignationsFor(fileDesignations, def)
			result := spec.speculativeBodyResult(env, def)
			next := settleInferredReturn(buildUnionType(current[def], result))
			if !sameInferredReturn(current[def], next) {
				current[def] = next
				c.publishInferredReturn(def, next)
				grew = true
			}
		}
		return grew
	}
	if !unit.recursive {
		pass()
		c.markInferredReturns(unit)
		return nil
	}
	voided := false
	limit := extraReturnInferencePasses + 2*len(unit.members)
	for i := 0; ; i++ {
		if i == limit || unbounded(current) {
			// No finite type contains every result, e.g. `[f(n - 1)]`.
			for _, def := range unit.members {
				c.publishInferredReturn(def, UnknownType{})
			}
			c.markInferredReturns(unit)
			return []Diagnostic{{
				Message: fmt.Sprintf("typechecker: the return type of recursive function %s grows without bound; declare it (spec 7.1.1)", unit.members[0].ID.Name),
				Node:    unit.members[0],
			}}
		}
		if pass() {
			continue
		}
		if voided {
			break
		}
		voided = true
		grew := false
		for _, def := range voidMembers(unit, current) {
			current[def] = StructType{StructName: "void"}
			c.publishInferredReturn(def, current[def])
			grew = true
		}
		if !grew {
			break
		}
	}
	c.markInferredReturns(unit)
	return nil
}

func unbounded(current map[*ast.FunctionDefinition]Type) bool {
	for _, typ := range current {
		if len(typeName(typ)) > maxInferredReturnLabel {
			return true
		}
	}
	return false
}

func (c *Checker) markInferredReturns(unit returnInferenceUnit) {
	for _, def := range unit.members {
		c.inferredReturns[def] = struct{}{}
	}
}

// speculativeBodyResult checks def's body with an unknown return type and
// returns its result type (§7.1.1, §11.2.2).
func (c *Checker) speculativeBodyResult(env *Environment, def *ast.FunctionDefinition) Type {
	fnType := c.functionDecls[def]
	fnType.Return = UnknownType{}
	c.pushFunctionGenericContext(def)
	defer c.popFunctionGenericContext()
	delete(c.bodyResults, def)
	c.checkFunctionBodyWithSignature(env, env.Extend(), def, fnType)
	if result, ok := c.bodyResults[def]; ok {
		return result
	}
	return UnknownType{}
}

// publishInferredReturn makes callers see def's return type.
func (c *Checker) publishInferredReturn(def *ast.FunctionDefinition, ret Type) {
	sig := c.functionDecls[def]
	sig.Return = ret
	c.functionDecls[def] = sig
	name := def.ID.Name
	for _, env := range []*Environment{c.moduleEnv, c.global} {
		if env == nil || !env.HasInCurrentScope(name) {
			continue
		}
		typ, _ := env.Lookup(name)
		switch v := typ.(type) {
		case FunctionType:
			if v.Definition == def {
				v.Return = ret
				env.Define(name, v)
			}
		case FunctionOverloadType:
			overloads := append([]FunctionType(nil), v.Overloads...)
			for i := range overloads {
				if overloads[i].Definition == def {
					overloads[i].Return = ret
				}
			}
			v.Overloads = overloads
			env.Define(name, v)
		}
	}
}

// settleInferredReturn forgets literal values: callers see the literal's type.
func settleInferredReturn(t Type) Type {
	switch v := t.(type) {
	case IntegerType:
		suffix := v.Suffix
		if suffix == "" {
			suffix = "i32"
		}
		return IntegerType{Suffix: suffix}
	case UnionLiteralType:
		members := make([]Type, len(v.Members))
		for i, member := range v.Members {
			members[i] = settleInferredReturn(member)
		}
		return UnionLiteralType{Members: members}
	case NullableType:
		return NullableType{Inner: settleInferredReturn(v.Inner)}
	}
	return t
}

func sameInferredReturn(a, b Type) bool {
	if isUnknownType(a) || isUnknownType(b) {
		return isUnknownType(a) && isUnknownType(b)
	}
	// Not assignability: an unknown part would make a growing type look stable.
	return exactTypeEquivalent(a, b) || typeName(a) == typeName(b)
}

// voidMembers are the members still without a type whose every result is a
// call to such a member: every path recurses into the cycle (§7.1.1).
func voidMembers(unit returnInferenceUnit, current map[*ast.FunctionDefinition]Type) []*ast.FunctionDefinition {
	names := map[string]*ast.FunctionDefinition{}
	candidates := map[*ast.FunctionDefinition]bool{}
	for _, def := range unit.members {
		names[def.ID.Name] = def
		if isUnknownType(current[def]) {
			candidates[def] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for def := range candidates {
			if !ast.EveryResultCalls(def, func(name string) bool { return candidates[names[name]] }) {
				delete(candidates, def)
				changed = true
			}
		}
	}
	var out []*ast.FunctionDefinition
	for _, def := range unit.members {
		if candidates[def] {
			out = append(out, def)
		}
	}
	return out
}

// uncalledCycleDiagnostics reports cycles of inferred functions that nothing
// outside the cycle calls (§7.1.1). A public member of a library package may
// be called by its importers, so only the entry package (the one defining
// main) and private members are judged.
func (c *Checker) uncalledCycleDiagnostics(module *ast.Module, units []returnInferenceUnit) []Diagnostic {
	var diags []Diagnostic
	for _, unit := range units {
		if !unit.recursive {
			continue
		}
		members := map[ast.Statement]bool{}
		names := map[string]bool{}
		judged := true
		for _, def := range unit.members {
			members[def] = true
			names[def.ID.Name] = true
			judged = judged && (c.entryModule || def.IsPrivate)
		}
		if !judged || cycleCalledFromOutside(module, members, names) {
			continue
		}
		labels := make([]string, len(unit.members))
		for i, def := range unit.members {
			labels[i] = def.ID.Name
		}
		message := fmt.Sprintf("typechecker: recursive function %s is never called from outside itself, so its return type cannot be inferred; declare it (spec 7.1.1)", labels[0])
		if len(labels) > 1 {
			message = fmt.Sprintf("typechecker: mutually recursive functions %s are never called from outside their cycle, so their return types cannot be inferred; declare the return type of at least one (spec 7.1.1)", strings.Join(labels, ", "))
		}
		diags = append(diags, Diagnostic{
			Message: message,
			Node:    unit.members[0],
		})
	}
	return diags
}

// definesEntryMain reports a module with a program entry point: no other
// package imports it, so its public functions have no callers elsewhere.
func definesEntryMain(module *ast.Module) bool {
	if module == nil {
		return false
	}
	for _, stmt := range module.Body {
		if def, ok := stmt.(*ast.FunctionDefinition); ok && isEntryMain(def) {
			return true
		}
	}
	return false
}

func cycleCalledFromOutside(module *ast.Module, members map[ast.Statement]bool, names map[string]bool) bool {
	for _, stmt := range module.Body {
		if members[stmt] {
			continue
		}
		if def, ok := stmt.(*ast.FunctionDefinition); ok && def != nil {
			for name := range referencedNames(def.Body) {
				if names[name] {
					return true
				}
			}
			continue
		}
		for name := range referencedNames(stmt) {
			if names[name] {
				return true
			}
		}
	}
	return false
}
