package graal

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

type ifaceMethod struct {
	name            string
	replaced        string // see interface_redeclared.go
	slot            string // the JVM name, if not the method's own
	params          []valType
	ret             valType
	selfRet         bool
	generic         bool
	typeParams      []string
	constraints     map[string][]string
	dependentBounds map[string][]*ast.InterfaceConstraint
	sig             *ast.FunctionSignature
	ifaceSubst      map[string]valType
	methodSubst     map[string]valType
	owner           *ifaceLayout
	context         *ifaceLayout
	static          bool
	staticOnly      bool
	specialization  string
	// callerEvidence lists implementations that satisfy the method's where
	// clauses only in the implementing package; its default body may use them.
	callerEvidence   []*ifaceLayout
	callerParameters map[string]valType // the type parameters they prove
}

type genericImpl struct {
	layout *structLayout
	method ifaceMethod
	fn     *ast.FunctionDefinition
	via    *ifaceLayout
	source *ifaceLayout
	subst  map[string]valType

	bridged genericImplProgress // see missingGenericImpls
}

type specializedMethod struct {
	tmpl     ifaceMethod
	bound    map[string]valType
	concrete ifaceMethod
	scope    typeScope // of the call that required it
	evidence receivedEvidence
}

type ifaceLayout struct {
	proofParts          []*ifaceLayout
	declaration         string
	composite           bool
	isOpaqueProof       bool
	home                *pkgScope
	name                string
	className           string
	methods             []ifaceMethod
	genericMethods      []ifaceMethod
	methodSpecs         map[string]ifaceMethod
	methodErrors        map[string]error
	slotSpecs           map[string]bool
	specialized         []specializedMethod
	typeParams          []string
	paramNodes          []*ast.GenericParameter
	sigs                []*ast.FunctionSignature
	specs               map[string]*ifaceLayout
	template            *ifaceLayout
	abi                 *ifaceLayout
	valueSpecs          map[string]*ifaceLayout
	bases               []*ifaceLayout
	baseExprs           []ast.TypeExpression
	where               []*ast.WhereClauseConstraint
	args                []valType
	openArguments       []*openArgument // set on a qualifier's copy: see openInterfaceNamed
	idPrefix            string
	selfPattern         ast.TypeExpression
	selfName            string
	selfBases           []ast.TypeExpression
	selfWhere           []*ast.WhereClauseConstraint // interface_self.go
	concreteBases       []string
	concreteBaseLayouts []*ifaceLayout
	origin              *ifaceLayout
	implementation      *interfaceImplementation
}

type boundMethod struct {
	iface  *ifaceLayout
	method ifaceMethod
	jvm    string
	sig    *fnSig
}

func typeNameOf(t ast.TypeExpression) (string, bool) {
	simple, ok := t.(*ast.SimpleTypeExpression)
	if !ok || simple == nil || simple.Name == nil {
		return "", false
	}
	return simple.Name.Name, true
}

func paramTypeExpr(param *ast.FunctionParameter) ast.TypeExpression {
	if param == nil {
		return nil
	}
	switch name := param.Name.(type) {
	case *ast.TypedPattern:
		return name.TypeAnnotation
	default:
		return param.ParamType
	}
}

func declareInterfaces(filename string, module *ast.Module, prefix string, seeds ...map[string]*ifaceLayout) (map[string]*ifaceLayout, error) {
	ifaces := map[string]*ifaceLayout{
		"Error": {name: "Error", className: errorClass},
	}
	if len(seeds) > 0 {
		for name, layout := range seeds[0] {
			ifaces[name] = layout
		}
	}
	for _, stmt := range module.Body {
		def, ok := stmt.(*ast.InterfaceDefinition)
		if !ok {
			continue
		}
		if def.ID == nil {
			return nil, fmt.Errorf("%s:%d: interface is missing a name", filename, lineOf(def))
		}
		if def.ID.Name == "Error" {
			continue
		}
		if _, exists := ifaces[def.ID.Name]; exists {
			return nil, fmt.Errorf("%s:%d: duplicate interface %s", filename, lineOf(def), def.ID.Name)
		}
		addMarkerMethod(def)
		var typeParams []string
		for _, param := range def.GenericParams {
			if param == nil || param.Name == nil || param.Name.Name == "" {
				return nil, fmt.Errorf("%s:%d: generic parameter is missing a name", filename, lineOf(def))
			}
			for _, existing := range typeParams {
				if existing == param.Name.Name {
					return nil, fmt.Errorf("%s:%d: duplicate type parameter %s", filename, lineOf(param), param.Name.Name)
				}
			}
			typeParams = append(typeParams, param.Name.Name)
		}
		layout := &ifaceLayout{
			declaration: foreignNominalDeclaration(filename, def),
			composite:   len(def.Signatures) == 0 && len(def.BaseInterfaces) > 0,
			name:        def.ID.Name,
			typeParams:  typeParams,
			paramNodes:  def.GenericParams,
			where:       def.WhereClause,
			idPrefix:    prefix,
			selfPattern: def.SelfTypePattern,
		}
		if activeGlobals != nil {
			layout.home = activeGlobals.home
		}
		layout.selfName = interfaceSelfVariable(def, module, ifaces)
		layout.where, layout.selfWhere = splitConstraints(layout)
		if len(typeParams) == 0 {
			className := "able/prog/I_" + def.ID.Name
			if prefix != "" {
				className = "able/prog/I_" + prefix + "_" + def.ID.Name
			}
			layout.className = className
		} else {
			layout.specs = map[string]*ifaceLayout{}
			// Struct fields can instantiate this interface before the later
			// signature-validation pass. Publish its declaration immediately.
			layout.sigs, layout.baseExprs = def.Signatures, def.BaseInterfaces
		}
		ifaces[def.ID.Name] = layout
		if layout.className != "" {
			allIfaces[layout.className] = layout
		}
	}
	return ifaces, nil
}

