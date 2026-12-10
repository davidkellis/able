package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// genericReturnHeadName names the head of a generic return type such as
// `Iterator (MapEntry K V)` whose arguments mention the callable's generics.
// Such returns skip coercion (the generics are not bound at runtime), so a
// head that is an interface still has to be upcast at the return (spec
// §10.3.4): see upcastGenericInterfaceReturn. Array heads are never
// interfaces and are left out so their returns stay on the plain path.
func genericReturnHeadName(returnType ast.TypeExpression, genericNames map[string]struct{}) string {
	generic, ok := returnType.(*ast.GenericTypeExpression)
	if !ok || generic == nil {
		return ""
	}
	base, ok := generic.Base.(*ast.SimpleTypeExpression)
	if !ok || base == nil || base.Name == nil {
		return ""
	}
	name := base.Name.Name
	if name == "" || name == "Array" {
		return ""
	}
	if _, isGeneric := genericNames[name]; isGeneric {
		return ""
	}
	if !typeExpressionUsesGenerics(returnType, genericNames) {
		return ""
	}
	return name
}

// upcastGenericInterfaceReturn performs the upcast a generic return type
// with an interface head implies, in the callee's package: the
// implementation visible at the return is captured there, and consumers
// retain it (spec §10.3.4 Import-Scoped Model). The declared interface
// arguments mention unbound generics, so the view takes them from the
// selected implementation instead (capturedInterfaceArgs). When the callee
// cannot see an implementation either, the value is returned unchanged.
func (i *Interpreter) upcastGenericInterfaceReturn(head string, value runtime.Value, env *runtime.Environment) runtime.Value {
	if i == nil || head == "" {
		return value
	}
	switch v := value.(type) {
	case *runtime.StructInstanceValue:
		if v != nil && v.Definition != nil && v.Definition.Node != nil && v.Definition.Node.ID != nil && v.Definition.Node.ID.Name == head {
			return value
		}
	case *runtime.InterfaceValue, runtime.InterfaceValue, *runtime.IteratorValue, *runtime.FutureValue,
		runtime.NilValue, *runtime.NilValue, runtime.VoidValue, runtime.ErrorValue, *runtime.ErrorValue:
		return value
	case nil:
		return value
	}
	def, ok := i.interfaces[head]
	if !ok || def == nil {
		return value
	}
	name := head
	if identity := interfaceDefinitionIdentity(def); identity != "" {
		name = identity
	}
	if name == "Error" {
		return value
	}
	packageName := i.packageNameForEnvironment(env)
	view, err := i.coerceToInterfaceValueForPackage(name, value, i.capturedInterfaceArgs(name, value, packageName), packageName)
	if err != nil || view == nil {
		return value
	}
	return view
}

// capturedInterfaceArgs recovers the interface arguments of the
// implementation the upcast selects, instantiated for the value's type
// (`impl Iterator (MapEntry K V) for SortedEntries K V` on a
// `SortedEntries i32 String` gives `MapEntry i32 String`), so methods
// reached through the view (such as those of `impl Iterable T for
// Iterator T`) bind their parameters. It returns nil when they cannot be
// determined.
func (i *Interpreter) capturedInterfaceArgs(name string, value runtime.Value, packageName string) []ast.TypeExpression {
	info, ok := i.getTypeInfoForValue(value)
	if !ok {
		return nil
	}
	candidate, err := i.lookupImplEntryForPackage(info, name, nil, packageName)
	if err != nil || candidate == nil || candidate.entry == nil || candidate.entry.definition == nil {
		return nil
	}
	templates := candidate.entry.definition.InterfaceArgs
	if len(templates) == 0 {
		return nil
	}
	implGenerics := collectImplGenericNames(candidate.entry)
	args := make([]ast.TypeExpression, len(templates))
	for idx, template := range templates {
		arg := substituteTypeParamsWithMap(template, candidate.bindings)
		if arg == nil || typeExpressionUsesGenerics(arg, implGenerics) {
			return nil
		}
		args[idx] = arg
	}
	return args
}

// retainedInterfaceView reports whether value is already a view of the
// interface named: a declared-type coercion then keeps its captured
// implementation whatever its recorded arguments say, because copies,
// parameter passing, returns and storage retain the upcast's choice and the
// checker has already related the types (spec §10.3.4).
func (i *Interpreter) retainedInterfaceView(value runtime.Value, name string) bool {
	var view *runtime.InterfaceValue
	switch v := value.(type) {
	case *runtime.InterfaceValue:
		view = v
	case runtime.InterfaceValue:
		view = &v
	default:
		return false
	}
	if view == nil || view.Interface == nil {
		return false
	}
	return interfaceDefinitionIdentity(view.Interface) == i.canonicalInterfaceName(name)
}
