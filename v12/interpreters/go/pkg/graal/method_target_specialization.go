package graal

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

type methodCallBinding struct {
	receiver  valType
	owner     map[string]valType
	bound     map[string]valType
	arguments []ast.Expression
	// applied is what the receiver keeps for its struct's bounds on types made
	// with its parameters (applied_capture.go).
	applied []valType
}

func (g *gen) bindMethodTarget(m *methodTarget, value valType, bound map[string]valType, args []ast.Expression, explicit []ast.TypeExpression, methodSeeds ...map[string]valType) (*fnSig, error) {
	binding, err := g.inferMethodTarget(m, value, bound, args, explicit, methodSeeds...)
	if err != nil {
		return nil, err
	}
	g.designateMethodBinding(binding)
	return g.specializeMethodTarget(m, binding, nil)
}

// designateMethodBinding lets the designations at the call being lowered
// supply the bounds of the method's and its owner's type parameters.
func (g *gen) designateMethodBinding(binding *methodCallBinding) {
	if g.staticSite == nil || designationRegionOf[g.staticSite] == nil {
		return
	}
	for _, bound := range []map[string]valType{binding.owner, binding.bound} {
		for name, value := range bound {
			if value.kind == kindConstructor {
				constructor := *value.constructor
				site := g.staticSite
				constructor.designate = func(value valType) valType { return g.designatedValue(site, value) }
				value.constructor = &constructor
				bound[name] = value
			} else if name != "Self" {
				bound[name] = g.designatedValue(g.staticSite, value)
			}
		}
	}
}

func (g *gen) inferMethodTarget(m *methodTarget, value valType, bound map[string]valType, args []ast.Expression, explicit []ast.TypeExpression, methodSeeds ...map[string]valType) (*methodCallBinding, error) {
	ownerBound := map[string]valType{"Self": value}
	for _, parameter := range m.ownerParams {
		if typ, ok := bound[parameter.Name.Name]; ok {
			ownerBound[parameter.Name.Name] = typ
		}
	}
	bound = copyEnv(ownerBound)
	for _, parameter := range m.fn.GenericParams {
		delete(bound, parameter.Name.Name)
	}
	if len(methodSeeds) > 0 {
		bound = mergeSubst(bound, methodSeeds[0])
		if receiver, matches := m.receiverBindings(value); matches {
			ownerBound = mergeSubst(ownerBound, receiver)
		}
	}
	offset := 1
	if m.static {
		offset = 0
	}
	parametersToInfer := []*ast.GenericParameter{}
	for _, p := range m.ownerParams {
		if _, ok := ownerBound[p.Name.Name]; !ok {
			parametersToInfer = append(parametersToInfer, p)
		}
	}
	parametersToInfer = append(parametersToInfer, m.fn.GenericParams...)
	args = g.completeBoundMethodArguments(m, offset, bound, args, explicit, parametersToInfer)
	if len(args) != len(m.fn.Params)-offset {
		return nil, g.fail(m.fn, "method %s expects %d arguments", m.fn.ID.Name, len(m.fn.Params)-offset)
	}
	sourceParameters := explicitTypeParameters(parametersToInfer)
	if len(explicit) > 0 && len(explicit) != len(sourceParameters) {
		return nil, g.fail(m.fn, "method %s expects %d type arguments", m.fn.ID.Name, len(sourceParameters))
	}
	if len(parametersToInfer) > 0 {
		inferred, err := g.inferMethodTargetArguments(m, offset, parametersToInfer, bound, args, explicit)
		if err != nil {
			return nil, err
		}
		bound = inferred
	}
	for _, parameter := range m.ownerParams {
		if _, ok := ownerBound[parameter.Name.Name]; !ok {
			ownerBound[parameter.Name.Name] = bound[parameter.Name.Name]
		}
	}
	return &methodCallBinding{receiver: value, owner: ownerBound, bound: bound, arguments: args}, nil
}