func defineInterfaceMethods(filename string, module *ast.Module, ifaces map[string]*ifaceLayout, structs map[string]*structLayout) error {
	for _, stmt := range module.Body {
		def, ok := stmt.(*ast.InterfaceDefinition)
		if !ok || def.ID == nil || def.ID.Name == "Error" {
			continue
		}
		layout := ifaces[def.ID.Name]
		inferSignatureGenerics(def.Signatures, append([]string{layout.selfName}, layout.typeParams...), structs, ifaces)
		if err := addWhereConstraints(layout.where, layout.typeParams, map[string][]string{}, structs, ifaces, nil); err != nil {
			return placeError(filename, def, err)
		}
		if err := checkInterfaceMethodNames(filename, def.Signatures); err != nil {
			return err
		}
		if len(layout.typeParams) > 0 {
			continue
		}
		seen := map[string]bool{}
		for _, sig := range def.Signatures {
			method, err := ifaceMethodFrom(filename, sig, structs, ifaces, layout, nil)
			if err != nil {
				return err
			}
			if seen[method.name] {
				return fmt.Errorf("%s:%d: duplicate method %s", filename, lineOf(sig), method.name)
			}
			seen[method.name] = true
			keepMethod(layout, method)
		}
	}
	return linkInterfaceBases(filename, module, ifaces, structs)
}

func ifaceMethodFrom(filename string, sig *ast.FunctionSignature, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, iface *ifaceLayout, subst map[string]valType) (ifaceMethod, error) {
	if sig == nil || sig.Name == nil {
		return ifaceMethod{}, fmt.Errorf("%s:%d: interface method is missing a name", filename, lineOf(sig))
	}
	if len(sig.InferredGenericParams) > 0 {
		return ifaceMethod{}, fmt.Errorf("%s:%d: this interface method is not lowered yet", filename, lineOf(sig))
	}
	_, constructorArity := interfaceConstructor(iface)
	// A where-clause, even one that only constrains the interface's own type
	// parameters (`fn max(self: Self) -> ?T where T: Ord`), makes the method a
	// template checked and instantiated per call, like a generic method.
	if len(sig.GenericParams) == 0 && len(sig.WhereClause) == 0 && constructorArity > 0 && (len(sig.Params) == 0 || !interfaceSelfType(paramTypeExpr(sig.Params[0]), iface)) {
		// A static of a constructor interface (`fn unit(a: A) -> Self A`).
		return resolveIfaceMethod(filename, sig, structs, ifaces, iface, subst)
	}
	if len(sig.GenericParams) > 0 || constructorArity > 0 || len(sig.WhereClause) > 0 || appliesOwnerToOtherArguments(sig, iface) {
		return genericIfaceMethod(filename, sig, structs, ifaces, iface, subst)
	}
	return resolveIfaceMethod(filename, sig, structs, ifaces, iface, subst)
}

