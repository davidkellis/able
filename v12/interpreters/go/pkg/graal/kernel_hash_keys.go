package graal

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"sort"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

var kernelHashScope *pkgScope
var kernelHashAdapters map[string]string

type missingKernelKeyInterface string

func (name missingKernelKeyInterface) Error() string {
	return "missing key implementation of " + string(name)
}

// Kernel map dispatch operates on the key's exported capabilities, as the Go
// kernel does. Private proofs require an already captured dictionary. Ordinary
// source method visibility remains governed by the defining package.
func kernelKeyDictionary(key valType, want *ifaceLayout, structs map[string]*structLayout) (*ifaceLayout, error) {
	if key.kind == kindInterface {
		if owner := allIfaces[key.class]; owner != nil && interfaceProvides(owner, want.className) {
			return owner, nil
		}
	}
	for _, dictionary := range key.dictionaries {
		if interfaceProvides(dictionary, want.className) {
			return dictionary, nil
		}
	}
	if err := ensureInterfaceImpls(key, structs); err != nil {
		return nil, err
	}
	homes := map[string]*pkgScope{}
	for _, layout := range implementationLayoutsFor(key, structs) {
		for _, method := range layout.methodImpls {
			impl := method.iface.implementation
			if impl != nil && !impl.private && impl.name == "" && impl.site != nil && impl.site.home != nil && interfaceProvides(method.iface, want.className) {
				homes[impl.site.home.full] = impl.site.home
			}
		}
	}
	names := make([]string, 0, len(homes))
	for name := range homes {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) == 0 {
		return nil, missingKernelKeyInterface(want.name)
	}
	scope := &pkgScope{}
	for _, name := range names {
		scope.imports = append(scope.imports, homes[name])
	}
	previous := activeGlobals
	activeGlobals = &globalScope{home: scope}
	defer func() { activeGlobals = previous }()
	return selectTypeInterfaceImplementation(key, want, structs)
}

// unionKeyEquality reports whether a union key compares by its members
// (spec 14.1.5) and returns the members' Eq implementations, which the kernel's
// key comparison uses as evidence.
func unionKeyEquality(key valType, want *ifaceLayout, structs map[string]*structLayout) ([]*ifaceLayout, bool) {
	if !comparisonOutcome(key) {
		return nil, false
	}
	var evidence []*ifaceLayout
	for _, member := range patternAlternatives(key) {
		if member.kind == kindNil {
			continue
		}
		if comparisonOutcome(member) {
			return nil, false
		}
		dictionary, err := kernelKeyDictionary(member, want, structs)
		if err != nil {
			return nil, false
		}
		evidence = append(evidence, dictionary)
	}
	return evidence, true
}

