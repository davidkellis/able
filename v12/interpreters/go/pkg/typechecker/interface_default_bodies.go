package typechecker

import (
	"maps"

	"able/interpreter-go/pkg/ast"
)

// bodySelfTypes says what Self means in the body being checked, and which
// name of the interface's self pattern (`T` in `for T`, `F` in `for F _`)
// stands for it (§10.1.3).
type bodySelfTypes struct {
	self        Type // Self on its own; nil when only constructor is known
	constructor Type // what `Self A` applies
	name        string
}

func (s *bodySelfTypes) named(name string) bool {
	return s != nil && (name == "Self" || name != "" && name == s.name)
}

// checkInterfaceDefaultBodies checks each default method body once, where it
// is declared: Self is a type parameter bounded by the interface itself (so
// its own methods, its bases' and its where clause's are available), or the
// type its self pattern spells out.
func (c *Checker) checkInterfaceDefaultBodies(env *Environment, def *ast.InterfaceDefinition) []Diagnostic {
	name := identifierName(def.ID)
	declared, ok := c.global.Lookup(name)
	if !ok {
		return nil
	}
	iface, ok := declared.(InterfaceType)
	if !ok {
		return nil
	}
	hasDefault := false
	for _, sig := range def.Signatures {
		hasDefault = hasDefault || sig != nil && sig.DefaultImpl != nil
	}
	if !hasDefault {
		return nil
	}
	// The compiler lowers these bodies per implementation, with its own
	// inference; what is learned here about Self must not reach it.
	inferred, laterUse, methods, callables, coverage := c.infer, c.laterUseTypes, c.methodSelections, c.callableSelections, c.patternCoverage
	c.infer, c.laterUseTypes = maps.Clone(inferred), maps.Clone(laterUse)
	c.methodSelections, c.callableSelections, c.patternCoverage = maps.Clone(methods), maps.Clone(callables), maps.Clone(coverage)
	implementations := c.implementations
	previousSelf := c.bodySelf
	defer func() {
		c.infer, c.laterUseTypes, c.methodSelections, c.callableSelections, c.patternCoverage = inferred, laterUse, methods, callables, coverage
		c.implementations = implementations
		c.bodySelf = previousSelf
	}()

	arguments := make([]Type, len(iface.TypeParams))
	for i, param := range iface.TypeParams {
		arguments[i] = TypeParameterType{ParameterName: param.Name}
	}
	self, selfParams := c.interfaceBodySelf(def, iface)
	c.bodySelf = self
	bound := Type(iface)
	if len(arguments) != 0 {
		bound = AppliedType{Base: iface, Arguments: arguments}
	}
	params := append(append([]GenericParamSpec(nil), iface.TypeParams...), selfParams...)
	substitution := map[string]Type{}
	if self.name != "" {
		substitution[self.name] = self.constructor
	}
	written := self.constructor
	if isExactSelfType(written) {
		params = append(params, GenericParamSpec{Name: "Self", Constraints: []Type{bound}})
	} else {
		// Self is a written type or constructor: this interface is what it
		// implements here.
		if self.self != nil {
			substitution["Self"] = self.self
		}
		substitution[appliedSelfConstructorSubstitution] = written
		methods := make(map[string]FunctionType, len(iface.Methods))
		for name, method := range iface.Methods {
			methods[name] = substituteFunctionScope(method, substitution)
		}
		c.implementations = []ImplementationSpec{{
			InterfaceName: iface.InterfaceName, Interface: iface, TypeParams: params, Target: written,
			InterfaceArgs: arguments, Methods: methods,
		}}
		for _, spec := range implementations {
			if spec.InterfaceName != iface.InterfaceName {
				c.implementations = append(c.implementations, spec)
			}
		}
	}
	c.pushConstraintScope(params, iface.Where)
	defer c.popConstraintScope()

	var diags []Diagnostic
	for _, sig := range def.Signatures {
		if sig == nil || sig.Name == nil || sig.DefaultImpl == nil {
			continue
		}
		fnType, ok := iface.Methods[sig.Name.Name]
		if !ok {
			continue
		}
		if len(substitution) != 0 {
			fnType = substituteFunctionScope(fnType, substitution)
		}
		body := &ast.FunctionDefinition{ID: sig.Name, GenericParams: sig.GenericParams, Params: sig.Params,
			ReturnType: sig.ReturnType, Body: sig.DefaultImpl, WhereClause: sig.WhereClause}
		annotations := saveCallAnnotations(sig.DefaultImpl)
		mark := len(c.pendingLocals)
		c.pushFunctionGenericContext(body)
		diags = append(diags, c.checkFunctionBodyWithSignature(nil, env.Extend(), body, fnType)...)
		c.popFunctionGenericContext()
		diags = append(diags, c.undeterminedLocalDiagnostics(mark)...)
		annotations.restore()
	}
	return diags
}

