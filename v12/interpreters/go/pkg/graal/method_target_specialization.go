package graal

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) bindMethodTarget(m *methodTarget, value valType, bound map[string]valType, args []ast.Expression, explicit []ast.TypeExpression, methodSeeds ...map[string]valType) (*fnSig, error) {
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
	caller := activeGlobals
	structs, ifaces, leave := m.enter()
	defer leave()
	for _, parameter := range m.ownerParams {
		if _, ok := ownerBound[parameter.Name.Name]; !ok {
			ownerBound[parameter.Name.Name] = bound[parameter.Name.Name]
		}
	}
	ownerBound, err := bindMethodScopeRequirements(m.ownerParams, m.where, ownerBound, structs, ifaces, caller)
	if err != nil {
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
	bound, err = bindMethodScopeRequirements(m.fn.GenericParams, m.fn.WhereClause, bound, structs, ifaces, caller)
	if err != nil {
		return nil, err
	}
	activeGlobals = m.site
	resolved, err := resolveTypeEnv(m.target, structs, ifaces, ownerBound)
	if err != nil {
		return nil, err
	}
	if !resolved.same(value) {
		return nil, fmt.Errorf("method receiver changed during specialization")
	}
	resolved.dictionaries = bound["Self"].dictionaries
	value = resolved
	bound["Self"] = value
	var key strings.Builder
	key.WriteString(m.id)
	key.WriteByte('_')
	key.WriteString(typeKey(value))
	keys := make([]string, 0, len(bound))
	for name := range bound {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		key.WriteByte('_')
		key.WriteString(name)
		key.WriteByte('_')
		key.WriteString(typeKey(bound[name]))
		key.WriteString(dictionarySpecKey(bound[name]))
	}
	id := key.String()
	if sig := m.cache[id]; sig != nil {
		return sig, nil
	}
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
	sig := &fnSig{name: id, jvm: id, params: parameters, ret: ret, desc: methodDesc(parameters, ret), fn: m.fn, self: value, subst: bound, inferReturn: m.fn.ReturnType == nil, kernelDelegate: m.kernelNative}
	if m.site != nil {
		sig.home = m.site.home
	}
	m.cache[id] = sig
	if sig.inferReturn {
		context := *g
		context.structs, context.ifaces = structs, ifaces
		if _, err := context.functionReturn(sig); err != nil {
			delete(m.cache, id)
			return nil, err
		}
	}
	blanketPending = append(blanketPending, sig)
	return sig, nil
}