func (g *gen) specializeMethodTarget(m *methodTarget, binding *methodCallBinding, selections []callUsingSelection) (_ *fnSig, err error) {
	defer func() { err = namedInference(err, parameterNames(m.ownerParams, m.fn.GenericParams), m.fn.ID.Name) }()
	caller := activeGlobals
	structs, ifaces, leave := m.enter()
	defer leave()
	bound := copyEnv(binding.bound)
	ownerBound, err := bindMethodScopeRequirements(m.ownerParams, m.where, binding.owner, structs, ifaces, caller, selections)
	if err != nil {
		return nil, err
	}
	if ownerBound, err = bindStructBounds(m, binding.receiver, ownerBound, caller, selections); err != nil {
		return nil, err
	}
	if err := proveStructAppliedBounds(binding.receiver, ownerBound, binding.applied, caller, selections); err != nil {
		return nil, err
	}
	shadowed := map[string]bool{}
	for _, parameter := range m.fn.GenericParams {
		shadowed[parameter.Name.Name] = true
	}
	for name, typ := range ownerBound {
		if !shadowed[name] {
			bound[name] = typ
		}
	}
	constructors := &constructorCall{
		params: m.fn.GenericParams, signature: ast.SignatureTypes(m.fn.Params, m.fn.ReturnType), structs: structs, ifaces: ifaces,
		caller: caller, site: m.site, evidence: bodyEvidence, selections: selections,
	}
	if err := constructors.scopeConstructors(bound); err != nil {
		return nil, err
	}
	bound, err = bindMethodScopeRequirements(m.fn.GenericParams, m.fn.WhereClause, bound, structs, ifaces, caller, selections)
	if err != nil {
		return nil, err
	}
	// A method's own clause can bound an owner parameter (`fn sort(self: Self)
	// where T: Ord`); the receiver's elements carry that evidence too.
	for name := range ownerBound {
		if !shadowed[name] && name != "Self" {
			ownerBound[name] = bound[name]
		}
	}
	if erased := g.eraseRecursiveMethodBindings(m, bound); erased != nil {
		bound = erased
		for name := range ownerBound {
			if !shadowed[name] {
				ownerBound[name] = bound[name]
			}
		}
	}
	activeGlobals = m.site
	resolved, err := resolveTypeEnv(m.target, structs, ifaces, ownerBound)
	if err != nil {
		return nil, err
	}
	if !resolved.same(binding.receiver) {
		return nil, fmt.Errorf("method receiver changed during specialization")
	}
	resolved.dictionaries = bound["Self"].dictionaries
	bound["Self"] = resolved
	demand, err := m.specDemand(binding.receiver, bound, structs, ifaces)
	if err != nil {
		return nil, err
	}
	full := m.specKey(resolved, bound, nil)
	cached := func(id string) *fnSig { return m.cache[id] }
	sig, id, err := cached(full), full, nil
	if demand != nil {
		sig, id, err = sharedSpec(cached, m.cache, m.specKey(resolved, bound, demand), full, func(id string) (*fnSig, error) {
			return methodTargetSignature(m, resolved, bound, structs, ifaces, id)
		})
	}
	if sig != nil || err != nil {
		return sig, err
	}
	sig, err = methodTargetSignature(m, resolved, bound, structs, ifaces, id)
	if err != nil {
		return nil, err
	}
	m.cache[id] = sig
	m.cache["view:"+full] = sig
	if sig.inferReturn {
		context := *g
		context.structs, context.ifaces = structs, ifaces
		if _, err := context.functionReturn(sig); err != nil {
			delete(m.cache, id)
			delete(m.cache, "view:"+full)
			return nil, err
		}
	}
	noteCaptureRoute(sig, m, binding, bound, caller)
	blanketPending = append(blanketPending, sig)
	return sig, nil
}

func methodTargetSignature(m *methodTarget, value valType, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, id string) (*fnSig, error) {
	parameters := make([]valType, len(m.fn.Params))
	for i, p := range m.fn.Params {
		_, typ, err := paramType(p, structs, value, ifaces, bound)
		if err != nil {
			return nil, err
		}
		parameters[i] = typ
	}
	ret := valType{kind: kindVoid}
	if m.fn.ReturnType != nil {
		typ, err := resolveTypeEnv(m.fn.ReturnType, structs, ifaces, bound)
		if err != nil {
			return nil, err
		}
		ret = valueType(typ)
	}
	own, err := bodyBindings(bound, structs, ifaces, m.fn.GenericParams, m.fn.WhereClause)
	if err == nil {
		own, err = bodyBindings(own, structs, ifaces, m.ownerParams, m.where)
	}
	if err != nil {
		return nil, err
	}
	sig := &fnSig{name: id, jvm: id, params: parameters, ret: ret, desc: methodDesc(parameters, ret), fn: m.fn, self: value, subst: own, inferReturn: m.fn.ReturnType == nil, kernelDelegate: m.kernelNative, whereEvidence: appliedWhereEvidence(bound)}
	if m.site != nil {
		sig.home = m.site.home
	}
	return sig, nil
}

// specKey names m's specialization for receiver and bound; a nil demand keeps
// all evidence.
func (m *methodTarget) specKey(receiver valType, bound map[string]valType, demand *specDemand) string {
	var key strings.Builder
	key.WriteString(m.id)
	key.WriteByte('_')
	key.WriteString(typeKey(receiver))
	keys := make([]string, 0, len(bound))
	for name := range bound {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		key.WriteByte('_')
		key.WriteString(name)
		key.WriteByte('_')
		key.WriteString(demand.key(name, bound[name]))
	}
	return key.String()
}
