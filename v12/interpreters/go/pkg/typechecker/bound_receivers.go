package typechecker

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/shadow"
)

// BoundReceiver tells a compiler that specializes generic bodies where a
// member of a value typed by a type parameter comes from. Only the
// parameter's bounds supply it, whatever else the concrete type has (§9.4).
type BoundReceiver struct {
	File string // where the member is written
	// Interfaces names the interfaces that declare the method; it is empty
	// when a function in scope supplies it.
	Interfaces []string
}

// BoundReceiverMap is keyed by the member's identifier.
type BoundReceiverMap map[ast.Node]BoundReceiver

// BoundReceivers exposes the facts of the last checked module.
func (c *Checker) BoundReceivers() BoundReceiverMap { return c.boundReceivers }

// noteBoundReceiver records what supplies a member: interfaces, or a function
// in scope when the list is empty. A nil list means it is not known.
func (c *Checker) noteBoundReceiver(expr *ast.MemberAccessExpression, parameter string, interfaces []string) {
	// Default bodies see Self through their own interface.
	if parameter == "Self" || c.boundReceivers == nil || interfaces == nil {
		return
	}
	names := make([]string, len(interfaces))
	for i, name := range interfaces {
		names[i] = shadow.SourceName(name)
	}
	c.boundReceivers[expr.Member] = BoundReceiver{File: c.nodeOrigins[expr.Member], Interfaces: names}
}

// boundMethodOwners lists the interfaces among and under bounds that declare
// the method. An interface that declares it again replaces its bases.
func (c *Checker) boundMethodOwners(bounds []Type, method string) []InterfaceType {
	var owners []InterfaceType
	seen := map[string]bool{}
	var visit func(InterfaceType)
	visit = func(iface InterfaceType) {
		if _, ok := iface.Methods[method]; !ok || seen[iface.InterfaceName] {
			return
		}
		seen[iface.InterfaceName] = true
		inherited := false
		if !iface.ownMethods[method] {
			for _, base := range iface.Bases {
				if decl, _, ok := resolveInterfaceDecl(base, nil); ok {
					_, declares := decl.Methods[method]
					inherited = inherited || declares
					visit(decl)
				}
			}
		}
		if !inherited {
			owners = append(owners, iface)
		}
	}
	for _, bound := range bounds {
		if res := c.resolveConstraintInterfaceType(bound); res.err == "" {
			visit(res.iface)
		}
	}
	return slices.DeleteFunc(slices.Clone(owners), func(owner InterfaceType) bool {
		return slices.ContainsFunc(owners, func(other InterfaceType) bool {
			return other.InterfaceName != owner.InterfaceName && interfaceHasBase(other, owner.InterfaceName, 0)
		})
	})
}

func interfaceHasBase(iface InterfaceType, name string, depth int) bool {
	if depth > maxParameterProofDepth {
		return false
	}
	for _, base := range iface.Bases {
		if decl, _, ok := resolveInterfaceDecl(base, nil); ok && (decl.InterfaceName == name || interfaceHasBase(decl, name, depth+1)) {
			return true
		}
	}
	return false
}

// ambiguousBoundMethod reports a method that several bounds of a type
// parameter declare. Only the qualified form chooses one (§10.3.3).
func (c *Checker) ambiguousBoundMethod(expr *ast.MemberAccessExpression, parameter, method string, owners []InterfaceType) (Diagnostic, bool) {
	owners = slices.DeleteFunc(slices.Clone(owners), func(owner InterfaceType) bool { return c.interfaceStaticMethod(owner, method) })
	if len(owners) < 2 {
		return Diagnostic{}, false
	}
	receiver := "value"
	if id, ok := expr.Object.(*ast.Identifier); ok && id != nil {
		receiver = id.Name
	}
	if len(owners[0].Methods[method].Params) > 1 {
		receiver += ", ..."
	}
	var names, calls []string
	for _, owner := range owners {
		names = append(names, owner.InterfaceName)
		calls = append(calls, fmt.Sprintf("`%s.%s(%s)`", owner.InterfaceName, method, receiver))
	}
	return Diagnostic{
		Message: fmt.Sprintf("typechecker: ambiguous method '%s' on type parameter %s: %s declare it; write %s (spec 10.3.3)",
			method, parameter, strings.Join(names, " and "), strings.Join(calls, " or ")),
		Node: expr,
	}, true
}

// ambiguousInterfaceMethod is ambiguousBoundMethod for an interface value.
func (c *Checker) ambiguousInterfaceMethod(expr *ast.MemberAccessExpression, iface InterfaceType, method string) (Diagnostic, bool) {
	if len(iface.Bases) < 2 {
		return Diagnostic{}, false
	}
	diag, ambiguous := c.ambiguousBoundMethod(expr, "", method, c.boundMethodOwners([]Type{iface}, method))
	diag.Message = strings.Replace(diag.Message, "on type parameter :", fmt.Sprintf("on %s:", iface.InterfaceName), 1)
	return diag, ambiguous
}

// selectedMethodOwners names the interface that declares the method of the
// implementation lookup chose last, such as a blanket one the bounds prove.
func (c *Checker) selectedMethodOwners(method string) []string {
	impl := c.lastMethodSelection.Implementation
	if impl == nil || impl.InterfaceName == nil {
		return nil
	}
	iface := c.interfaceFromName(impl.InterfaceName.Name)
	if iface.err != "" {
		return nil
	}
	return interfaceNames(c.boundMethodOwners([]Type{iface.iface}, method))
}

func interfaceNames(ifaces []InterfaceType) []string {
	if len(ifaces) == 0 {
		return nil // unknown, unlike the empty list of a function in scope
	}
	names := make([]string, len(ifaces))
	for i, iface := range ifaces {
		names[i] = iface.InterfaceName
	}
	return names
}
