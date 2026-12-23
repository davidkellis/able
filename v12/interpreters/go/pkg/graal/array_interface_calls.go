package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

// Graal stores arrays natively and withholds the kernel's Array PartialEq,
// Eq and Hash implementations (withholdKernelArrayEquality). A call through
// those interfaces on an array, such as a derived body makes for an array
// field (`Eq.eq(self.items, other.items)`), lowers to the native array
// equality or to the package's array hash helper, which compute what the
// kernel implementations do (spec 14.1.5). Unions, `?T` and `!T` have no
// implementation to call either: `==` compares them member by member.
func (g *gen) nativeArrayInterfaceCall(expr ast.Expression) (ast.Expression, error) {
	call, ok := expr.(*ast.FunctionCall)
	if !ok || len(call.Arguments) == 0 || len(call.Arguments) > 2 || len(call.TypeArguments) != 0 {
		return nil, nil
	}
	if planned, ok := g.arrayInterfaceCalls[call]; ok {
		return planned, nil
	}
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return nil, nil
	}
	method, ok := member.Member.(*ast.Identifier)
	if !ok || method.Name != "eq" && method.Name != "ne" && method.Name != "hash" {
		return nil, nil
	}
	if len(call.Arguments) == 1 {
		if operator := equalityOperators[method.Name]; operator != "" {
			return g.structuralEqualityMethod(call, member, operator)
		}
		return g.nativeArrayHashMethod(call, member, method.Name)
	}
	iface, found, err := g.qualifiedInterfaceNamespace(member.Object)
	if !found || err != nil || iface == nil || iface.home == nil || iface.home.full != kernelPackage {
		return nil, nil
	}
	var rewritten ast.Expression
	switch {
	case equalityOperators[method.Name] != "" && (iface.name == "PartialEq" || iface.name == "Eq"):
		rewritten = ast.NewBinaryExpression(equalityOperators[method.Name], call.Arguments[0], call.Arguments[1])
	case method.Name == "hash" && iface.name == "Hash" && g.packageHasArrayHash():
		rewritten = ast.NewFunctionCall(ast.ID(arrayHashHelperName), call.Arguments, nil, false)
	default:
		return nil, nil
	}
	receiver, err := g.inferHandleType(call.Arguments[0])
	if err != nil || receiver.kind != kindArray && (method.Name == "hash" || !g.structuralEquality(member.Object, receiver, method.Name)) {
		return nil, nil
	}
	return g.planInterfaceCall(call, rewritten), nil
}

var equalityOperators = map[string]string{"eq": "==", "ne": "!="}

func (g *gen) planInterfaceCall(call *ast.FunctionCall, rewritten ast.Expression) ast.Expression {
	ast.SetSpan(rewritten, call.Span())
	if g.arrayInterfaceCalls == nil {
		g.arrayInterfaceCalls = map[*ast.FunctionCall]ast.Expression{}
	}
	g.arrayInterfaceCalls[call] = rewritten
	return rewritten
}

// structuralEqualityMethod lowers `a.eq(b)`, which code bounded by Eq writes,
// for a T whose equality is structural.
func (g *gen) structuralEqualityMethod(call *ast.FunctionCall, member *ast.MemberAccessExpression, operator string) (ast.Expression, error) {
	if _, found, err := g.qualifiedInterfaceNamespace(member.Object); found || err != nil {
		return nil, nil
	}
	if _, found, err := g.namedImplementationNamespace(member.Object); found || err != nil {
		return nil, nil
	}
	receiver, err := g.inferHandleType(member.Object)
	name := member.Member.(*ast.Identifier).Name
	if err != nil || !g.structuralEquality(member, receiver, name) {
		return nil, nil
	}
	if candidate, _, _ := g.memberCallable(receiver, name, call.Arguments, nil, member); candidate != nil {
		return nil, nil // an inherent method or a function of that name
	}
	return g.planInterfaceCall(call, ast.NewBinaryExpression(operator, member.Object, call.Arguments[0])), nil
}

// structuralEquality reports a union or array value for which no
// implementation, unnamed or designated, supplies the method.
func (g *gen) structuralEquality(site ast.Node, value valType, method string) bool {
	if value.kind != kindArray && !comparisonOutcome(value) {
		return false
	}
	methods, err := methodsNamed(g.designatedValue(site, value), method, g.structs, g.ifaces)
	return err == nil && len(methods) == 0
}

// nativeArrayHashMethod lowers `items.hash(hasher)` on an array, as generic
// code bounded by Hash makes for `T = Array X`.
func (g *gen) nativeArrayHashMethod(call *ast.FunctionCall, member *ast.MemberAccessExpression, method string) (ast.Expression, error) {
	if method != "hash" || !g.packageHasArrayHash() {
		return nil, nil
	}
	if _, found, err := g.qualifiedInterfaceNamespace(member.Object); found || err != nil {
		return nil, nil
	}
	receiver, err := g.inferHandleType(member.Object)
	if err != nil || receiver.kind != kindArray {
		return nil, nil
	}
	rewritten := ast.NewFunctionCall(ast.ID(arrayHashHelperName), []ast.Expression{member.Object, call.Arguments[0]}, nil, false)
	return g.planInterfaceCall(call, rewritten), nil
}

func (g *gen) packageHasArrayHash() bool {
	return g.generics[arrayHashHelperName] != nil || g.fns[arrayHashHelperName] != nil
}

const arrayHashHelperName = "__able_array_hash"

// The kernel's `impl Hash for Array T` body.
const arrayHashHelperSource = `private fn __able_array_hash<T>(items: Array T, hasher: Hasher) -> void where T: Hash {
  count := items.len()
  hasher.write_i32(count)
  idx := 0
  while idx < count {
    items.read_slot(idx).hash(hasher)
    idx += 1
  }
}
`

// supplyArrayHashHelper adds the array hash helper to a package that names
// Hash (a derive, a bound or a qualified call) or calls a hash method.
func supplyArrayHashHelper(full string, module *ast.Module, kernelLoaded bool) error {
	if full == kernelPackage || !kernelLoaded || module == nil || !moduleNamesHash(module) {
		return nil
	}
	p, err := parser.NewModuleParser()
	if err != nil {
		return err
	}
	defer p.Close()
	helper, err := p.ParseModule([]byte(arrayHashHelperSource))
	if err != nil {
		return err
	}
	module.Body = append(module.Body, helper.Body...)
	return nil
}

func moduleNamesHash(module *ast.Module) bool {
	found := false
	ast.Walk(module, func(node ast.Node) bool {
		if found {
			return false // Walk still visits siblings; keep the first match.
		}
		switch n := node.(type) {
		case *ast.ImplementationDefinition:
			found = n.Derived && n.InterfaceName != nil && n.InterfaceName.Name == "Hash"
		case *ast.Identifier:
			found = n.Name == "Hash"
		case *ast.MemberAccessExpression:
			member, named := n.Member.(*ast.Identifier)
			found = named && member.Name == "hash"
		}
		return !found
	})
	return found
}