func resolveIfaceMethod(filename string, sig *ast.FunctionSignature, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, iface *ifaceLayout, subst map[string]valType) (ifaceMethod, error) {
	structs, ifaces, leave := enterInterfaceTypes(iface, structs, ifaces)
	defer leave()
	method := ifaceMethod{name: sig.Name.Name, sig: sig, owner: iface, ifaceSubst: mergeSubst(nil, subst)}
	offset := 0
	if len(sig.Params) > 0 && interfaceSelfType(paramTypeExpr(sig.Params[0]), iface) {
		offset = 1
	} else {
		method.static = true
	}
	method.staticOnly = method.static
	for _, param := range sig.Params[offset:] {
		method.staticOnly = method.staticOnly || containsInterfaceSelf(paramTypeExpr(param), iface)
	}
	method.selfRet = interfaceSelfType(sig.ReturnType, iface)
	method.staticOnly = method.staticOnly || (!method.selfRet && containsInterfaceSelf(sig.ReturnType, iface))
	for _, clause := range sig.WhereClause {
		method.staticOnly = method.staticOnly || clause != nil && containsInterfaceSelf(clause.TypeParam, iface)
	}
	method.staticOnly = method.staticOnly || slices.ContainsFunc(sig.GenericParams, func(param *ast.GenericParameter) bool { return param != nil && param.Places != 0 })
	if method.staticOnly {
		return method, nil
	}
	for _, param := range sig.Params[offset:] {
		_, typ, err := paramType(param, structs, valType{}, ifaces, subst)
		if err != nil {
			return ifaceMethod{}, placeError(filename, param, err)
		}
		method.params = append(method.params, typ)
	}
	if sig.ReturnType == nil {
		method.ret = valType{kind: kindVoid}
		return method, nil
	}
	if method.selfRet {
		method.ret = valType{kind: kindInterface, class: iface.className}
		return method, nil
	}
	ret, err := resolveTypeEnv(sig.ReturnType, structs, ifaces, subst)
	if err != nil {
		return ifaceMethod{}, placeError(filename, sig, err)
	}
	method.ret = ret
	return method, nil
}

func collectUserImpls(filename string, module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]*fnSig, error) {
	var concrete, added []*ast.ImplementationDefinition
	if err := rejectNilEqualities(filename, module, structs, ifaces); err != nil {
		return nil, err
	}
	for index, stmt := range append(slices.Clone(module.Body), valueErrorParts(module, structs, ifaces)...) {
		impl, ok := stmt.(*ast.ImplementationDefinition)
		if !ok || impl.InterfaceName == nil {
			continue
		}
		iface := ifaceNamed(impl.InterfaceName.Name, ifaces, structs)
		if iface != nil && iface.className == errorClass {
			value := impl.ImplName == nil && valueErrorTarget(impl.TargetType, len(impl.GenericParams) > 0, structs, ifaces)
			if iface = namedErrorInterface(); impl.ImplName == nil && !value || iface == nil {
				continue
			}
			valueErrorImpls = valueErrorImpls || value
		}
		if iface == nil && aliasTemplates[impl.InterfaceName.Name] == nil {
			return nil, fmt.Errorf("%s:%d: %s", filename, lineOf(impl), unknownInterface(impl.InterfaceName.Name, module, structs, ifaces))
		}
		var err error
		normalized, err := constructorImplementation(impl, iface, structs)
		if err != nil {
			return nil, placeError(filename, impl, err)
		}
		impl = normalized
		noteUnionTarget(impl.TargetType)
		inferImplGenerics(impl, structs, ifaces)
		if err := noteNamedImplementation(filename, module, impl); err != nil {
			return nil, err
		}
		if err := noteInterfaceImpl(filename, impl, iface, index, structs, ifaces); err != nil {
			return nil, placeError(filename, impl, err)
		}
		added = append(added, impl)
		if name := missingImplementationMethod(impl, iface); name != "" {
			return nil, fmt.Errorf("%s:%d: impl %s for %s missing method '%s'", filename, lineOf(impl), iface.name, ast.TypeLabel(impl.TargetType), name)
		}
		if len(impl.GenericParams) == 0 && interfaceImplTarget(impl.TargetType, ifaces) == nil {
			concrete = append(concrete, impl)
		}
	}
	if err := rejectSecondEquality(filename, added, structs, ifaces); err != nil {
		return nil, err
	}
	// Register every declaration before forcing concrete evidence. A child's
	// inherited slot may demand a parent declared later in the same package.
	start := len(blanketPending)
	for _, impl := range concrete {
		target, err := resolveTypeEnv(impl.TargetType, structs, ifaces, nil)
		if err != nil {
			return nil, err
		}
		if err := ensureInterfaceImpls(target, structs); err != nil {
			return nil, err
		}
	}
	for _, impl := range concrete {
		if err := declaredSelfConstraintError(impl, structs, ifaces); err != nil {
			return nil, placeError(filename, impl, err)
		}
	}
	fns := append([]*fnSig(nil), blanketPending[start:]...)
	blanketPending = blanketPending[:start]
	return fns, nil
}

