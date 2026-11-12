package graal

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

const interfaceDemandsPath = "META-INF/able-jvm-interface-demands"

type interfaceDemand struct {
	Family string              `json:"family"`
	Args   []dynamicGlobalType `json:"args,omitempty"`
	Method string              `json:"method"`
	Types  []dynamicGlobalType `json:"types"`
}

type interfaceDemandFile struct {
	Version int               `json:"version"`
	Methods []interfaceDemand `json:"methods"`
}

var incomingInterfaceDemands []interfaceDemand

func readInterfaceDemands(path string) ([]interfaceDemand, error) {
	if path == "" {
		return nil, nil
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file interfaceDemandFile
	if err := json.Unmarshal(body, &file); err != nil {
		return nil, fmt.Errorf("invalid interface demands: %w", err)
	}
	if file.Version != 1 {
		return nil, fmt.Errorf("invalid interface demand version %d", file.Version)
	}
	return file.Methods, nil
}

// Requests instantiate the producer's existing slot. They never import a
// consumer implementation or replace an override with a consumer default.
func applyInterfaceDemands(filename string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	for _, demand := range incomingInterfaceDemands {
		seen := map[*ifaceLayout]bool{}
		for _, iface := range allIfaces {
			if iface.origin != nil || iface.home == nil || seen[iface] || foreignInterfaceFamily(iface) != demand.Family || len(iface.args) != len(demand.Args) {
				continue
			}
			seen[iface] = true
			matches := true
			for i, arg := range iface.args {
				matches = matches && foreignTypeIdentity(arg, map[string]bool{}) == demand.Args[i].Identity
			}
			if !matches {
				continue
			}
			if err := applyInterfaceDemand(filename, iface, demand, structs, ifaces); err != nil {
				return err
			}
		}
	}
	return nil
}

func applyInterfaceDemand(filename string, iface *ifaceLayout, demand interfaceDemand, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	previous := currentTypes()
	defer previous.activate()
	iface.home.types.activate()
	for _, method := range iface.genericMethods {
		if method.name != demand.Method || len(method.typeParams) != len(demand.Types) {
			continue
		}
		// Constraint evidence is not a type identity. Until its transport is
		// implemented, do not silently resolve a consumer's proof in this scope.
		if len(method.constraints) != 0 || len(method.dependentBounds) != 0 {
			return nil
		}
		bound := map[string]valType{}
		for i, name := range method.typeParams {
			typ, err := demand.Types[i].restore(iface.home)
			if err != nil {
				// Another consumer may use a nominal argument unavailable in
				// this artifact. Keep the request for a later compilation, but
				// do not make unrelated package acquisition fail eagerly.
				return nil
			}
			bound[name] = typ
		}
		state := &specState{file: filename, specs: allFunctionSpecs, structs: structs, ifaces: ifaces}
		if _, err := state.materializeMethod(method, bound); err != nil {
			return err
		}
		blanketPending = append(blanketPending, state.fresh...)
	}
	return nil
}

func interfaceDemandMetadata() []byte {
	unique := map[string]interfaceDemand{}
	add := func(demand interfaceDemand) {
		body, _ := json.Marshal(demand)
		unique[string(body)] = demand
	}
	for _, demand := range incomingInterfaceDemands {
		add(demand)
	}
	for _, iface := range allIfaces {
		for _, spec := range iface.specialized {
			if spec.concrete.staticOnly || len(spec.tmpl.constraints) != 0 || len(spec.tmpl.dependentBounds) != 0 {
				continue
			}
			demand := interfaceDemand{Family: foreignInterfaceFamily(spec.tmpl.owner), Method: spec.tmpl.name}
			valid := true
			for _, arg := range spec.tmpl.owner.args {
				valid = valid && dictionarySpecKey(arg) == ""
				demand.Args = append(demand.Args, describeDynamicGlobalType(arg))
			}
			for _, name := range spec.tmpl.typeParams {
				typ := spec.bound[name]
				valid = valid && dictionarySpecKey(typ) == ""
				demand.Types = append(demand.Types, describeDynamicGlobalType(typ))
			}
			if valid {
				add(demand)
			}
		}
	}
	keys := make([]string, 0, len(unique))
	for key := range unique {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	file := interfaceDemandFile{Version: 1}
	for _, key := range keys {
		file.Methods = append(file.Methods, unique[key])
	}
	body, _ := json.Marshal(file)
	return body
}