func (g *gen) customHashKeyOps(key valType, at ast.Node) (string, error) {
	if kernelHashScope == nil {
		return "", g.fail(at, "custom hash keys require the canonical kernel")
	}
	key.dictionaries = append([]*ifaceLayout(nil), key.dictionaries...)
	var structural []*ifaceLayout
	structuralEq := false
	for _, name := range []string{"Hash", "Eq"} {
		want := kernelHashScope.ifaces[name]
		if want == nil {
			return "", g.fail(at, "canonical %s interface is unavailable", name)
		}
		dictionary, err := kernelKeyDictionary(key, want, g.structs)
		if err != nil {
			var missing missingKernelKeyInterface
			if errors.As(err, &missing) {
				if name == "Hash" {
					return "", err
				}
				// A union compares by its members (spec 14.1.5); otherwise Eq
				// is needed only when comparing matching hashes.
				structural, structuralEq = unionKeyEquality(key, want, g.structs)
				break
			}
			return "", g.fail(at, "hash key %s: %v", typeKey(key), err)
		}
		key.dictionaries = append(key.dictionaries, dictionary)
	}
	id := typeKey(key) + dictionarySpecKey(key)
	equality := "Eq.eq(stored,query)"
	if structuralEq {
		id += "$structural"
		equality = "stored == query"
	}
	if class := kernelHashAdapters[id]; class != "" {
		return class, nil
	}
	digest := sha256.Sum256([]byte(id))
	class := fmt.Sprintf("able/prog/HashKey_%x", digest[:16])
	kernelHashAdapters[id] = class
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		return "", err
	}
	defer moduleParser.Close()
	module, err := moduleParser.ParseModule([]byte(`fn hash_key(key:Key)->u64 {
 state:=KernelHasher.new();Hash.hash(key,state);state.finish()
}
fn equal_keys(stored:Key,query:Key)->bool {` + equality + `}`))
	if err != nil {
		return "", err
	}
	var signatures []*fnSig
	for index, statement := range module.Body {
		definition, ok := statement.(*ast.FunctionDefinition)
		if !ok {
			continue
		}
		params, ret := []valType{key}, integerType(64, true)
		if index == 1 {
			found := structuralEq
			for _, dictionary := range key.dictionaries {
				found = found || interfaceProvides(dictionary, kernelHashScope.ifaces["Eq"].className)
			}
			if !found {
				signatures = append(signatures, nil)
				continue
			}
			params, ret = []valType{key, key}, boolType()
		}
		name := fmt.Sprintf("hash_key_%x_%d", digest[:16], index)
		sig := &fnSig{name: name, jvm: name, fn: definition, params: params, ret: ret, desc: methodDesc(params, ret), subst: map[string]valType{"Key": key}, home: kernelHashScope}
		if index == 1 && structuralEq {
			sig.whereEvidence = structural
		}
		signatures = append(signatures, sig)
		blanketPending = append(blanketPending, sig)
	}
	body, err := emitHashKeyClass(class, key, signatures)
	if err != nil {
		return "", err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	return class, nil
}

func emitHashKeyClass(class string, key valType, signatures []*fnSig) ([]byte, error) {
	pool := newConstPool()
	var methods []methodInfo
	finish := func(a *assembler, access uint16, name, desc string) error {
		method, err := a.finish(access, name, desc)
		methods = append(methods, method)
		return err
	}
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.retV()
	if err := finish(a, 0x0001, "<init>", "()V"); err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.newObject(class)
	a.dup()
	a.invoke(0xb7, class, "<init>", "()V", true)
	a.putstatic(class, "INSTANCE", "L"+class+";")
	a.retV()
	if err := finish(a, 0x0008, "<clinit>", "()V"); err != nil {
		return nil, err
	}
	for i, sig := range signatures {
		a = newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		context := &gen{a: a}
		if sig == nil {
			a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/Object"})
			a.noteLocal(2, vinfo{kind: vtObject, class: "java/lang/Object"})
			a.ldcString(kernelKeyTypeName(key))
			a.invoke(0xb8, hashStorageClass, "missingEquality", "(Ljava/lang/String;)Z", false)
			a.ireturn()
			if err := finish(a, 0x0001, "equal", "(Ljava/lang/Object;Ljava/lang/Object;)Z"); err != nil {
				return nil, err
			}
			continue
		}
		for index := range sig.params {
			a.noteLocal(index+1, vinfo{kind: vtObject, class: "java/lang/Object"})
			a.aload(index + 1)
			context.unbox(key)
		}
		a.invoke(0xb8, programClass, sig.jvm, sig.desc, false)
		name, desc := "hash", "(Ljava/lang/Object;)J"
		if i == 0 {
			a.lreturn()
		} else {
			name, desc = "equal", "(Ljava/lang/Object;Ljava/lang/Object;)Z"
			a.ireturn()
		}
		if err := finish(a, 0x0001, name, desc); err != nil {
			return nil, err
		}
	}
	return (&classImage{name: class, super: "java/lang/Object", interfaces: []string{hashOpsClass}, fields: []fieldInfo{{access: 0x0019, name: "INSTANCE", desc: "L" + class + ";"}}, methods: methods, pool: pool}).bytes(), nil
}

func kernelKeyTypeName(key valType) string {
	if layout := allStructs[key.class]; layout != nil {
		return layout.name
	}
	if key.kind == kindNil {
		return "nil"
	}
	return typeKey(key)
}