// missingImplementationMethod names a method the interface declares without a
// default and a generic implementation leaves out. An implementation for a
// concrete type is checked as it is collected.
func missingImplementationMethod(impl *ast.ImplementationDefinition, iface *ifaceLayout) string {
	if iface == nil || len(impl.GenericParams) == 0 {
		return ""
	}
	defined := map[string]bool{}
	for _, def := range impl.Definitions {
		if def != nil && def.ID != nil {
			defined[def.ID.Name] = true
		}
	}
	for _, sig := range declaredSignatures(iface) {
		if sig != nil && sig.Name != nil && sig.DefaultImpl == nil && !defined[sig.Name.Name] {
			return sig.Name.Name
		}
	}
	return ""
}

// declaredSignatures lists the methods an interface declares itself, not those
// of its bases.
func declaredSignatures(iface *ifaceLayout) []*ast.FunctionSignature {
	if iface.sigs != nil {
		return iface.sigs
	}
	var signatures []*ast.FunctionSignature
	for _, methods := range [][]ifaceMethod{iface.methods, iface.genericMethods} {
		for _, method := range methods {
			if method.owner == iface && method.sig != nil {
				signatures = append(signatures, method.sig)
			}
		}
	}
	return signatures
}

func collectConcreteImpl(filename string, impl *ast.ImplementationDefinition, iface *ifaceLayout, index int, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType, contractKey string) ([]*fnSig, *ifaceLayout, error) {
	var fns []*fnSig
	if iface == nil {
		resolved, err := implementationAliasInterface(impl, structs, ifaces, subst)
		if err != nil {
			return nil, nil, placeError(filename, impl, err)
		}
		iface = resolved
		copy := *impl
		copy.InterfaceArgs = nil // Alias resolution already bound the interface.
		impl = &copy
	}
	if len(iface.typeParams) > 0 {
		if len(impl.InterfaceArgs) != len(iface.typeParams) {
			return nil, nil, fmt.Errorf("%s:%d: %s expects %d type arguments", filename, lineOf(impl), iface.name, len(iface.typeParams))
		}
		args := make([]valType, len(impl.InterfaceArgs))
		for i, arg := range impl.InterfaceArgs {
			typ, err := resolveTypeEnv(arg, structs, ifaces, subst)
			if err != nil {
				return nil, nil, placeError(filename, impl, err)
			}
			args[i] = typ
		}
		var err error
		iface, err = instantiateInterface(filename, iface, args, structs, ifaces)
		if err != nil {
			return nil, nil, placeError(filename, impl, err)
		}
	} else if len(impl.InterfaceArgs) > 0 {
		return nil, nil, fmt.Errorf("%s:%d: %s does not take type arguments", filename, lineOf(impl), iface.name)
	}
	target, err := resolveTypeEnv(impl.TargetType, structs, ifaces, subst)
	if err != nil {
		return nil, nil, err
	}
	target = valueType(target) // `impl X for void` targets the void value
	if self, ok := subst["Self"]; ok && self.same(target) {
		target = mergeTypeEvidence(target, self)
	}
	layout := implementationCarrierLayout(target, structs)
	if layout == nil {
		return nil, nil, fmt.Errorf("%s:%d: this implementation target is not lowered yet", filename, lineOf(impl))
	}
	if err := validateInterfaceTarget(iface, target, structs, ifaces); err != nil {
		return nil, nil, placeError(filename, impl, err)
	}
	iface, err = concreteInterfaceBases(iface, target, structs, ifaces, map[string]bool{})
	if err != nil {
		return nil, nil, err
	}
	iface = implementationInterface(iface, impl, filename, index, target, contractKey)
	if err := setImplementationPattern(iface, structs, ifaces, subst); err != nil {
		return nil, nil, err
	}
	if impl.ImplName != nil {
		activeGlobals.namedImpls[impl.ImplName.Name].dictionaries[typeKey(target)+dictionarySpecKey(target)] = iface
	}
	if err := checkImplSelfWhere(impl, layout, structs, ifaces, subst); err != nil {
		return nil, nil, placeError(filename, impl, err)
	}
	defs := map[string]*ast.FunctionDefinition{}
	for _, def := range impl.Definitions {
		expandMethodShorthand(def)
		inferFreeGenerics(def, implParameterNames(impl), structs, ifaces)
		if def == nil || def.ID == nil {
			return nil, nil, fmt.Errorf("%s:%d: impl method is missing a name", filename, lineOf(impl))
		}
		if _, exists := defs[def.ID.Name]; exists {
			return nil, nil, fmt.Errorf("%s:%d: duplicate method %s", filename, lineOf(def), def.ID.Name)
		}
		defs[def.ID.Name] = def
	}
	known := map[string]bool{}
	for _, method := range iface.methods {
		known[method.name] = true
	}
	for _, method := range iface.genericMethods {
		known[method.name] = true
	}
	builtOnError := interfaceExtendsError(iface, structs, ifaces)
	for name, def := range defs {
		if builtOnError && errorMethodName(name) && !known[name] {
			delete(defs, name) // lowered with the type's Error implementation
			continue
		}
		if !known[name] {
			return nil, nil, fmt.Errorf("%s:%d: impl %s for %s: %s is not a method of %s", filename, lineOf(def), iface.name, target, name, iface.name)
		}
	}
	inherited, err := inheritedImplementationMethods(target, iface, defs, structs)
	if err != nil {
		return nil, nil, placeError(filename, impl, err)
	}
	for _, method := range iface.genericMethods {
		def := defs[method.name]
		if def == nil {
			if delegated, ok := inherited.generics[method.name]; ok {
				layout.addGenericImpls(delegated)
				continue
			}
			if method.sig == nil || method.sig.DefaultImpl == nil {
				return nil, nil, fmt.Errorf("%s:%d: impl %s for %s missing method '%s'", filename, lineOf(impl), iface.name, layout.name, method.name)
			}
			def = ast.NewFunctionDefinition(method.sig.Name, method.sig.Params, method.sig.DefaultImpl, method.sig.ReturnType, method.sig.GenericParams, method.sig.WhereClause, false, false)
		}
		if err := adoptGenericImpl(filename, layout, iface, method, def, structs, ifaces, subst); err != nil {
			return nil, nil, err
		}
	}
	for _, method := range iface.methods {
		if method.specialization != "" {
			continue
		}
		concrete, err := concreteInterfaceMethod(method, layoutSelfType(layout), structs, ifaces, nil)
		if err != nil {
			return nil, nil, err
		}
		if method.staticOnly {
			method.params, method.ret = concrete.params, concrete.ret
		}
		def := defs[method.name]
		if def == nil {
			if delegated, ok := inherited.methods[method.name]; ok {
				if method.staticOnly { // The base's signature names Self: `eq` of `Eq`.
					delegated.method.params, delegated.method.ret = method.params, method.ret
				}
				layout.methodImpls = append(layout.methodImpls, delegated)
				continue
			}
			if method.sig == nil || method.sig.DefaultImpl == nil {
				return nil, nil, fmt.Errorf("%s:%d: impl %s for %s missing method '%s'", filename, lineOf(impl), iface.name, layout.name, method.name)
			}
			def = ast.NewFunctionDefinition(method.sig.Name, method.sig.Params, method.sig.DefaultImpl, method.sig.ReturnType, nil, nil, false, false)
		}
		sig, err := implMethodSig(filename, structs, ifaces, layout, iface, def, method, subst)
		if err != nil {
			return nil, nil, err
		}
		layout.methodImpls = append(layout.methodImpls, boundMethod{iface: iface, method: method, jvm: sig.jvm, sig: sig})
		fns = append(fns, sig)
	}
	return fns, iface, nil
}

