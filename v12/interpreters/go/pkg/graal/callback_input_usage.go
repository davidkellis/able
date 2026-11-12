package graal

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

type callbackInputVisit struct {
	fn        *ast.FunctionDefinition
	parameter int
	arguments string
}

type callbackInputProbe struct {
	visiting  map[callbackInputVisit]bool
	remaining int
	depth     int
}

type callbackInputConstraints struct {
	inputs          []valType
	found, conflict bool
}

func (c *callbackInputConstraints) add(inputs []valType) {
	if c.found && !sameCallbackInputTypes(c.inputs, inputs) {
		c.conflict = true
	}
	c.inputs, c.found = inputs, true
}

func sameCallbackInputTypes(left, right []valType) bool {
	if !sameParameterTypes(left, right) {
		return false
	}
	for i := range left {
		if dictionarySpecKey(left[i]) != dictionarySpecKey(right[i]) {
			return false
		}
	}
	return true
}

func (g *gen) callbackUsageInputs(fn *fnSig, index int, bound map[string]valType) ([]valType, bool) {
	if g.callbackInputs != nil && g.callbackInputs.depth != 0 {
		return g.callbackInputs.inputs(g, fn, index, bound)
	}
	probe := &callbackInputProbe{visiting: map[callbackInputVisit]bool{}, remaining: 128}
	return probe.inputs(g, fn, index, bound)
}

func (p *callbackInputProbe) enter(g *gen) func() {
	previous := g.callbackInputs
	g.callbackInputs = p
	p.depth++
	return func() { p.depth--; g.callbackInputs = previous }
}

func callbackInputKey(fn *fnSig, index int, bound map[string]valType) callbackInputVisit {
	names := make([]string, 0, len(bound))
	for name := range bound {
		names = append(names, name)
	}
	sort.Strings(names)
	var key strings.Builder
	for _, name := range names {
		fmt.Fprintf(&key, "%s:%s:%s;", name, typeKey(bound[name]), dictionarySpecKey(bound[name]))
	}
	return callbackInputVisit{fn.fn, index, key.String()}
}

func (p *callbackInputProbe) inputs(g *gen, fn *fnSig, index int, bound map[string]valType) ([]valType, bool) {
	defer p.enter(g)()
	if fn == nil || fn.fn == nil || index >= len(fn.fn.Params) || p.remaining == 0 {
		return nil, false
	}
	bound = copyEnv(bound)
	if !g.callbackForwardBounds(fn, bound) {
		return nil, false
	}
	if inputs, found := g.formalCallbackInputs(fn, index, bound); found {
		return inputs, true
	}
	key := callbackInputKey(fn, index, bound)
	if p.visiting[key] {
		return nil, false
	}
	p.remaining--
	p.visiting[key] = true
	defer delete(p.visiting, key)
	name, err := paramIdent(fn.fn.Params[index])
	if err != nil || fn.fn.Body == nil {
		return nil, false
	}
	defer enterFunctionTypes(fn)()
	context := g.inferenceContext(fn)
	context.subst = mergeSubst(fn.subst, bound)
	context.initScanState(fn.fn)
	for i, capture := range fn.captureNames {
		if i < len(fn.captureTypes) {
			context.bindings[capture] = binding{typ: fn.captureTypes[i]}
		}
	}
	for _, parameter := range fn.fn.Params {
		id, err := paramIdent(parameter)
		if err != nil {
			continue
		}
		typ, err := resolveTypeEnv(paramTypeExpr(parameter), context.structs, context.ifaces, context.subst)
		if err != nil {
			typ = valType{kind: kindNever}
		}
		context.bindings[id] = binding{typ: valueType(typ)}
	}
	var constraints callbackInputConstraints
	aliases, written := callbackInputAliases(fn.fn.Body.Body, name)
	ast.Walk(fn.fn.Body, func(node ast.Node) bool {
		if _, nested := node.(*ast.FunctionDefinition); nested {
			return false
		}
		if assignment, ok := node.(*ast.AssignmentExpression); ok {
			if id, ok := assignment.Right.(*ast.Identifier); ok && aliases[id.Name] {
				if inputs, found := context.callbackStoreInputs(assignment); found {
					constraints.add(inputs)
				}
			}
		}
		call, ok := node.(*ast.FunctionCall)
		if !ok {
			return true
		}
		if id, ok := call.Callee.(*ast.Identifier); ok && aliases[id.Name] && len(call.TypeArguments) == 0 {
			if inputs, found := callbackInvocationInputs(context, call.Arguments); found {
				constraints.add(inputs)
			}
		}
		for i, argument := range call.Arguments {
			if id, ok := argument.(*ast.Identifier); ok && aliases[id.Name] {
				if inputs, found := p.forwardedInputs(context, call, i); found {
					constraints.add(inputs)
				}
			}
		}
		return true
	})
	if written || constraints.conflict {
		return nil, false
	}
	if constraints.found {
		return constraints.inputs, true
	}
	return g.kernelCallbackParameterContext(fn, index)
}

func callbackInvocationInputs(g *gen, args []ast.Expression) ([]valType, bool) {
	inputs := make([]valType, len(args))
	for i, argument := range args {
		typ, err := g.inferHandleType(argument)
		if err != nil || typ.kind == kindNever {
			return nil, false
		}
		inputs[i] = typ
	}
	return inputs, true
}
