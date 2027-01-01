package typechecker

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// severalSelections begins the reason why a `using` clause that names two
// implementations for one requirement is refused.
const severalSelections = "`using` is ambiguous here: "

type callUsingSelection struct {
	name *ast.Identifier
	impl *ImplementationSpec
}

type callUsingProof struct {
	subject Type
	iface   string
	chosen  int // -1 denotes the ordinary proof for this obligation.
}

type callUsingContext struct {
	selections []callUsingSelection
	excluded   []byte
	proofs     []callUsingProof
}

func (c *Checker) checkCallObligations(env *Environment, call *ast.FunctionCall, fn FunctionType, argTypes []Type) []Diagnostic {
	if len(fn.Obligations) != 0 {
		c.noteGenericLiteralCall(fn.Definition, fn.Obligations)
	}
	if call == nil || len(call.Using) == 0 {
		c.obligations = append(c.obligations, c.stampDesignations(fn.Obligations)...)
		diags := c.unprovenParameterBounds(fn.Obligations)
		if member, ok := call.Callee.(*ast.MemberAccessExpression); ok && len(diags) != 0 {
			if name, ok := member.Member.(*ast.Identifier); ok {
				receiver, _ := c.infer.get(member.Object)
				diags[0].Message += c.shallowCopyNote(receiver, name.Name)
			}
		}
		return diags
	}
	if c.deferCallUsing(env, call, fn, argTypes) {
		return nil
	}
	ctx := &callUsingContext{excluded: make([]byte, len(call.Using))}
	var diags []Diagnostic
	for _, name := range call.Using {
		impl := lookupUsingImplementation(env, name.Name)
		if impl == nil {
			diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: %s does not name a visible implementation", name.Name), Node: name})
			continue
		}
		ctx.selections = append(ctx.selections, callUsingSelection{name: name, impl: impl})
	}
	if len(diags) != 0 {
		return diags
	}
	c.noteCallSelections(call, ctx.selections)
	if c.partialCallOpen(call, fn.Obligations) {
		return nil
	}
	previous, cache, stack := c.callUsing, c.constraintProofs, c.constraintProofStack
	c.callUsing, c.constraintProofs, c.constraintProofStack = ctx, nil, nil
	defer func() {
		c.callUsing, c.constraintProofs, c.constraintProofStack = previous, cache, stack
	}()
	if diags := c.evaluateObligations(fn.Obligations); len(diags) != 0 {
		return diags
	}
	if diags := c.proveCallItself(call, fn, argTypes); len(diags) != 0 {
		return diags
	}
	diags = ctx.validateProofs(call)
	if open, carries := c.openPlaceholderArguments(call, fn.Params); open && len(diags) != 0 {
		for i := range diags {
			if carries {
				diags[i].Message += ": the type of `@` is not known here; write a lambda whose parameter has a type, like `{ x: Cat => announce(x) using Loud }`"
			}
		}
		if c.openUsing == nil {
			c.openUsing = map[ast.Expression][]Diagnostic{}
		}
		c.openUsing[call] = diags
		return nil
	}
	return diags
}

// partialCallOpen reports a partial application whose placeholders leave the
// subject of a bound unknown (`best(@1, @2) using ByY`). The bounds are checked
// with the lambda's body, once its parameters have types.
func (c *Checker) partialCallOpen(call *ast.FunctionCall, obligations []ConstraintObligation) bool {
	partial := false
	for _, arg := range call.Arguments {
		placeholder, ok := arg.(*ast.PlaceholderExpression)
		partial = partial || ok && c.placeholderArguments[placeholder] && c.placeholderTypes[placeholder] == nil
	}
	return partial && slices.ContainsFunc(obligations, func(ob ConstraintObligation) bool { return !c.closedType(ob.Subject) })
}

func lookupUsingImplementation(env *Environment, name string) *ImplementationSpec {
	if value, ok := env.Lookup(name); ok {
		if namespace, ok := value.(ImplementationNamespaceType); ok {
			return namespace.Impl
		}
		return nil
	}
	qualifier, rest, qualified := strings.Cut(name, ".")
	if !qualified {
		return nil
	}
	value, _ := env.Lookup(qualifier)
	for {
		pkg, ok := value.(PackageType)
		if !ok {
			return nil
		}
		member, tail, nested := strings.Cut(rest, ".")
		value = pkg.Symbols[member]
		if !nested {
			namespace, _ := value.(ImplementationNamespaceType)
			return namespace.Impl
		}
		rest = tail
	}
}