func implMethodSig(filename string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, layout *structLayout, iface *ifaceLayout, fn *ast.FunctionDefinition, method ifaceMethod, subst map[string]valType, callers ...typeScope) (*fnSig, error) {
	self := layoutSelfType(layout)
	if target := implementationTarget(iface); target.same(self) {
		self = target
	}
	self = bindSelfConstructor(method.owner, self)
	// Check signatures from the implementation's scope: concreteInterfaceMethod
	// enters the interface's own types itself and falls back to this scope for
	// where-clause obligations only the implementing package can prove, as a
	// default body's `where C A: Default` on a collection declared beside its impl.
	concrete, err := concreteInterfaceMethod(method, self, structs, ifaces, subst, callers...)
	if err != nil {
		return nil, err
	}
	offset := 1
	if method.static {
		offset = 0
	}
	if fn.Body == nil || len(fn.GenericParams) > 0 || len(fn.Params) != len(concrete.params)+offset {
		return nil, fmt.Errorf("%s:%d: %s expects %d parameter(s), got %d", filename, lineOf(fn), implementationMethodLabel(iface, self, method.name), len(concrete.params)+offset, len(fn.Params))
	}
	originalSubst := subst
	subst = mergeSubst(layout.subst, subst)
	subst["Self"] = self
	if method.sig != nil && fn.Body == method.sig.DefaultImpl {
		if self.kind == kindInterface && !method.staticOnly {
			self = valType{kind: kindInterface, class: method.owner.className}
		} else {
			self.dictionaries = append(append([]*ifaceLayout(nil), self.dictionaries...), iface)
		}
		subst = interfaceSelfBindings(iface, self, subst)
		subst = interfaceSelfBindings(method.owner, self, subst)
		for _, parameter := range method.sig.GenericParams {
			if parameter != nil && parameter.Name != nil {
				if typ, ok := originalSubst[parameter.Name.Name]; ok {
					subst[parameter.Name.Name] = typ
				}
			}
		}
		concrete, err = concreteInterfaceMethod(method, self, structs, ifaces, originalSubst, callers...)
		if err != nil {
			return nil, err
		}
		for name, proven := range concrete.callerParameters {
			subst[name] = proven
		}
	}
	if method.sig != nil && fn.Body == method.sig.DefaultImpl {
		var leave func()
		structs, ifaces, leave = enterInterfaceTypes(method.owner, structs, ifaces)
		defer leave()
	}
	var params []valType
	if offset != 0 {
		_, got, err := paramType(fn.Params[0], structs, self, ifaces, subst)
		if err != nil || !got.same(self) {
			return nil, fmt.Errorf("%s:%d: %s receiver must be Self", filename, lineOf(fn), method.name)
		}
		params = append(params, self)
	}
	for i, param := range fn.Params[offset:] {
		_, typ, err := paramType(param, structs, self, ifaces, subst)
		if err != nil {
			return nil, placeError(filename, param, err)
		}
		if !typ.same(concrete.params[i]) {
			return nil, fmt.Errorf("%s:%d: %s parameter %d expected %s, got %s", filename, lineOf(param), implementationMethodLabel(iface, self, method.name), i+1+offset, concrete.params[i], typ)
		}
		params = append(params, typ)
	}
	ret := concrete.ret
	if fn.ReturnType != nil {
		actual, err := resolveTypeEnv(fn.ReturnType, structs, ifaces, subst)
		if ret.kind == kindUnit { // Self of `impl X for void`
			actual = valueType(actual)
		}
		if err != nil {
			return nil, placeError(filename, fn, err)
		}
		if !actual.same(ret) {
			return nil, fmt.Errorf("%s:%d: %s return type expected %s, got %s%s", filename, lineOf(fn), implementationMethodLabel(iface, self, method.name), ret, actual, typechecker.OptionalOrderingHint(iface.name, method.name))
		}
	}
	// Implementations of distinct interfaces may intentionally share a name and
	// signature; the captured interface view selects the correct implementation.
	jvm := "impl_" + strings.ReplaceAll(iface.className, "/", "_") + "_" + strings.ReplaceAll(layout.className, "/", "_") + "_" + method.name
	jvm += "_" + implementationIdentity(iface)
	if subst, err = implementationBindings(iface, method, fn, subst, structs, ifaces); err != nil {
		return nil, err
	}
	return &fnSig{
		home: func() *pkgScope {
			if method.sig != nil && fn.Body == method.sig.DefaultImpl && method.owner != nil {
				return method.owner.home
			}
			return nil
		}(),
		name:   jvm,
		jvm:    jvm,
		params: params,
		ret:    ret,
		desc:   methodDesc(params, ret),
		fn:     fn,
		self:   self,
		subst:  subst,
		whereEvidence: func() []*ifaceLayout {
			if method.sig != nil && fn.Body == method.sig.DefaultImpl {
				return concrete.callerEvidence
			}
			return nil
		}(),
		defaultIface: func() *ifaceLayout {
			if method.sig != nil && fn.Body == method.sig.DefaultImpl {
				return iface
			}
			return nil
		}(),
		defaultOwner: func() *ifaceLayout {
			if method.sig != nil && fn.Body == method.sig.DefaultImpl {
				return method.owner
			}
			return nil
		}(),
	}, nil
}

