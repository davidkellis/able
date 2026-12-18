package typechecker

import "able/interpreter-go/pkg/ast"

// Omitted return types of named local functions (spec §7.1.1): local
// functions of one block that call one another (or themselves) are inferred
// together, as package-level functions are, when the block's check reaches
// the first of them; the block environment then holds their types. A local
// function outside any cycle keeps the ordinary path: its body is checked
// where it is declared and its result published for the statements after.

type localReturnInference struct {
	block  []ast.Statement
	units  []returnInferenceUnit
	unitOf map[*ast.FunctionDefinition]int
	done   map[int]bool
}

// localReturnInferenceFor finds the recursive units among a block's local
// functions with omitted return types; nil when there are none.
func localReturnInferenceFor(block []ast.Statement) *localReturnInference {
	var candidates []*ast.FunctionDefinition
	for _, stmt := range block {
		def, ok := stmt.(*ast.FunctionDefinition)
		if ok && def != nil && def.ID != nil && def.ReturnType == nil && def.Body != nil && len(def.Body.Body) > 0 {
			candidates = append(candidates, def)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	inference := &localReturnInference{block: block, unitOf: map[*ast.FunctionDefinition]int{}, done: map[int]bool{}}
	for _, unit := range returnInferenceUnits(candidates) {
		if !unit.recursive {
			continue
		}
		for _, def := range unit.members {
			inference.unitOf[def] = len(inference.units)
		}
		inference.units = append(inference.units, unit)
	}
	if len(inference.units) == 0 {
		return nil
	}
	return inference
}

// inferLocalReturnsAt infers the unit of the local function stmt declares,
// the first time the block's check reaches one of its members.
func (c *Checker) inferLocalReturnsAt(env *Environment, inference *localReturnInference, stmt ast.Statement) []Diagnostic {
	if inference == nil {
		return nil
	}
	def, ok := stmt.(*ast.FunctionDefinition)
	if !ok {
		return nil
	}
	index, member := inference.unitOf[def]
	if !member || inference.done[index] {
		return nil
	}
	inference.done[index] = true
	unit := inference.units[index]

	spec := c.speculativeChecker()
	spec.bodyResults = map[*ast.FunctionDefinition]Type{}
	touched := make([]ast.Node, len(unit.members))
	for i, member := range unit.members {
		touched[i] = member
	}
	saved := saveCallAnnotations(touched...)
	defer saved.restore()
	specEnv := env.Extend()
	host := returnInferenceHost{
		result: func(def *ast.FunctionDefinition) Type {
			fnType, ok := localFunctionBinding(env, def)
			if !ok {
				return UnknownType{}
			}
			fnType.Return = UnknownType{}
			spec.pushFunctionGenericContext(def)
			defer spec.popFunctionGenericContext()
			delete(spec.bodyResults, def)
			spec.checkFunctionBodyWithSignature(nil, specEnv.Extend(), def, fnType)
			if result, ok := spec.bodyResults[def]; ok {
				return result
			}
			return UnknownType{}
		},
		publish: func(def *ast.FunctionDefinition, ret Type) {
			if fnType, ok := localFunctionBinding(env, def); ok {
				fnType.Return = ret
				env.Define(def.ID.Name, fnType)
			}
		},
		method:     func(*ast.FunctionDefinition) bool { return false },
		selections: func() CallableSelectionMap { return spec.callableSelections },
	}
	diags := c.inferUnitReturns(host, unit)
	// Local functions are private to their block: a cycle nothing else in
	// the block calls is always judged.
	for _, cycle := range recursiveCycles([]returnInferenceUnit{unit}, spec.callableSelections) {
		outside := func(members map[*ast.FunctionDefinition]bool, names map[string]bool) bool {
			return statementsMention(inference.block, members, names)
		}
		if diag := uncalledCycleDiagnostic(cycle, outside); diag != nil {
			diags = append(diags, *diag)
		}
	}
	return diags
}

// localFunctionBinding is the block binding a local function declares.
func localFunctionBinding(env *Environment, def *ast.FunctionDefinition) (FunctionType, bool) {
	typ, ok := env.Lookup(def.ID.Name)
	if !ok {
		return FunctionType{}, false
	}
	fnType, ok := typ.(FunctionType)
	return fnType, ok && fnType.Definition == def
}