// interfaceBodySelf reads the interface's self pattern: Self itself for the
// implicit form and `for T`, a constructor for `for F _` and `for Map K _`,
// otherwise the written type. It also returns the pattern's own variables.
func (c *Checker) interfaceBodySelf(def *ast.InterfaceDefinition, iface InterfaceType) (*bodySelfTypes, []GenericParamSpec) {
	variable := TypeParameterType{ParameterName: "Self"}
	self := &bodySelfTypes{self: variable, constructor: variable}
	if isTrivialSelfPattern(def.SelfTypePattern) || def.SelfTypePattern == nil {
		return self, nil
	}
	interfaceGenerics := collectGenericParamNameSet(iface.TypeParams)
	matcher := &declarationCollector{env: c.global, localTypeNames: c.localTypeNames}
	placeholder := func(expr ast.TypeExpression) string {
		if simple, ok := expr.(*ast.SimpleTypeExpression); ok && matcher.isPatternPlaceholderName(identifierName(simple.Name), interfaceGenerics) {
			return identifierName(simple.Name)
		}
		return ""
	}
	if name := placeholder(def.SelfTypePattern); name != "" {
		self.name = name
		return self, nil
	}
	pattern := def.SelfTypePattern
	arity := interfaceConstructorArity(iface)
	if generic, ok := pattern.(*ast.GenericTypeExpression); ok && arity != 0 {
		if name := placeholder(generic.Base); name != "" {
			if arity == len(generic.Arguments) {
				self.name = name
			}
			return self, nil
		}
		pattern = generic.Base
		if prefix := generic.Arguments[:len(generic.Arguments)-arity]; len(prefix) != 0 {
			pattern = ast.NewGenericTypeExpression(generic.Base, prefix)
		}
	}
	// The remaining free names are variables of the pattern (`for Array T`).
	var params []GenericParamSpec
	seen := map[string]bool{}
	scope := map[string]Type{}
	for _, param := range iface.TypeParams {
		scope[param.Name] = TypeParameterType{ParameterName: param.Name}
	}
	var occurrences []typeIdentifierOccurrence
	collectTypeExpressionOccurrences(pattern, &occurrences)
	for _, occurrence := range occurrences {
		if !seen[occurrence.name] && matcher.isPatternPlaceholderName(occurrence.name, interfaceGenerics) {
			seen[occurrence.name] = true
			params = append(params, GenericParamSpec{Name: occurrence.name})
			scope[occurrence.name] = TypeParameterType{ParameterName: occurrence.name}
		}
	}
	written := matcher.resolveTypeExpressionWithOptions(pattern, scope, typeResolutionOptions{allowTypeConstructors: true, skipArityCheck: true})
	if arity != 0 {
		return &bodySelfTypes{constructor: written}, params
	}
	return &bodySelfTypes{self: written, constructor: written}, params
}

// selfTypeReference resolves Self and the pattern's name for it in a body.
func (c *Checker) selfTypeReference(expr ast.TypeExpression) (Type, bool) {
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if c.bodySelf != nil && c.bodySelf.self != nil && c.bodySelf.named(identifierName(t.Name)) {
			return c.bodySelf.self, true
		}
	case *ast.GenericTypeExpression:
		simple, ok := t.Base.(*ast.SimpleTypeExpression)
		if !ok || c.bodySelf == nil || c.bodySelf.constructor == nil || !c.bodySelf.named(identifierName(simple.Name)) {
			return nil, false
		}
		args := make([]Type, len(t.Arguments))
		for i, arg := range t.Arguments {
			args[i] = c.resolveTypeReference(arg)
		}
		return applyInterfaceArgsToTargetType(c.bodySelf.constructor, args), true
	}
	return nil, false
}

// implementationBodySelf is what Self means in an implementation's bodies: its
// target, or with a constructor target that constructor, applied to the
// interface's arguments when Self stands alone (§10.2.3).
func (c *Checker) implementationBodySelf(spec *ImplementationSpec) *bodySelfTypes {
	self := &bodySelfTypes{self: spec.Target, constructor: spec.Target}
	if len(spec.InterfaceArgs) != 0 && interfaceConstructorArity(spec.Interface) != 0 {
		self.self = applyInterfaceArgsToTargetType(spec.Target, constructorHoleArguments(spec.Interface, spec.InterfaceArgs))
	}
	return self
}