func emitStructMembers(pool *constPool, layout *structLayout, init methodInfo) ([]methodInfo, []string, error) {
	methods := []methodInfo{init}
	var ifaces []string
	if layout.implementsError {
		extra, err := emitErrorMethods(pool, layout)
		if err != nil {
			return nil, nil, err
		}
		methods = append(methods, extra...)
		ifaces = append(ifaces, errorClass)
	}
	seen := map[string]bool{}
	for _, bound := range layout.methodImpls {
		seen[bound.iface.className] = true
	}
	for _, impl := range layout.genericImpls {
		via := impl.via
		if via == nil {
			via = impl.method.owner
		}
		if via == nil || via.className == "" || seen[via.className] {
			continue
		}
		seen[via.className] = true
		// User interface dispatch belongs to captured view classes.
	}
	return methods, ifaces, nil
}

func emitIfaceForward(pool *constPool, layout *structLayout, bound boundMethod) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	slot := 1
	for _, param := range bound.method.params {
		a.noteLocal(slot, param.vinfo())
		slot += param.slots()
	}
	a.aload(0)
	slot = 1
	for _, param := range bound.method.params {
		switch param.kind {
		case kindFloat, kindDouble:
			a.floatLoad(slot, param.vinfo())
		case kindLong:
			a.lload(slot)
		case kindBool:
			a.iload(slot)
		default:
			a.aload(slot)
		}
		slot += param.slots()
	}
	staticRet := bound.method.ret
	if bound.method.selfRet {
		staticRet = valType{kind: kindStruct, class: layout.className}
	}
	staticParams := append([]valType{{kind: kindStruct, class: layout.className}}, bound.method.params...)
	a.invoke(0xb8, programClass, bound.jvm, methodDesc(staticParams, staticRet), false)
	switch staticRet.kind {
	case kindFloat, kindDouble:
		a.floatReturn(staticRet.vinfo())
	case kindLong:
		a.lreturn()
	case kindBool:
		a.ireturn()
	case kindVoid:
		a.retV()
	default:
		a.areturn()
	}
	return a.finish(0x0001, bound.method.name, methodDesc(bound.method.params, bound.method.ret))
}

