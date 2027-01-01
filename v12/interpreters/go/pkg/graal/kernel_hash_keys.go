package graal

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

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
	if len(homes) == 0 {
		return nil, missingKernelKeyInterface(want.name)
	}
	keyComponentHomes(key, structs, homes)
	scope := &pkgScope{}
	for _, name := range sortedKeys(homes) {
		scope.imports = append(scope.imports, homes[name]) // a new scope: nothing reaches it yet
	}
	previous := activeGlobals
	activeGlobals = &globalScope{home: scope}
	defer func() { activeGlobals = previous }()
	defer outsideImportRegions()()
	selected, err := selectTypeInterfaceImplementation(key, want, structs)
	if err != nil && len(homes) > 1 {
		// Several packages implement it and no caller chose one: a map that
		// keeps a choice (§10.3.6) runs the code made for that choice instead.
		return nil, missingKernelKeyInterface(want.name)
	}
	return selected, err
}

// keyComponentHomes adds the packages that implement interfaces for the types
// a generic key is built from. `impl Hash for HashMap K V where K: Hash` is
// the kernel's, but the implementation for K belongs to K's package.
func keyComponentHomes(key valType, structs map[string]*structLayout, homes map[string]*pkgScope) {
	parts := patternAlternatives(key)
	if layout := structs[key.class]; key.kind == kindStruct && layout != nil {
		parts = nominalArguments(key, layout)
	} else if key.kind == kindArray && key.elem != nil {
		parts = []valType{*key.elem}
	} else if !comparisonOutcome(key) {
		return
	}
	for _, part := range parts {
		for _, layout := range implementationLayoutsFor(part, structs) {
			for _, method := range layout.methodImpls {
				impl := method.iface.implementation
				if impl != nil && !impl.private && impl.name == "" && impl.site != nil && impl.site.home != nil {
					homes[impl.site.home.full] = impl.site.home
				}
			}
		}
		keyComponentHomes(part, structs, homes)
	}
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

// keyHashSource hashes an array key as the kernel's `impl Hash for
// Array T` does (length, then each element), one loop per nesting level.
func keyHashSource(depth int) string {
	if depth == 0 {
		return "state:=KernelHasher.new();Hash.hash(key,state);state.finish()"
	}
	var b strings.Builder
	b.WriteString("state:=KernelHasher.new();l0:=key\n")
	for level := 0; level < depth; level++ {
		fmt.Fprintf(&b, "n%[1]d:=l%[1]d.len();state.write_i32(n%[1]d as i32);i%[1]d:=0\nwhile i%[1]d<n%[1]d {\n", level)
		if level+1 < depth {
			fmt.Fprintf(&b, "l%d:=l%d.read_slot(i%d)\n", level+1, level, level)
		} else {
			fmt.Fprintf(&b, "Hash.hash(l%d.read_slot(i%d),state)\n", level, level)
		}
	}
	for level := depth - 1; level >= 0; level-- {
		fmt.Fprintf(&b, "i%d+=1\n}\n", level)
	}
	b.WriteString("state.finish()")
	return b.String()
}

// keyEqualitySource compares array keys element by element, as the kernel's
// `impl Eq for Array T` does; leaf compares two innermost elements.
func keyEqualitySource(depth int, leaf string) string {
	if depth == 0 {
		return strings.NewReplacer("$a", "stored", "$b", "query").Replace(leaf)
	}
	var b strings.Builder
	b.WriteString("\na0:=stored;b0:=query\n")
	for level := 0; level < depth; level++ {
		fmt.Fprintf(&b, "n%[1]d:=a%[1]d.len()\nif n%[1]d!=b%[1]d.len() { return false }\ni%[1]d:=0\nwhile i%[1]d<n%[1]d {\n", level)
		if level+1 < depth {
			fmt.Fprintf(&b, "a%[2]d:=a%[1]d.read_slot(i%[1]d);b%[2]d:=b%[1]d.read_slot(i%[1]d)\n", level, level+1)
		} else {
			x, y := fmt.Sprintf("a%[1]d.read_slot(i%[1]d)", level), fmt.Sprintf("b%[1]d.read_slot(i%[1]d)", level)
			fmt.Fprintf(&b, "if !(%s) { return false }\n", strings.NewReplacer("$a", x, "$b", y).Replace(leaf))
		}
	}
	for level := depth - 1; level >= 0; level-- {
		fmt.Fprintf(&b, "i%d+=1\n}\n", level)
	}
	b.WriteString("true\n")
	return b.String()
}

// hashKeyEquality selects how keys of type key compare: an Eq implementation,
// the union rule over the members' Eq, or none (only hashing is possible).
func hashKeyEquality(key valType, want *ifaceLayout, structs map[string]*structLayout) (dictionary *ifaceLayout, evidence []*ifaceLayout, structural bool, err error) {
	dictionary, err = kernelKeyDictionary(key, want, structs)
	var missing missingKernelKeyInterface
	if err != nil && errors.As(err, &missing) {
		if evidence, structural := unionKeyEquality(key, want, structs); structural {
			return nil, evidence, true, nil
		}
	}
	return dictionary, nil, false, err
}

func (g *gen) customHashKeyOps(key valType, at ast.Node) (string, error) {
	if kernelHashScope == nil {
		return "", g.fail(at, "custom hash keys require the canonical kernel")
	}
	hashIface, eqIface := kernelHashScope.ifaces["Hash"], kernelHashScope.ifaces["Eq"]
	if hashIface == nil || eqIface == nil {
		return "", g.fail(at, "canonical Hash and Eq interfaces are unavailable")
	}
	// Graal stores arrays natively without the kernel's Array Hash and Eq
	// (withholdKernelArrayEquality); an array key hashes and compares its
	// innermost elements through their implementations.
	element, depth := key, 0
	for element.kind == kindArray && element.elem != nil {
		element, depth = *element.elem, depth+1
	}
	missingKey := func(err error) (string, error) {
		var missing missingKernelKeyInterface
		if errors.As(err, &missing) {
			return "", err
		}
		return "", g.fail(at, "hash key %s: %v", key, err)
	}
	hashDictionary, err := kernelKeyDictionary(element, hashIface, g.structs)
	if err != nil {
		return missingKey(err)
	}
	eqDictionary, memberProofs, structural, err := hashKeyEquality(element, eqIface, g.structs)
	var missing missingKernelKeyInterface
	if err != nil && !errors.As(err, &missing) {
		return missingKey(err)
	}
	hasEquality := err == nil
	leaf := "Eq.eq($a,$b)"
	if structural {
		leaf = "$a == $b" // The union rule (spec 14.1.5).
	}
	hashSource, equality := keyHashSource(depth), keyEqualitySource(depth, leaf)
	evidence := append([]*ifaceLayout{hashDictionary}, memberProofs...)
	if eqDictionary != nil {
		evidence = append(evidence, eqDictionary)
	}
	// A map finds a key only through the adapter that stored it, so code that
	// knows more of the key (`K: Hash + Eq + Clone`) has the same one.
	id := typeKey(key)
	for _, proof := range evidence {
		id += "$" + implementationIdentity(proof)
	}
	if depth == 0 {
		key.dictionaries = []*ifaceLayout{hashDictionary}
		if eqDictionary != nil {
			key.dictionaries = append(key.dictionaries, eqDictionary)
		}
		if !structural {
			evidence = nil
		}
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
	module, err := moduleParser.ParseModule([]byte("fn hash_key(key:Key)->u64 {\n" + hashSource + "\n}\nfn equal_keys(stored:Key,query:Key)->bool {" + equality + "}"))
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
			if !hasEquality {
				signatures = append(signatures, nil)
				continue
			}
			params, ret = []valType{key, key}, boolType()
		}
		name := fmt.Sprintf("hash_key_%x_%d", digest[:16], index)
		sig := &fnSig{name: name, jvm: name, fn: definition, params: params, ret: ret, desc: methodDesc(params, ret), subst: map[string]valType{"Key": key}, home: kernelHashScope, whereEvidence: evidence}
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
