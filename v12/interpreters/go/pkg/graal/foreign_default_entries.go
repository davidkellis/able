package graal

import (
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

type foreignDefaultEntry struct {
	class string
	key   string
	proof string
}

var foreignDefaultEntries map[string]foreignDefaultEntry

func foreignDefaultEntryKey(bridge string, method ifaceMethod) string {
	return bridge + "\n" + interfaceMethodJVM(method) + methodDesc(method.params, method.ret)
}

// Prepare while source sites and generated dependencies are still open. A
// missing optional entry leaves the existing checked native-slot path intact.
func (g *gen) prepareForeignDefaults() error {
	foreignDefaultEntries = map[string]foreignDefaultEntry{}
	bridges := make([]string, 0, len(foreignInterfaceBridges))
	for class := range foreignInterfaceBridges {
		bridges = append(bridges, class)
	}
	sort.Strings(bridges)
	for _, bridge := range bridges {
		spec := foreignInterfaceBridges[bridge]
		iface := allIfaces[spec.target.class]
		if iface == nil {
			continue
		}
		for _, slot := range interfaceBridgeSlots(iface) {
			if slot.specialization == "" || slot.selfRet || !foreignDefaultNative(slot.ret) {
				continue
			}
			eligible := true
			for _, param := range slot.params {
				eligible = eligible && foreignDefaultNative(param)
			}
			if !eligible {
				continue
			}
			for _, template := range slot.owner.genericMethods {
				if template.name != slot.name {
					continue
				}
				proof := foreignDefaultProof(template)
				if proof == "" {
					continue
				}
				key := foreignDefaultEntryKey(bridge, slot)
				class := "able/prog/ForeignDefault_" + foreignIdentity([]string{key, proof})[:24]
				body, err := g.emitForeignDefaultClass(class, bridge, spec.target, template, slot)
				if err != nil {
					// Closed forwarding instantiation can still fail a concrete
					// type check. Do not reject a consumer of a producer override.
					continue
				}
				foreignDefaultEntries[key] = foreignDefaultEntry{class, foreignDefaultKey(template), proof}
				lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
			}
		}
	}
	return nil
}

func (g *gen) emitForeignDefaultClass(class, bridge string, receiver valType, template, slot ifaceMethod) ([]byte, error) {
	definition := ast.NewFunctionDefinition(template.sig.Name, template.sig.Params, template.sig.DefaultImpl,
		template.sig.ReturnType, nil, nil, false, false)
	sourceOrigins[definition] = sourceFile(template.sig, template.owner.declaration)
	subst := mergeSubst(template.ifaceSubst, slot.methodSubst)
	subst["Self"] = receiver
	params := append([]valType{{kind: kindStruct, class: foreignViewClass}}, slot.params...)
	sig := &fnSig{name: slot.name, jvm: "invoke", fn: definition, home: template.owner.home, self: receiver,
		params: params, ret: slot.ret, subst: subst, defaultIface: allIfaces[receiver.class], defaultOwner: template.owner, desc: methodDesc(params, slot.ret)}
	pool := newConstPool()
	body, err := g.emitForeignDefaultBody(pool, sig, template, allIfaces[receiver.class])
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{body}}).bytes(), nil
}

func foreignDefaultRequest(bridge string, slot ifaceMethod) []string {
	entry, exists := foreignDefaultEntries[foreignDefaultEntryKey(bridge, slot)]
	if !exists {
		return []string{"", "", ""}
	}
	return []string{entry.key, entry.proof, strings.ReplaceAll(entry.class, "/", ".")}
}