func (g *gen) typeOf(t ast.TypeExpression) (valType, error) {
	if name, ok := typeNameOf(t); ok && name == "Self" && g.fn != nil && g.fn.self.class != "" {
		return g.fn.self, nil
	}
	return resolveTypeEnv(t, g.structs, g.ifaces, g.subst)
}

func (g *gen) methodTypeFor(obj valType, name string, args []ast.Expression, typeArgs []ast.TypeExpression) (valType, bool, error) {
	if candidate, found, err := g.memberCallable(obj, name, args, typeArgs); found || err != nil {
		if err != nil {
			return valType{}, true, err
		}
		return candidate.ret, true, nil
	}
	if obj.kind == kindResult && len(args) == 0 && (name == "message" || name == "cause") {
		return g.methodTypeFor(errorType(), name, args, typeArgs)
	}
	if obj.kind == kindStruct {
		if typ, found, err := g.structMethodType(obj, name, args, typeArgs); found || err != nil {
			return typ, found, err
		}
	}
	if implementsErrorType(obj, g.structs) && len(args) == 0 {
		switch name {
		case "message":
			return stringType(), true, nil
		case "cause":
			return errorCauseType(), true, nil
		}
	}
	found, err := methodsNamed(obj, name, g.structs, g.ifaces, g.defaultInterfaceContext(obj))
	if err != nil {
		return valType{}, true, err
	}
	if obj.kind == kindInterface {
		for _, candidate := range found {
			if candidate.needsConcrete(obj) {
				return valType{}, true, g.fail(candidate.method.sig, "method %s requires a concrete receiver", name)
			}
		}
	}
	if len(found) == 0 {
		return valType{}, false, nil
	}
	argTypes, err := g.argTypes(found, args)
	if err != nil {
		return valType{}, true, err
	}
	found, err = filterInterfaceSpecializations(obj, name, argTypes, typeArgs, g.structs, g.ifaces, g.subst, found)
	if err != nil {
		return valType{}, true, err
	}
	if len(found) == 0 {
		return valType{}, true, g.fail(nil, "method %s specialization is not lowered", name)
	}
	bound, err := matchingMethod(found, argTypes, g.structs)
	if err != nil {
		at := ast.Node(nil)
		if len(args) > 0 {
			at = args[0]
		}
		return valType{}, true, g.fail(at, "%v", err)
	}
	if bound.method.selfRet {
		return methodSelfResult(obj, bound), true, nil
	}
	return bound.method.ret, true, nil
}

