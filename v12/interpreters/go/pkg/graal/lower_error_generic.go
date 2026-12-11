package graal

import (
	"fmt"
	"sort"

	"able/interpreter-go/pkg/ast"
)

// errorBlanket is `impl<T...> Error for S T...`: every specialization of the
// generic struct S whose arguments meet the constraints is an Error.
type errorBlanket struct {
	filename    string
	argNames    []string
	constraints map[string][]string
	structName  string
	message     *ast.FunctionDefinition
	cause       *ast.FunctionDefinition
}

var errorBlankets []errorBlanket

// noteGenericErrorImpl records a generic Error impl and applies it to the
// specializations that already exist; later ones get it as they are made.
func noteGenericErrorImpl(filename string, impl *ast.ImplementationDefinition, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]*fnSig, error) {
	params := make([]string, 0, len(impl.GenericParams))
	known := map[string]bool{}
	constraints := map[string][]string{}
	for _, param := range impl.GenericParams {
		if param == nil || param.Name == nil || param.Name.Name == "" || known[param.Name.Name] {
			return nil, fmt.Errorf("this impl is not lowered yet")
		}
		known[param.Name.Name] = true
		params = append(params, param.Name.Name)
		for _, constraint := range param.Constraints {
			if constraint == nil {
				continue
			}
			class, err := constraintClass(constraint, structs, ifaces, nil)
			if err != nil {
				return nil, err
			}
			constraints[param.Name.Name] = append(constraints[param.Name.Name], class)
		}
	}
	if err := addWhereConstraints(impl.WhereClause, params, constraints, structs, ifaces, nil); err != nil {
		return nil, err
	}
	target, ok := impl.TargetType.(*ast.GenericTypeExpression)
	if !ok {
		return nil, fmt.Errorf("this impl is not lowered yet")
	}
	name, ok := typeNameOf(target.Base)
	if !ok || structTemplates == nil || structTemplates[name] == nil {
		return nil, fmt.Errorf("this impl is not lowered yet")
	}
	tmpl := structTemplates[name]
	if len(target.Arguments) != len(tmpl.typeParams) {
		return nil, fmt.Errorf("%s expects %d type arguments", name, len(tmpl.typeParams))
	}
	argNames := make([]string, len(target.Arguments))
	used := map[string]bool{}
	for i, arg := range target.Arguments {
		argName, ok := typeNameOf(arg)
		if !ok || !known[argName] || used[argName] {
			return nil, fmt.Errorf("this impl is not lowered yet")
		}
		used[argName] = true
		argNames[i] = argName
	}
	if len(used) != len(params) {
		return nil, fmt.Errorf("this impl is not lowered yet")
	}
	message, cause, err := errorImplMethods(filename, impl, name)
	if err != nil {
		return nil, err
	}
	blanket := errorBlanket{filename: filename, argNames: argNames, constraints: constraints, structName: name, message: message, cause: cause}
	errorBlankets = append(errorBlankets, blanket)
	classes := make([]string, 0, len(tmpl.specs))
	for class := range tmpl.specs {
		classes = append(classes, class)
	}
	sort.Strings(classes)
	var fns []*fnSig
	for _, class := range classes {
		layout := tmpl.specs[class]
		args := make([]valType, len(tmpl.typeParams))
		for i, param := range tmpl.typeParams {
			args[i] = layout.subst[param]
		}
		sigs, err := blanket.apply(layout, args, structs, ifaces)
		if err != nil {
			return nil, err
		}
		fns = append(fns, sigs...)
	}
	return fns, nil
}

// applyErrorBlankets makes a new specialization an Error when a generic
// Error impl covers it. Its methods are lowered with the queued impls.
func applyErrorBlankets(layout *structLayout, tmpl *structTemplate, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	for _, blanket := range errorBlankets {
		if blanket.structName != tmpl.name {
			continue
		}
		sigs, err := blanket.apply(layout, args, structs, ifaces)
		if err != nil {
			return err
		}
		blanketPending = append(blanketPending, sigs...)
	}
	return nil
}

func (b errorBlanket) apply(layout *structLayout, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]*fnSig, error) {
	if layout.implementsError || len(args) != len(b.argNames) {
		return nil, nil
	}
	bound := map[string]valType{}
	for i, name := range b.argNames {
		bound[name] = args[i]
	}
	if ownerBoundError(bound, valType{}, b.constraints, structs) != nil {
		return nil, nil
	}
	self := layoutSelfType(layout)
	message, err := errorMethodSig(b.filename, structs, ifaces, layout, b.message, self, stringType(), "message", bound)
	if err != nil {
		return nil, err
	}
	cause, err := errorMethodSig(b.filename, structs, ifaces, layout, b.cause, self, errorCauseType(), "cause", bound)
	if err != nil {
		return nil, err
	}
	layout.implementsError = true
	layout.errorMessageJVM = message.jvm
	layout.errorCauseJVM = cause.jvm
	return []*fnSig{message, cause}, nil
}
