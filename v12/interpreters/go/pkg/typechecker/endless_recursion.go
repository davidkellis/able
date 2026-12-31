package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/recursion"
)

// endlessRecursion reports the functions that call themselves on every path,
// directly or through others of the package (spec 7.4.5).
func (c *Checker) endlessRecursion(module *ast.Module) []Diagnostic {
	var diags []Diagnostic
	members := map[*ast.FunctionDefinition]bool{} // of implementations
	for _, stmt := range module.Body {
		if impl, ok := stmt.(*ast.ImplementationDefinition); ok {
			for _, def := range impl.Definitions {
				members[def] = true
			}
		}
	}
	target := func(call *ast.FunctionCall) *ast.FunctionDefinition {
		if def := c.knownCallTarget(call); def == nil || !members[def] || !c.openReceiver(call) {
			return def
		}
		return nil
	}
	written := func(node ast.Node) *ast.FunctionCall { return c.pipeCalls[node] }
	for _, endless := range recursion.Find(recursion.Functions(module), target, written) {
		diags = append(diags, Diagnostic{Node: endless.Call, Message: "typechecker: " + endless.Message(c.qualifiedMethodCall(endless.Call))})
	}
	return diags
}

// knownCallTarget is the function a call runs, if the call supplies all its
// arguments and no interface value, bound or function value decides.
func (c *Checker) knownCallTarget(call *ast.FunctionCall) *ast.FunctionDefinition {
	target := c.callableSelections[call]
	if target == nil {
		target = c.interfaceCallTarget(call)
	}
	if target == nil {
		return nil
	}
	if result, ok := c.infer.get(call); ok && len(call.Arguments) < len(target.Params) {
		if _, function := result.(FunctionType); function && !returnsFunction(target) {
			return nil // a partial application
		}
	}
	return target
}

// interfaceCallTarget is the method that `Interface.name(value)` runs for a
// value of a type of its own.
func (c *Checker) interfaceCallTarget(call *ast.FunctionCall) *ast.FunctionDefinition {
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || len(call.Arguments) == 0 {
		return nil
	}
	owner, ok := member.Object.(*ast.Identifier)
	name, named := member.Member.(*ast.Identifier)
	if !ok || !named {
		return nil
	}
	declared, _ := c.moduleEnv.Lookup(owner.Name)
	iface, ok := declared.(InterfaceType)
	receiver, known := c.infer.get(call.Arguments[0])
	if !ok || !known {
		return nil
	}
	if _, _, open := interfaceApplication(receiver); open {
		return nil
	}
	if _, open := receiver.(TypeParameterType); open {
		return nil
	}
	saved := c.lastMethodSelection
	defer func() { c.lastMethodSelection = saved }()
	if _, _, found, _ := c.lookupMethodInImplementations(receiver, name.Name, true); !found {
		return nil
	}
	spec := c.lastMethodSelection.spec
	if spec == nil || spec.Definition == nil || spec.InterfaceName != iface.InterfaceName {
		return nil
	}
	for _, def := range spec.Definition.Definitions {
		if def != nil && def.ID != nil && def.ID.Name == name.Name {
			return def
		}
	}
	return nil
}

func returnsFunction(def *ast.FunctionDefinition) bool {
	_, ok := def.ReturnType.(*ast.FunctionTypeExpression)
	return ok || def.ReturnType == nil
}

// openReceiver reports a method call whose implementation is known only when it
// runs, or where the caller's type parameter is.
func (c *Checker) openReceiver(call *ast.FunctionCall) bool {
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return false
	}
	receiver, _ := c.infer.get(member.Object)
	switch receiver.(type) {
	case InterfaceType, TypeParameterType:
		return true
	}
	name, _, applied := interfaceApplication(receiver)
	return applied && name != ""
}

// noteHiddenMethod keeps the owner of the method that a function in scope is
// nearer than.
func (c *Checker) noteHiddenMethod(expr *ast.MemberAccessExpression, object Type, selection MethodSelection, selected bool) {
	owner := ""
	switch {
	case !selected:
		if parameter, ok := object.(TypeParameterType); ok {
			if known := c.boundReceivers[expr.Member].Interfaces; len(known) == 1 && parameter.ParameterName != "" {
				owner = known[0]
			}
		} else if name, _, ok := interfaceApplication(object); ok {
			owner = name
		}
	case selection.Kind == MethodSelectionMethodSet:
		owner = nominalBaseName(selection.Target)
	case selection.spec != nil:
		owner = selection.spec.InterfaceName
	}
	if owner == "" {
		return
	}
	if c.hiddenMethods == nil {
		c.hiddenMethods = map[*ast.MemberAccessExpression]string{}
	}
	c.hiddenMethods[expr] = owner
}

// qualifiedMethodCall writes the call of the method that `value.name(...)`
// would mean without the nearer function, or "".
func (c *Checker) qualifiedMethodCall(call *ast.FunctionCall) string {
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || c.hiddenMethods[member] == "" {
		return ""
	}
	name, ok := member.Member.(*ast.Identifier)
	if !ok {
		return ""
	}
	arguments := []string{argumentLabel(member.Object)}
	for _, argument := range call.Arguments {
		arguments = append(arguments, argumentLabel(argument))
	}
	return fmt.Sprintf("%s.%s(%s)", c.hiddenMethods[member], name.Name, strings.Join(arguments, ", "))
}

func argumentLabel(argument ast.Expression) string {
	if id, ok := argument.(*ast.Identifier); ok {
		return id.Name
	}
	return "..."
}