func (g *gen) emitIfaceMethod(obj valType, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, bool, error) {
	if (g.implementsError(obj) || extendsError(obj)) && len(args) == 0 && errorMethodName(name) {
		if extendsError(obj) {
			g.emitErrorOfView()
		}
		if name == "message" {
			g.a.invokeInterface(errorClass, "message", "()Ljava/lang/String;")
			return stringType(), true, nil
		}
		desc := "()" + errorCauseType().descriptor()
		g.a.invokeInterface(errorClass, "cause", desc)
		return errorCauseType(), true, nil
	}
	found, err := methodsNamed(obj, name, g.structs, g.ifaces, g.defaultInterfaceContext(obj))
	if err != nil {
		return valType{}, true, err
	}
	if obj.kind == kindInterface {
		for _, candidate := range found {
			if candidate.needsConcrete(obj) {
				return valType{}, true, g.fail(at, "method %s requires a concrete receiver", name)
			}
		}
	}
	if len(found) == 0 {
		return valType{}, false, nil
	}
	argTypes, err := g.argTypes(found, args)
	if err != nil {
		return valType{}, true, err
	}
	found, err = filterInterfaceSpecializations(obj, name, argTypes, typeArgs, g.structs, g.ifaces, g.subst, found)
	if err != nil {
		return valType{}, true, g.fail(at, "%v", err)
	}
	if len(found) == 0 {
		return valType{}, true, g.fail(at, "method %s specialization is not lowered", name)
	}
	bound, err := matchingMethod(found, argTypes, g.structs)
	if err != nil {
		return valType{}, true, g.fail(at, "%v", err)
	}
	if len(args) != len(bound.method.params) {
		return valType{}, true, g.fail(at, "method %s expects %d arguments", name, len(bound.method.params))
	}
	if bound.sig != nil && len(bound.sig.params) > 0 {
		if err := g.coerce(obj, methodReceiverType(obj, bound), at); err != nil {
			return valType{}, true, err
		}
	}
	for i, arg := range args {
		typ, region, err := g.emitArgument(arg, bound.method.params[i], at)
		if err != nil {
			return valType{}, true, err
		}
		if err := g.coerce(typ, bound.method.params[i], region); err != nil {
			return valType{}, true, err
		}
	}
	if obj.kind == kindInterface && bound.sig == nil {
		g.a.invokeInterfaceMethod(bound.iface, bound.method)
		if bound.method.selfRet {
			if !bound.method.ret.same(obj) {
				g.a.checkcast(obj.class)
			}
			return obj, true, nil
		}
		return bound.method.ret, true, nil
	}
	if bound.sig != nil && !bound.method.selfRet {
		ret, err := g.callStatic(bound.sig)
		return ret, true, err
	}
	if bound.sig != nil {
		g.a.invoke(0xb8, programClass, bound.sig.jvm, bound.sig.desc, false)
		if bound.method.selfRet && bound.sig.ret.kind == kindInterface && !bound.sig.ret.same(obj) {
			if err := g.unwrapInterfaceSelf(methodSelfResult(obj, bound), bound.sig.params[0], at); err != nil {
				return valType{}, true, err
			}
			return methodSelfResult(obj, bound), true, nil
		}
		if bound.method.selfRet {
			return methodSelfResult(obj, bound), true, nil
		}
		return bound.sig.ret, true, nil
	}
	staticRet := bound.method.ret
	if bound.method.selfRet {
		staticRet = obj
	}
	staticParams := append([]valType{obj}, bound.method.params...)
	g.a.invoke(0xb8, programClass, bound.jvm, methodDesc(staticParams, staticRet), false)
	return staticRet, true, nil
}

func (g *gen) lookupMethod(obj valType, name string) (boundMethod, bool) {
	if obj.kind == kindStruct {
		layout := g.layoutByClass(obj.class)
		if layout == nil {
			return boundMethod{}, false
		}
		for _, bound := range layout.methodImpls {
			if bound.method.name == name {
				return bound, true
			}
		}
	}
	if obj.kind == kindInterface {
		for _, iface := range g.ifaces {
			if iface.className != obj.class {
				continue
			}
			for _, method := range iface.methods {
				if method.name == name {
					return boundMethod{iface: iface, method: method}, true
				}
			}
		}
	}
	return boundMethod{}, false
}

func methodResultFor(obj valType, name string, argTypes []valType, typeArgs []ast.TypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, error) {
	if implementsErrorType(obj, structs) && len(argTypes) == 0 {
		switch name {
		case "message":
			return stringType(), nil
		case "cause":
			return errorCauseType(), nil
		}
	}
	found, err := methodsNamed(obj, name, structs, ifaces)
	if err != nil {
		return valType{}, err
	}
	found, err = filterInterfaceSpecializations(obj, name, argTypes, typeArgs, structs, ifaces, subst, found)
	if err != nil {
		return valType{}, err
	}
	if len(found) == 0 {
		return valType{}, fmt.Errorf("unknown method %s", name)
	}
	bound, err := matchingMethod(found, argTypes, structs)
	if err != nil {
		return valType{}, err
	}
	if bound.method.selfRet {
		return methodSelfResult(obj, bound), nil
	}
	return bound.method.ret, nil
}

func methodResult(obj valType, name string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (valType, bool) {
	if implementsErrorType(obj, structs) {
		switch name {
		case "message":
			return stringType(), true
		case "cause":
			return errorCauseType(), true
		}
	}
	if obj.kind == kindStruct {
		if layout := layoutByClassName(structs, obj.class); layout != nil {
			for _, bound := range layout.methodImpls {
				if bound.method.name == name {
					if bound.method.selfRet {
						return valType{kind: kindStruct, class: layout.className}, true
					}
					return bound.method.ret, true
				}
			}
		}
	}
	if obj.kind == kindInterface {
		for _, iface := range ifaces {
			if iface.className != obj.class {
				continue
			}
			for _, method := range iface.methods {
				if method.name == name {
					if method.selfRet {
						return obj, true
					}
					return method.ret, true
				}
			}
		}
	}
	return valType{}, false
}
