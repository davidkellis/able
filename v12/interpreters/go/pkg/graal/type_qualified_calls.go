package graal

import (
	"sync"

	"able/interpreter-go/pkg/ast"
)

// Type.m(receiver, args...) for a method m whose first parameter is Self
// (§7.4.3). The call is lowered as receiver.m(args...) restricted to Type's
// method sets: free functions and interface methods do not participate, so a
// same-named function in scope is bypassed.

type typeQualifiedRewrite struct {
	call  *ast.FunctionCall
	owner string
}

var typeQualifiedCalls = struct {
	sync.Mutex
	byCall   map[*ast.FunctionCall]typeQualifiedRewrite
	byMember map[*ast.MemberAccessExpression]string
}{byCall: map[*ast.FunctionCall]typeQualifiedRewrite{}, byMember: map[*ast.MemberAccessExpression]string{}}

// typeQualifiedSelfCall returns the receiver-form rewrite of call when its
// callee names a type and that type has a Self method of that name and no
// static method of that name.
func (g *gen) typeQualifiedSelfCall(mem *ast.MemberAccessExpression, call *ast.FunctionCall) (*ast.FunctionCall, *ast.MemberAccessExpression, bool) {
	if mem == nil || call == nil || mem.Safe || len(call.Arguments) == 0 {
		return nil, nil, false
	}
	typeID, ok := mem.Object.(*ast.Identifier)
	name, okName := mem.Member.(*ast.Identifier)
	if !ok || !okName || typeID == nil || name == nil {
		return nil, nil, false
	}
	if b, bound := g.lookupBinding(typeID.Name); bound && b.typ.kind != kindDefinition {
		return nil, nil, false
	}
	owner := ""
	qualifies := g.typeQualifier(typeID.Name)
	for _, method := range methodTargetsNamed(name.Name) {
		if !qualifies(method) {
			continue
		}
		if method.static {
			return nil, nil, false
		}
		owner = targetBaseName(method.target)
	}
	if owner == "" {
		return nil, nil, false
	}
	typeQualifiedCalls.Lock()
	defer typeQualifiedCalls.Unlock()
	if rewrite, ok := typeQualifiedCalls.byCall[call]; ok {
		return rewrite.call, rewrite.call.Callee.(*ast.MemberAccessExpression), true
	}
	member := &ast.MemberAccessExpression{Object: call.Arguments[0], Member: name}
	rewritten := &ast.FunctionCall{Callee: member, Arguments: call.Arguments[1:], TypeArguments: call.TypeArguments}
	typeQualifiedCalls.byCall[call] = typeQualifiedRewrite{call: rewritten, owner: owner}
	typeQualifiedCalls.byMember[member] = owner
	return rewritten, member, true
}

// typeQualifier matches the methods of the type a name denotes, which an import
// may have renamed (`import shapes.{Widget::W}`).
func (g *gen) typeQualifier(name string) func(*methodTarget) bool {
	if kind := g.kernelConstructorKind(name); kind == kindArray || kind == kindChannel || kind == kindMutex {
		return func(method *methodTarget) bool { return method.kernelNativeKind() == kind }
	}
	if owner, copied := g.definitionFactoryTarget(name); copied {
		return func(method *methodTarget) bool { return method.hasGenericOwner(owner.structure, owner.union) }
	}
	if structure, union := factoryNominalOwner(ast.Ty(name), map[ast.TypeExpression]bool{}); structure != nil || union != nil {
		return func(method *methodTarget) bool { return method.hasGenericOwner(structure, union) }
	}
	if typ, err := g.typeOf(ast.Ty(name)); err == nil && typ.kind != kindVoid {
		return func(method *methodTarget) bool {
			_, matches := method.receiverBindings(typ)
			return matches
		}
	}
	return func(method *methodTarget) bool { return targetBaseName(method.target) == name }
}

// kernelNativeKind is the language type whose kernel methods m belongs to.
func (m *methodTarget) kernelNativeKind() kindTag {
	if !m.kernelNative {
		return kindVoid
	}
	_, _, leave := m.enter()
	defer leave()
	return declaredKernelKind(targetBaseName(m.target))
}

// typeQualifiedOwner reports the qualifying type of a rewritten call site.
func typeQualifiedOwner(site []ast.Node) string {
	for _, node := range site {
		member, ok := node.(*ast.MemberAccessExpression)
		if !ok {
			continue
		}
		typeQualifiedCalls.Lock()
		owner := typeQualifiedCalls.byMember[member]
		typeQualifiedCalls.Unlock()
		if owner != "" {
			return owner
		}
	}
	return ""
}

func targetBaseName(target ast.TypeExpression) string {
	switch t := target.(type) {
	case *ast.SimpleTypeExpression:
		if t != nil && t.Name != nil {
			return t.Name.Name
		}
	case *ast.GenericTypeExpression:
		if t != nil {
			return targetBaseName(t.Base)
		}
	}
	return ""
}
