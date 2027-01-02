package typechecker

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// An implementation for a constructor may ask something of the elements
// (`impl Enumerable A for HashSet where A: Hash + Eq`). A function with a
// constructor parameter needs that for each `F X` whose methods it calls and
// each `F Y` that such a call gives (spec 7.1.6, "Bounds"). Its body notes
// these types; a call that fixes F checks them, also those of the functions
// that the body calls with its own parameters.

// constructorNeed is a type made with a constructor parameter that has to have
// an interface of the parameter's bounds.
type constructorNeed struct {
	subject Type
	iface   InterfaceType
	args    []Type
	node    ast.Node
}

// noteConstructorNeeds records the needs of def's body, whose bounds are in scope.
func (c *Checker) noteConstructorNeeds(def *ast.FunctionDefinition, params []GenericParamSpec) {
	if c.untyped == nil || c.tentative || c.untyped.trial || c.untyped.depth != 0 || def.Body == nil ||
		!slices.ContainsFunc(params, func(param GenericParamSpec) bool { return param.Places != 0 }) {
		return
	}
	var needs []constructorNeed
	seen := map[string]bool{}
	add := func(typ Type, method string, node ast.Node) {
		eachConstructorApplication(typ, func(parameter string, applied AppliedType) {
			if !c.typeParamInScope(parameter) {
				return
			}
			for _, bound := range c.typeParamConstraints(parameter) {
				iface, args, ok := resolveInterfaceDecl(boundForConstructorApplication(bound, applied.Arguments), nil)
				if _, declared := iface.Methods[method]; !ok || !declared || interfaceConstructorArity(iface) == 0 {
					continue
				}
				if key := formatType(applied) + ": " + iface.InterfaceName; !seen[key] {
					seen[key] = true
					needs = append(needs, constructorNeed{applied, iface, args, node})
				}
			}
		})
	}
	ast.Walk(def.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.FunctionCall)
		if !ok {
			return true
		}
		member, ok := call.Callee.(*ast.MemberAccessExpression)
		if !ok {
			return true
		}
		name, ok := member.Member.(*ast.Identifier)
		if !ok {
			return true
		}
		receiver, _ := c.infer.get(member.Object)
		result, _ := c.infer.get(call)
		// `Functor.fmap(x, f)` has the receiver as its first argument.
		if owner, ok := member.Object.(*ast.Identifier); ok && len(call.Arguments) != 0 {
			if decl, _ := lookupTypeNameIn(c.global, owner.Name); decl != nil {
				if _, _, qualified := resolveInterfaceDecl(decl, nil); qualified {
					receiver, _ = c.infer.get(call.Arguments[0])
				}
			}
		}
		add(receiver, name.Name, call)
		add(result, name.Name, call)
		return true
	})
	if len(needs) != 0 {
		c.untyped.constructorNeeds[def] = needs
	}
}

// eachConstructorApplication visits the applications of type parameters in typ.
func eachConstructorApplication(typ Type, visit func(string, AppliedType)) {
	all := func(types []Type) {
		for _, member := range types {
			eachConstructorApplication(member, visit)
		}
	}
	switch t := typ.(type) {
	case AppliedType:
		if parameter, ok := t.Base.(TypeParameterType); ok {
			visit(parameter.ParameterName, t)
		}
		all(t.Arguments)
	case ArrayType:
		eachConstructorApplication(t.Element, visit)
	case FutureType:
		eachConstructorApplication(t.Result, visit)
	case NullableType:
		eachConstructorApplication(t.Inner, visit)
	case UnionLiteralType:
		all(t.Members)
	case UnionType:
		all(t.arguments)
	case StructInstanceType:
		all(t.TypeArgs)
	case FunctionType:
		all(t.Params)
		eachConstructorApplication(t.Return, visit)
	}
}

// constructorFailure is the first need of the function called that the types
// of this call do not meet, reported at the call.
func (u *untypedFunctions) constructorFailure(g *genericCall) *Diagnostic {
	if !u.reachesNeeds(g.def, map[*ast.FunctionDefinition]bool{}) {
		return nil // almost every call
	}
	need, in := u.unmetNeed(g.caller, g.def, g.bound, map[string]bool{}, map[*ast.FunctionDefinition]int{})
	if need == nil {
		return nil
	}
	cause := fmt.Sprintf("%s: %s does not implement %s", ast.ExpressionLabel(g.call), formatType(need.subject), formatInterfaceApplication(need.iface, need.args))
	cause += g.caller.unmetImplementationNote(need.subject, AppliedType{Base: need.iface, Arguments: need.args})
	return &Diagnostic{
		Message: "typechecker: " + cause, Node: g.call, cause: cause,
		Notes: []DiagnosticNote{{Node: need.node, Path: u.generics[in].checker.nodeOrigins[need.node], Message: "needed here in " + defName(in)}},
	}
}

// constructorProvesBound reports a need that only its elements do not meet; a
// constructor without the interface is an error of its own.
func (c *Checker) constructorProvesBound(need constructorNeed) bool {
	places := interfaceConstructorArity(need.iface)
	constructor, _, ok := c.divideConstructor(need.subject, places)
	if !ok {
		return false
	}
	args := slices.Clone(need.args)
	for i := range places {
		args[len(args)-1-i] = UnknownType{}
	}
	proven, _ := c.typeProvesBound(openApplication(constructor, places), need.iface, args)
	return proven
}

// reachesNeeds reports whether def or a generic function that it calls has needs.
func (u *untypedFunctions) reachesNeeds(def *ast.FunctionDefinition, seen map[*ast.FunctionDefinition]bool) bool {
	if len(u.constructorNeeds) == 0 || seen[def] {
		return false
	}
	seen[def] = true
	if len(u.constructorNeeds[def]) != 0 {
		return true
	}
	if open := u.openCallers[def]; open != nil {
		for _, called := range open.calls {
			if u.reachesNeeds(called, seen) {
				return true
			}
		}
	}
	return false
}

// maxNeedInstances limits how often a function that calls itself with ever
// larger types is followed.
const maxNeedInstances = 8

func (u *untypedFunctions) unmetNeed(c *Checker, def *ast.FunctionDefinition, bound map[string]Type, seen map[string]bool, instances map[*ast.FunctionDefinition]int) (*constructorNeed, *ast.FunctionDefinition) {
	key := fmt.Sprintf("%p %s", def, formatBound(bound))
	if seen[key] || instances[def] == maxNeedInstances {
		return nil, nil
	}
	seen[key] = true
	instances[def]++
	defer func() { instances[def]-- }()
	for _, need := range u.constructorNeeds[def] {
		need.subject = substituteType(need.subject, bound)
		need.args = substituteTypes(need.args, bound)
		if c.mentionsOpenType(need.subject) || typeMentionsUnknown(need.subject) {
			continue
		}
		if ok, _ := c.typeProvesBound(need.subject, need.iface, need.args); !ok && c.constructorProvesBound(need) {
			return &need, def
		}
	}
	open := u.openCallers[def]
	if open == nil {
		return nil, nil
	}
	calls := slices.SortedFunc(maps.Keys(open.bindings), func(a, b ast.Node) int {
		first, second := a.Span().Start, b.Span().Start
		return cmp.Or(cmp.Compare(first.Line, second.Line), cmp.Compare(first.Column, second.Column))
	})
	for _, call := range calls {
		inner := make(map[string]Type, len(open.bindings[call]))
		for name, typ := range open.bindings[call] {
			inner[name] = substituteType(typ, bound)
		}
		if need, in := u.unmetNeed(c, open.calls[call], inner, seen, instances); need != nil {
			return need, in
		}
	}
	return nil, nil
}
