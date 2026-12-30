package graal

import "able/interpreter-go/pkg/ast"

// Every implementation is a template, so each evidence request probes all of
// them. When an implementation targets a struct, only values of that struct
// can match; rejecting the others here avoids a full (and discarded) type
// binding. Anything that might be an alias, union or type parameter is left
// to the full binding, as are primitive values (String, for example, is both
// a JVM primitive carrier and a declared struct).
//
// Primitive targets (`impl Display for i32`) likewise never match arrays,
// interface views or structs.
//
// Call with the template's type scope active.
func structTargetCannotMatch(target ast.TypeExpression, value valType, parameters map[string]bool, structs map[string]*structLayout) bool {
	return declaredTarget(currentTypes(), target, func(name string) bool { return parameters[name] }, structs).cannotMatch(value)
}

// targetName is the name of an implementation's target, when only values of
// one struct or primitive type can match it.
type targetName struct {
	declared   string // a struct
	undeclared string // perhaps a primitive type
}

// declaredTarget reads the names of scope as activating it would.
func declaredTarget(scope typeScope, target ast.TypeExpression, parameter func(string) bool, structs map[string]*structLayout) targetName {
	if applied, ok := target.(*ast.GenericTypeExpression); ok {
		target = applied.Base
	}
	name, ok := typeNameOf(target)
	if !ok || parameter(name) || scope.aliases[name] != nil || scope.aliasTemplates[name] != nil ||
		scope.unionTemplates[name] != nil || scope.unions[name] != nil {
		return targetName{}
	}
	declaration, declared := "", ""
	if template := scope.structTemplates[name]; template != nil {
		if template.kernelKind != kindVoid {
			return targetName{}
		}
		declaration, declared = template.declaration, template.name
	} else if layout := structs[name]; layout != nil {
		if layout.primitiveType != nil {
			return targetName{}
		}
		declaration, declared = layout.declaration, layout.name
	}
	if declaration == "" {
		return targetName{undeclared: name}
	}
	if declared == "Array" {
		return targetName{}
	}
	return targetName{declared: declared}
}

func (target targetName) cannotMatch(value valType) bool {
	if target.undeclared != "" {
		return (value.kind == kindStruct || value.kind == kindArray || value.kind == kindInterface) && primitiveTargetName(target.undeclared, value)
	}
	if target.declared == "" || target.declared == "String" && value.kind == kindString {
		return false
	}
	if value.kind != kindStruct {
		return neverCarriesStruct(value)
	}
	actual := allStructs[value.class]
	if actual == nil || actual.declaration == "" {
		return false
	}
	actualName := actual.name
	if actual.template != nil {
		actualName = actual.template.name
	}
	// The declaration can be a file, so it does not tell its structs apart.
	return target.declared != actualName
}

// neverCarriesStruct reports the values that no declared struct is lowered to.
func neverCarriesStruct(value valType) bool {
	switch value.kind {
	case kindArray, kindInterface, kindUnit, kindNil, kindLong, kindWide, kindFloat, kindDouble, kindBool, kindString,
		kindOption, kindResult, kindUnion, kindFunc, kindPolyFunc, kindDefinition:
		return true
	}
	return false
}

func primitiveTargetName(name string, value valType) bool {
	if value.kind == kindStruct {
		// Native views of primitives are struct layouts too.
		if actual := allStructs[value.class]; actual == nil || actual.primitiveType != nil {
			return false
		}
	}
	switch name {
	case "String":
		return value.kind != kindStruct // `struct String` also spells String.
	case "bool", "char", "f32", "f64":
		return true
	}
	_, ok := primitiveInteger(name)
	return ok
}

// A simple primitive target resolves to that exact type before looking up
// nominal declarations. A generic parameter may shadow the spelling.
func closedPrimitiveImplTarget(impl *ast.ImplementationDefinition) valType {
	name, ok := typeNameOf(impl.TargetType)
	if !ok {
		return valType{}
	}
	for _, parameter := range impl.GenericParams {
		if parameter != nil && parameter.Name != nil && parameter.Name.Name == name {
			return valType{}
		}
	}
	if target, ok := primitiveInteger(name); ok {
		return target
	}
	switch name {
	case "char":
		return charType()
	case "bool":
		return boolType()
	case "f32":
		return floatType()
	case "f64":
		return doubleType()
	case "string", "String":
		return stringType()
	case "void":
		return unitType()
	default:
		return valType{}
	}
}

// staticallyRejects is apply's first, side-effect-free rejection, evaluated in
// the scope apply would activate. Skipping apply for such a template leaves
// every piece of compiler state as apply's own early return would.
func (template *interfaceImplTemplate) staticallyRejects(value valType) bool {
	if template.primitiveTarget.kind != kindVoid {
		return !template.primitiveTarget.same(value)
	}
	if template.targetName == nil {
		name := template.declaredTarget()
		template.targetName = &name
	}
	return template.targetName.cannotMatch(value)
}

func (template *interfaceImplTemplate) declaredTarget() targetName {
	scope, structs, home := template.types, template.structs, template.home
	if home == nil && scope.globals != nil {
		home = scope.globals.home // the home apply would adopt now
	}
	if home != nil {
		scope, structs = home.types, home.structs
	}
	impl := template.definition
	parameter := func(name string) bool { // implParameterNames, without allocation
		for _, generic := range impl.GenericParams {
			if generic != nil && generic.Name != nil && generic.Name.Name == name {
				return true
			}
		}
		return false
	}
	return declaredTarget(scope, impl.TargetType, parameter, structs)
}
