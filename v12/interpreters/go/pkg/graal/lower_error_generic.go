package graal

import (
	"fmt"
	"sort"

	"able/interpreter-go/pkg/ast"
)

// errorBlanket is an Error implementation for a generic struct: every specialization of the
// generic struct S that its target covers and whose arguments meet the
// constraints is an Error.
type errorBlanket struct {
	filename    string
	params      map[string]bool
	constraints map[string][]string
	template    *structTemplate
	target      ast.TypeExpression
	pattern     callableShape
	types       typeScope // the implementation's own scope
	structs     map[string]*structLayout
	ifaces      map[string]*ifaceLayout
	inherited   bool // from an implementation of an interface built on Error
	message     *ast.FunctionDefinition
	cause       *ast.FunctionDefinition
}

var errorBlankets []errorBlanket

// errorBlanketsPending holds back applyErrorBlankets until a package has noted
// all of its implementations.
var errorBlanketsPending bool

// noteGenericErrorImpl records a generic struct's Error implementation.
// applyNotedErrorImpls gives it to the specializations that already exist;
// later ones get it as they are made.
func noteGenericErrorImpl(filename string, impl *ast.ImplementationDefinition, inherited bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	names := implParameterNames(impl)
	params := map[string]bool{}
	constraints := map[string][]string{}
	for _, param := range impl.GenericParams {
		if param == nil || param.Name == nil || param.Name.Name == "" || params[param.Name.Name] {
			return fmt.Errorf("this impl is not lowered yet")
		}
		params[param.Name.Name] = true
		for _, constraint := range param.Constraints {
			if constraint == nil {
				continue
			}
			class, err := constraintClass(constraint, structs, ifaces, nil)
			if err != nil {
				return err
			}
			constraints[param.Name.Name] = append(constraints[param.Name.Name], class)
		}
	}
	if err := addWhereConstraints(impl.WhereClause, names, constraints, structs, ifaces, nil); err != nil {
		return err
	}
	target, ok := impl.TargetType.(*ast.GenericTypeExpression)
	if !ok {
		return fmt.Errorf("this impl is not lowered yet")
	}
	name, ok := typeNameOf(target.Base)
	tmpl := namedStructTemplate(name)
	if !ok || tmpl == nil {
		return fmt.Errorf("this impl is not lowered yet")
	}
	if aliasTemplates[name] == nil && len(target.Arguments) != len(tmpl.typeParams) {
		return fmt.Errorf("%s expects %d type arguments", name, len(tmpl.typeParams))
	}
	message, cause, err := errorImplMethods(filename, impl, name)
	if err != nil {
		return err
	}
	errorBlankets = append(errorBlankets, errorBlanket{filename: filename, params: params, constraints: constraints,
		template: tmpl, types: currentTypes(), structs: structs, ifaces: ifaces, target: target, pattern: typeCallableShape(target, shapeVariables(names, constraints), structs, ifaces, 0),
		inherited: inherited, message: message, cause: cause})
	return nil
}

// namedStructTemplate is the generic struct that a name, or an alias with that
// name, applies.
func namedStructTemplate(name string) *structTemplate {
	types := currentTypes()
	for range 16 {
		if template := types.structTemplates[name]; template != nil {
			return template
		}
		alias := types.aliasTemplates[name]
		if alias == nil {
			return nil
		}
		target, applied := alias.target.(*ast.GenericTypeExpression)
		if !applied {
			return nil
		}
		name, applied = typeNameOf(target.Base)
		if !applied {
			return nil
		}
		if alias.home != nil {
			types = alias.home.types
		}
	}
	return nil
}

// applyNotedErrorImpls applies the implementations noted since `from` to the
// specializations made before them.
func applyNotedErrorImpls(from int) ([]*fnSig, error) {
	errorBlanketsPending = false
	var fns []*fnSig
	seen := map[*structTemplate]bool{}
	for _, blanket := range errorBlankets[from:] {
		tmpl := blanket.template
		if seen[tmpl] {
			continue
		}
		seen[tmpl] = true
		classes := make([]string, 0, len(tmpl.specs))
		for class := range tmpl.specs {
			classes = append(classes, class)
		}
		sort.Strings(classes)
		for _, class := range classes {
			sigs, err := errorBlanketMethods(tmpl.specs[class], tmpl)
			if err != nil {
				return nil, err
			}
			fns = append(fns, sigs...)
		}
	}
	return fns, nil
}

// applyErrorBlankets makes a new specialization an Error when a generic
// Error impl covers it. Its methods are lowered with the queued impls.
func applyErrorBlankets(layout *structLayout, tmpl *structTemplate) error {
	if errorBlanketsPending {
		return nil // applyNotedErrorImpls does it
	}
	sigs, err := errorBlanketMethods(layout, tmpl)
	blanketPending = append(blanketPending, sigs...)
	return err
}

// errorBlanketMethods makes layout an Error by the most specific generic
// implementation covering it, if any.
func errorBlanketMethods(layout *structLayout, tmpl *structTemplate) ([]*fnSig, error) {
	if layout.implementsError {
		return nil, nil
	}
	defer currentTypes().activate()
	self := layoutSelfType(layout)
	var chosen *errorBlanket
	var bound map[string]valType
	for i := range errorBlankets {
		blanket := &errorBlankets[i]
		if blanket.template != tmpl {
			continue
		}
		blanket.types.activate()
		arguments := map[string]valType{}
		if bindImplementationTarget(blanket.target, self, arguments, blanket.params, blanket.structs, blanket.ifaces) != nil ||
			!blanket.bindBounds(arguments) {
			continue
		}
		if chosen == nil || chosen.inherited && !blanket.inherited ||
			chosen.inherited == blanket.inherited && implementationPatternContains(blanket.pattern, chosen.pattern) {
			chosen, bound = blanket, arguments
		}
	}
	if chosen == nil {
		return nil, nil
	}
	chosen.types.activate()
	if typ, err := resolveTypeEnv(chosen.target, chosen.structs, chosen.ifaces, bound); err == nil && typ.same(self) {
		self = typ // with the implementations that meet the bounds
	}
	message, err := errorMethodSig(chosen.filename, chosen.structs, chosen.ifaces, layout, chosen.message, self, stringType(), "message", bound)
	if err != nil {
		return nil, err
	}
	cause, err := errorMethodSig(chosen.filename, chosen.structs, chosen.ifaces, layout, chosen.cause, self, errorCauseType(), "cause", bound)
	if err != nil {
		return nil, err
	}
	if globals := chosen.types.globals; globals != nil {
		message.home, cause.home = globals.home, globals.home
	}
	layout.implementsError = true
	layout.errorMessageJVM = message.jvm
	layout.errorCauseJVM = cause.jvm
	return []*fnSig{message, cause}, nil
}

// bindBounds adds the implementations that meet the bounds to the arguments. A
// type is an Error for the whole program, so any unnamed implementation counts;
// the checker decides what each package may use.
func (b *errorBlanket) bindBounds(arguments map[string]valType) bool {
	structBoundCheck++
	defer func() { structBoundCheck-- }()
	for name, classes := range b.constraints {
		typ, err := bindConstraintDictionaries(arguments[name], classes, b.structs, b.ifaces)
		if err != nil {
			return false
		}
		arguments[name] = typ
	}
	return true
}