func (ctx *callUsingContext) validateProofs(call *ast.FunctionCall) []Diagnostic {
	used := make([]bool, len(ctx.selections))
	type hashPair struct {
		subject  Type
		needed   uint8
		selected uint8
	}
	const (
		eq = 1 << iota
		hash
	)
	keys := make(map[string]*hashPair)
	var ordered []*hashPair
	for _, proof := range ctx.proofs {
		if proof.chosen >= 0 {
			used[proof.chosen] = true
		}
		var bit uint8
		switch proof.iface {
		case "Eq":
			bit = eq
		case "Hash":
			bit = hash
		default:
			continue
		}
		key := formatType(unwrapPatternCoverageAlias(proof.subject))
		pair := keys[key]
		if pair == nil {
			pair = &hashPair{subject: proof.subject}
			keys[key] = pair
			ordered = append(ordered, pair)
		}
		pair.needed |= bit
		if proof.chosen >= 0 {
			pair.selected |= bit
		}
	}
	var diags []Diagnostic
	for index, selection := range ctx.selections {
		if !used[index] {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: %s (%s for %s) is not used by this call", selection.name.Name, selection.impl.InterfaceName, formatType(selection.impl.Target)),
				Node:    selection.name,
			})
		}
	}
	for _, pair := range ordered {
		if pair.needed == eq|hash && pair.selected != 0 && pair.selected != eq|hash {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: using must select both Eq and Hash for %s", formatType(pair.subject)),
				Node:    call,
			})
		}
	}
	return diags
}

func (c *Checker) selectedCallImplementation(subject Type, iface InterfaceType, args []Type) (bool, bool, string) {
	ctx := c.callUsing
	if ctx == nil {
		return false, false, ""
	}
	chosen := -1
	var constraints []ConstraintObligation
	for index, selection := range ctx.selections {
		if ctx.excluded[index] != 0 {
			continue
		}
		spec := selection.impl
		bindings, _, ok := c.matchImplementationTarget(subject, spec.Target, spec.TypeParams)
		if !ok {
			continue
		}
		if bindings == nil {
			bindings = map[string]Type{}
		}
		bindings["Self"] = subject
		actualArgs := substituteTypes(spec.InterfaceArgs, bindings)
		direct := spec.InterfaceName == iface.InterfaceName && interfaceArgsEquivalent(actualArgs, args)
		if !direct && !baseInterfacesInclude(spec.Interface, actualArgs, subject, iface, args, 0) {
			continue
		}
		if chosen >= 0 {
			return true, false, fmt.Sprintf("%s%s and %s both implement %s for %s; name one of them after `using`", severalSelections, ctx.selections[chosen].name.Name, selection.name.Name, iface.InterfaceName, typeName(subject))
		}
		chosen = index
		constraints = substituteObligations(populateObligationSubjects(spec.Obligations, subject), bindings)
	}
	if chosen < 0 {
		return false, false, ""
	}
	c.anchorCurrentConstraintProof()
	ctx.excluded[chosen] = 1
	ok, detail, missing := c.obligationSetSatisfied(constraints)
	ctx.excluded[chosen] = 0
	if !ok {
		if detail == "" {
			detail = fmt.Sprintf("%s does not implement %s", formatType(missing.Subject), formatType(missing.Constraint))
		}
		return true, false, fmt.Sprintf("%s selected by using requires %s", ctx.selections[chosen].name.Name, detail)
	}
	ctx.proofs = append(ctx.proofs, callUsingProof{subject: subject, iface: iface.InterfaceName, chosen: chosen})
	return true, true, ""
}

// openPlaceholderArguments reports a call checked with placeholders of unknown
// type, and whether one of them goes to a parameter of interface type, which
// may take one of the call's listed implementations.
func (c *Checker) openPlaceholderArguments(call *ast.FunctionCall, params []Type) (open, carries bool) {
	for i, arg := range call.Arguments {
		placeholder, ok := arg.(*ast.PlaceholderExpression)
		if !ok || !c.placeholderArguments[placeholder] || c.placeholderTypes[placeholder] != nil {
			continue
		}
		open = true
		if i < len(params) {
			_, _, isInterface := interfaceFromType(params[i])
			carries = carries || isInterface
		}
	}
	return open, carries
}

// unusedOpenUsing reports the implementations listed at partial applications
// whose argument types no context has given.
func (c *Checker) unusedOpenUsing(module *ast.Module) []Diagnostic {
	if len(c.openUsing) == 0 {
		return nil
	}
	var diags []Diagnostic
	ast.Walk(module, func(node ast.Node) bool {
		if call, ok := node.(*ast.FunctionCall); ok {
			diags = append(diags, c.openUsing[call]...)
		}
		return true
	})
	return diags
}
