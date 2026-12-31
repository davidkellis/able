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

// returnInferenceHost computes a member's body result against the current
// provisional types and publishes a member's type to its callers.
type returnInferenceHost struct {
	result  func(def *ast.FunctionDefinition) Type
	publish func(def *ast.FunctionDefinition, ret Type)
	// method reports a member called with method syntax (`x.name(...)`).
	method func(def *ast.FunctionDefinition) bool
	// selections are the calls the speculative checks resolved.
	selections func() CallableSelectionMap
}

// inferModuleReturns publishes the inferred return type of every
// package-level function and every method (in a methods block or an impl)
// whose return type is omitted, and reports cycles that nothing outside them
// calls.
func (c *Checker) inferModuleReturns(env *Environment, module *ast.Module, fileDesignations map[string]*designationSet) []Diagnostic {
	c.inferredReturns = map[*ast.FunctionDefinition]struct{}{}
	c.returnTypes = LiteralTypeMap{}
	c.methodOwners = map[*ast.FunctionDefinition]ast.Statement{}
	candidates := c.returnInferenceCandidates(module)
	variables := c.packageVariables
	if len(candidates) == 0 && !variables.needTypesEarly(module) {
		return nil
	}
	units := packageInferenceUnits(variables, candidates)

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
	variables.uses = map[*ast.Identifier]bool{}
	defer func() { variables.uses = nil }()
	for _, decl := range variables.statements {
		if typ, ok := spec.annotatedPackageVariable(specEnv, decl); ok {
			for _, id := range variables.names[decl] {
				variables.publish(id, typ)
			}
		}
	}

	host := returnInferenceHost{
		result: func(def *ast.FunctionDefinition) Type {
			owner := c.methodOwners[def]
			if owner == nil {
				spec.designations = spec.topLevelDesignationsFor(fileDesignations, def)
				return spec.speculativeBodyResult(specEnv, def)
			}
			spec.designations = spec.topLevelDesignationsFor(fileDesignations, owner)
			return spec.speculativeMethodResult(specEnv, def, owner)
		},
		publish:    c.publishInferredReturn,
		method:     func(def *ast.FunctionDefinition) bool { return c.methodOwners[def] != nil },
		selections: func() CallableSelectionMap { return spec.callableSelections },
	}
	inferVariable := func(decl *ast.AssignmentExpression) bool {
		if inferenceBody(decl) == nil {
			if _, typed := decl.Left.(*ast.TypedPattern).Pattern.(*ast.Identifier); typed {
				return false
			}
		}
		spec.designations = spec.topLevelDesignationsFor(fileDesignations, decl)
		return spec.inferPackageVariable(specEnv, decl)
	}
	var diags []Diagnostic
	var functionUnits []returnInferenceUnit
	for _, unit := range units {
		var functions []*ast.FunctionDefinition
		var declarations []*ast.AssignmentExpression
		for _, node := range unit {
			switch node := node.(type) {
			case *ast.FunctionDefinition:
				functions = append(functions, node)
			case *ast.AssignmentExpression:
				declarations = append(declarations, node)
			}
		}
		parts := returnInferenceUnits(functions)
		functionUnits = append(functionUnits, parts...)
		// Members that only share a name settle within one pass each.
		var found []Diagnostic
		for pass := 0; pass <= len(declarations); pass++ {
			changed := false
			for _, decl := range declarations {
				changed = inferVariable(decl) || changed
			}
			if pass > 0 && !changed {
				break
			}
			found = nil
			for _, part := range parts {
				found = append(found, c.inferUnitReturns(host, part)...)
			}
		}
		diags = append(diags, found...)
	}
	diags = append(diags, spec.packageVariableCycles(units)...)
	return append(diags, c.uncalledCycleDiagnostics(module, functionUnits, spec.callableSelections)...)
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
	return append(out, c.methodReturnInferenceCandidates(module)...)
}

// returnInferenceUnits orders the candidates' strongly connected components
// of the call graph callee first (Tarjan's algorithm emits them that way).
// The graph links names, so a unit may join functions that only share a
// name; inferring them together still reaches the same types.
func returnInferenceUnits(candidates []*ast.FunctionDefinition) []returnInferenceUnit {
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
	var units []returnInferenceUnit
	for _, members := range stronglyConnected(candidates, edges) {
		units = append(units, returnInferenceUnit{members: members, recursive: len(members) > 1 || self[members[0]]})
	}
	return units
}

