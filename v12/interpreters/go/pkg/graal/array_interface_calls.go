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
// kernel implementations do (spec 14.1.5).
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
	if !ok || method.Name != "eq" && method.Name != "hash" {
		return nil, nil
	}
	if len(call.Arguments) == 1 {
		return g.nativeArrayHashMethod(call, member, method.Name)
	}
	iface, found, err := g.qualifiedInterfaceNamespace(member.Object)
	if !found || err != nil || iface == nil || iface.home == nil || iface.home.full != kernelPackage {
		return nil, nil
	}
	var rewritten ast.Expression
	switch {
	case method.Name == "eq" && (iface.name == "PartialEq" || iface.name == "Eq"):
		rewritten = ast.NewBinaryExpression("==", call.Arguments[0], call.Arguments[1])
	case method.Name == "hash" && iface.name == "Hash" && g.packageHasArrayHash():
		rewritten = ast.NewFunctionCall(ast.ID(arrayHashHelperName), call.Arguments, nil, false)
	default:
		return nil, nil
	}
	receiver, err := g.inferHandleType(call.Arguments[0])
	if err != nil || receiver.kind != kindArray {
		return nil, nil
	}
	ast.SetSpan(rewritten, call.Span())
	if g.arrayInterfaceCalls == nil {
		g.arrayInterfaceCalls = map[*ast.FunctionCall]ast.Expression{}
	}
	g.arrayInterfaceCalls[call] = rewritten
	return rewritten, nil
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
	ast.SetSpan(rewritten, call.Span())
	if g.arrayInterfaceCalls == nil {
		g.arrayInterfaceCalls = map[*ast.FunctionCall]ast.Expression{}
	}
	g.arrayInterfaceCalls[call] = rewritten
	return rewritten, nil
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