// stronglyConnected returns the strongly connected components of the graph,
// callee first (Tarjan's algorithm emits them that way), each in the order
// of nodes.
func stronglyConnected[N comparable](nodes []N, edges map[N][]N) [][]N {
	index := map[N]int{}
	low := map[N]int{}
	onStack := map[N]bool{}
	var stack []N
	var components [][]N
	next := 0
	var visit func(def N)
	visit = func(def N) {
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
		members := map[N]bool{}
		for {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[top] = false
			members[top] = true
			if top == def {
				break
			}
		}
		// Source order, for stable diagnostics.
		ordered := make([]N, 0, len(members))
		for _, node := range nodes {
			if members[node] {
				ordered = append(ordered, node)
			}
		}
		components = append(components, ordered)
	}
	for _, def := range nodes {
		if _, visited := index[def]; !visited {
			visit(def)
		}
	}
	return components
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

func (c *Checker) inferUnitReturns(host returnInferenceHost, unit returnInferenceUnit) []Diagnostic {
	current := map[*ast.FunctionDefinition]Type{}
	for _, def := range unit.members {
		current[def] = UnknownType{}
	}
	produced := map[*ast.FunctionDefinition]Type{} // with literals still untyped
	provisional := unit.recursive                  // publish a lone literal result as untyped
	pass := func() bool {
		grew := false
		for _, def := range unit.members {
			result := host.result(def)
			produced[def] = buildUnionType(dropAdoptedLiterals(produced[def], result), result)
			next := settleInferredReturn(produced[def])
			if !sameInferredReturn(current[def], next) {
				current[def] = next
				grew = true
				if provisional && untypedLiteralResult(produced[def]) {
					next = produced[def]
				}
				host.publish(def, next)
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
				host.publish(def, UnknownType{})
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
		if provisional {
			// Whatever is still an untyped literal takes its default type.
			provisional = false
			defaulted := false
			for _, def := range unit.members {
				if untypedLiteralResult(produced[def]) {
					host.publish(def, current[def])
					defaulted = true
				}
			}
			if defaulted {
				continue
			}
		}
		if voided {
			break
		}
		voided = true
		grew := false
		for _, def := range voidMembers(unit, current, host.method, host.selections()) {
			current[def] = StructType{StructName: "void"}
			produced[def] = current[def]
			host.publish(def, current[def])
			grew = true
		}
		if !grew {
			break
		}
	}
	c.markInferredReturns(unit)
	return nil
}

// untypedLiteralResult reports a result known only as an unsuffixed literal.
// Until every member's results are stable a call returning it adopts the other
// operand's type as the literal would: `base * power(base, n - 1)` is a u64.
func untypedLiteralResult(typ Type) bool {
	return isPendingIntegerLiteral(typ) && typ.(IntegerType).Suffix == "i32"
}

// dropAdoptedLiterals removes an earlier pass's untyped literals that have
// since adopted a sibling's type: `if n <= 1 { 1 } else { n * f(n - 1) }` is
// first i32 by default, then n's type (spec 6.1.1).
func dropAdoptedLiterals(earlier, result Type) Type {
	members, _ := flatUnionMembers(earlier, 0)
	latest, _ := flatUnionMembers(result, 0)
	kept := make([]Type, 0, len(members))
	for _, member := range members {
		adopted := false
		if isPendingIntegerLiteral(member) {
			for _, typ := range latest {
				if sameType(member, typ) {
					adopted = false // still produced as it was
					break
				}
				adopted = adopted || literalAssignableTo(member, typ)
			}
		}
		if !adopted {
			kept = append(kept, member)
		}
	}
	if len(kept) == len(members) {
		return earlier
	}
	return buildUnionType(kept...)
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
	if c.inferredReturns == nil {
		c.inferredReturns = map[*ast.FunctionDefinition]struct{}{}
	}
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

// InferredReturns exposes, for the last checked module, the inferred return
// types of generic functions and of methods, keyed by the function's name.
func (c *Checker) InferredReturns() LiteralTypeMap { return c.returnTypes }

// publishInferredReturn makes callers see def's return type.
func (c *Checker) publishInferredReturn(def *ast.FunctionDefinition, ret Type) {
	if len(sourceCallTypeParameters(c.functionDecls[def])) != 0 || c.methodOwners[def] != nil {
		c.returnTypes[def.ID] = LiteralType{File: c.nodeOrigins[def], Type: ret}
	}
	if owner := c.methodOwners[def]; owner != nil {
		c.publishMethodReturn(def, owner, ret)
		return
	}
	sig := c.functionDecls[def]
	sig.Return = ret
	c.functionDecls[def] = sig
	c.publishBindingReturn(def.ID.Name, def, ret)
}

// publishBindingReturn updates the package binding name when it is def (or
// one of its overloads is).
func (c *Checker) publishBindingReturn(name string, def *ast.FunctionDefinition, ret Type) {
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
// call to such a member: every path recurses into the cycle (§7.1.1). A
// function member is called as `name(...)`; a method member counts only
// where the speculative check resolved the call to it, since `x.next()`
// names every method called next (a method delegating to an unknown
// receiver is not void).
func voidMembers(unit returnInferenceUnit, current map[*ast.FunctionDefinition]Type, method func(*ast.FunctionDefinition) bool, selections CallableSelectionMap) []*ast.FunctionDefinition {
	candidates := map[*ast.FunctionDefinition]bool{}
	for _, def := range unit.members {
		if isUnknownType(current[def]) {
			candidates[def] = true
		}
	}
	calls := func(call *ast.FunctionCall) bool {
		if callee, ok := call.Callee.(*ast.Identifier); ok && callee != nil {
			for def := range candidates {
				if def.ID.Name == callee.Name && (method == nil || !method(def)) {
					return true
				}
			}
			return false
		}
		target := selections[call]
		return candidates[target] && method != nil && method(target)
	}
	for changed := true; changed; {
		changed = false
		for def := range candidates {
			if !ast.EveryResultCallMatches(def, calls) {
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

// recursiveCycles splits the units into the cycles their members' calls
// resolve to (selections from the final speculative checks): the name graph
// that formed the units may join functions that merely share a name.
func recursiveCycles(units []returnInferenceUnit, selections CallableSelectionMap) [][]*ast.FunctionDefinition {
	var cycles [][]*ast.FunctionDefinition
	for _, unit := range units {
		if !unit.recursive {
			continue
		}
		members := map[*ast.FunctionDefinition]bool{}
		for _, def := range unit.members {
			members[def] = true
		}
		edges := map[*ast.FunctionDefinition][]*ast.FunctionDefinition{}
		self := map[*ast.FunctionDefinition]bool{}
		for _, def := range unit.members {
			ast.Walk(def.Body, func(node ast.Node) bool {
				call, ok := node.(*ast.FunctionCall)
				if !ok || call == nil {
					return true
				}
				if callee := selections[call]; members[callee] {
					edges[def] = append(edges[def], callee)
					self[def] = self[def] || callee == def
				}
				return true
			})
		}
		for _, component := range stronglyConnected(unit.members, edges) {
			if len(component) > 1 || self[component[0]] {
				cycles = append(cycles, component)
			}
		}
	}
	return cycles
}

// uncalledCycleDiagnostic reports a cycle of inferred functions that nothing
// outside it calls (§7.1.1); calledFromOutside reports whether something
// outside the members mentions one of the given names.
func uncalledCycleDiagnostic(cycle []*ast.FunctionDefinition, calledFromOutside func(members map[*ast.FunctionDefinition]bool, names map[string]bool) bool) *Diagnostic {
	members := map[*ast.FunctionDefinition]bool{}
	names := map[string]bool{}
	labels := make([]string, len(cycle))
	for i, def := range cycle {
		members[def] = true
		names[def.ID.Name] = true
		labels[i] = def.ID.Name
	}
	if calledFromOutside(members, names) {
		return nil
	}
	message := fmt.Sprintf("typechecker: recursive function %s is never called from outside itself, so its return type cannot be inferred; declare it (spec 7.1.1)", labels[0])
	if len(labels) > 1 {
		message = fmt.Sprintf("typechecker: mutually recursive functions %s are never called from outside their cycle, so their return types cannot be inferred; declare the return type of at least one (spec 7.1.1)", strings.Join(labels, ", "))
	}
	return &Diagnostic{Message: message, Node: cycle[0]}
}

// uncalledCycleDiagnostics reports the module's cycles that nothing outside
// them calls. A public member of a library package may be called by its
// importers, so only the entry package (the one defining main) and private
// members are judged.
func (c *Checker) uncalledCycleDiagnostics(module *ast.Module, units []returnInferenceUnit, selections CallableSelectionMap) []Diagnostic {
	var diags []Diagnostic
	for _, cycle := range recursiveCycles(units, selections) {
		judged := true
		for _, def := range cycle {
			judged = judged && (c.entryModule || def.IsPrivate)
		}
		if !judged {
			continue
		}
		outside := func(members map[*ast.FunctionDefinition]bool, names map[string]bool) bool {
			return statementsMention(module.Body, members, names)
		}
		if diag := uncalledCycleDiagnostic(cycle, outside); diag != nil {
			diags = append(diags, *diag)
		}
	}
	return diags
}

// statementsMention reports whether a statement, other than the members'
// own definitions (directly or in a methods block or impl), mentions one of
// the names.
func statementsMention(stmts []ast.Statement, members map[*ast.FunctionDefinition]bool, names map[string]bool) bool {
	mentions := func(node ast.Node) bool {
		for name := range referencedNames(node) {
			if names[name] {
				return true
			}
		}
		return false
	}
	for _, stmt := range stmts {
		var defs []*ast.FunctionDefinition
		switch s := stmt.(type) {
		case *ast.FunctionDefinition:
			defs = []*ast.FunctionDefinition{s}
		case *ast.MethodsDefinition:
			defs = s.Definitions
		case *ast.ImplementationDefinition:
			defs = s.Definitions
		default:
			if mentions(stmt) {
				return true
			}
			continue
		}
		for _, def := range defs {
			if def != nil && !members[def] && def.Body != nil && mentions(def.Body) {
				return true
			}
		}
	}
	return false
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
