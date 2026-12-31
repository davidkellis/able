package graal

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// A union value has the interfaces that all its members have (§10.2.8). Such
// an implementation is made when it is first asked for: each method calls the
// same method of the member that is held. An implementation written or derived
// for the union, or for one that contains it, comes first.

// followedUnions are the implementations made, per value type and interface;
// followingUnions are those being decided. The implementations of one
// interface for one union, which differ in the evidence for its members, are a
// family: a value has the one of its own evidence. The value in followingUnions
// tells whether the decision came back to itself.
var followedUnions map[string]*ifaceLayout
var followingFamilies map[string]*interfaceImplTemplate
var followingUnions map[string]bool
var unfollowedUnions map[string]uint64 // no such implementation, as of a generation

func resetFollowedUnions() {
	followedUnions, followingUnions, unfollowedUnions = nil, nil, nil
	followingFamilies, waitingUnions = nil, nil
}

// followedMembers lists the members of a union whose interfaces its values
// have. `?T` and `!T` have none: nil and errors are handled first.
func followedMembers(value valType) []valType {
	if value.kind != kindUnion {
		return nil
	}
	members := patternAlternatives(value)
	if len(members) < 2 {
		return nil
	}
	for _, member := range members {
		switch member.kind {
		case kindNil, kindNever, kindDyn, kindFieldValue:
			return nil
		case kindInterface:
			if member.class == errorClass {
				return nil
			}
		}
	}
	return members
}

// interfaceFollowsMembers reports an interface whose methods all have Self
// only as their receiver and as their whole result. The language's equality, order and Error have their
// own rules for unions.
func interfaceFollowsMembers(iface *ifaceLayout) bool {
	if iface == nil || iface.className == errorClass || iface.composite || len(iface.methods)+len(iface.genericMethods) == 0 {
		return false
	}
	if _, arity := interfaceConstructor(iface); arity != 0 {
		return false
	}
	switch iface.name {
	case "PartialEq", "PartialOrd", "Eq", "Ord":
		return false // the kernel's: a program's own is `Ord$own` here (package shadow)
	}
	if ifaceExtends(iface.className, errorClass) {
		return false
	}
	for _, methods := range [][]ifaceMethod{iface.methods, iface.genericMethods} {
		for _, method := range methods {
			if method.specialization == "" && !methodFollowsMembers(method) {
				return false
			}
		}
	}
	return true
}

func methodFollowsMembers(method ifaceMethod) bool {
	if method.static || method.staticOnly || method.sig == nil || len(method.sig.Params) == 0 {
		return false
	}
	owner := method.owner
	for _, parameter := range method.sig.Params[1:] {
		if containsInterfaceSelf(paramTypeExpr(parameter), owner) {
			return false
		}
	}
	if containsInterfaceSelf(method.sig.ReturnType, owner) && !interfaceSelfType(method.sig.ReturnType, owner) {
		return false
	}
	for _, clause := range method.sig.WhereClause {
		if clause != nil && containsInterfaceSelf(clause.TypeParam, owner) {
			return false
		}
	}
	return true
}

func followsMembers(iface *ifaceLayout) bool {
	return iface != nil && iface.implementation != nil && iface.implementation.follows
}

// followUnionMembers makes the implementation of want that value has through
// its members, and reports whether it has one.
func followUnionMembers(value valType, want *ifaceLayout, structs map[string]*structLayout) (bool, error) {
	members := followedMembers(value)
	if members == nil || !interfaceFollowsMembers(want) || want.className == "" {
		return false, nil
	}
	key := implementationEligibilityKey(value) + implementationContractKey(want)
	if structBoundCheck > 0 {
		key += ":bound" // sees every implementation
	}
	if followedUnions[key] != nil {
		return true, nil
	}
	if generation, known := unfollowedUnions[key]; known && generation == implementationGeneration {
		return false, nil
	}
	if _, deciding := followingUnions[key]; deciding {
		followingUnions[key] = true
		implementationTransients++
		return false, nil
	}
	if followingUnions == nil {
		followingUnions, followedUnions, unfollowedUnions = map[string]bool{}, map[string]*ifaceLayout{}, map[string]uint64{}
		followingFamilies = map[string]*interfaceImplTemplate{}
	}
	followingUnions[key] = false
	implementationGuards[implementationGuard{"follow:", key}]++ // what is found meanwhile holds for now
	defer func() {
		delete(followingUnions, key)
		delete(implementationGuards, implementationGuard{"follow:", key})
	}()
	transients := implementationTransients
	bound, err := provenMembers(members, want, structs)
	if err != nil {
		if followingUnions[key] || transients != implementationTransients && len(implementationGuards) == 1 {
			return followRecursiveUnion(key, value, members, want, structs)
		}
		if transients == implementationTransients {
			unfollowedUnions[key] = implementationGeneration
		} else {
			waitingUnions = append(waitingUnions, waitingUnion{value: value, want: want, structs: structs, types: currentTypes()})
		}
		return false, nil
	}
	target := value
	target.dictionaries = nil
	if layout := unionValueLayout(value); layout != nil && len(layout.variants) == len(bound) {
		target.variants = bound
	}
	// Two packages that see the same implementations of the members share one.
	made := "made:" + typeKey(target) + dictionarySpecKey(target) + implementationContractKey(want)
	dictionary := followedUnions[made]
	if dictionary == nil {
		if dictionary, _, err = followingImplementation(target, want, bound, structs); err != nil {
			return false, err
		}
		followedUnions[made] = dictionary
	}
	followedUnions[key] = dictionary
	dictionary.implementation.family.selections[implementationEligibilityKey(value)] = dictionary
	return true, nil
}

// waitingUnion is a question that met one in progress. It is asked again when
// that one is answered.
type waitingUnion struct {
	value   valType
	want    *ifaceLayout
	structs map[string]*structLayout
	types   typeScope
}

var waitingUnions []waitingUnion

// followWaitingUnions reports whether one of them has its implementation now.
func followWaitingUnions() (bool, error) {
	defer currentTypes().activate()
	waiting := waitingUnions
	waitingUnions = nil
	made := false
	for _, question := range waiting {
		question.types.activate()
		known := len(followedUnions)
		follows, err := followUnionMembers(question.value, question.want, question.structs)
		if err != nil {
			return false, err
		}
		made = made || follows && len(followedUnions) > known
	}
	waitingUnions = nil // What still waits has no answer without a new implementation.
	return made, nil
}

func provenMembers(members []valType, want *ifaceLayout, structs map[string]*structLayout) ([]valType, error) {
	bound := make([]valType, len(members))
	for i, member := range members {
		var err error
		if bound[i], err = bindConstraintDictionaries(member, []string{want.className}, structs, allIfaces); err != nil {
			return nil, err
		}
		for _, dictionary := range bound[i].dictionaries {
			if interfaceProvides(dictionary, want.className) && servesWholeUnion(dictionary, members) {
				return nil, fmt.Errorf("%s has %s only as a member of a union", member, want.name)
			}
		}
	}
	return bound, nil
}

// servesWholeUnion reports an implementation written for a union with all
// these members. It is the union's own, which its members merely share.
func servesWholeUnion(dictionary *ifaceLayout, members []valType) bool {
	target := implementationTarget(dictionary)
	return target.kind == kindUnion && !slices.ContainsFunc(members, func(member valType) bool { return !unionTargetContains(target, member) })
}

// followRecursiveUnion decides about a union whose member contains the union,
// as in `Json = String | Array Json` with an implementation for an Array of
// elements that have one. The union has it unless a member lacks it although
// the union is taken to have it. Members that fail without that question are
// asked first, so that it is rarely taken in vain.
func followRecursiveUnion(key string, value valType, members []valType, want *ifaceLayout, structs map[string]*structLayout) (bool, error) {
	for _, member := range members {
		transients := implementationTransients
		if _, err := provenMembers([]valType{member}, want, structs); err != nil && transients == implementationTransients {
			return false, nil
		}
	}
	target := value
	target.dictionaries = nil
	dictionary, fns, err := followingImplementation(target, want, members, structs)
	if err != nil {
		return false, err
	}
	selections, evidence := dictionary.implementation.family.selections, implementationEligibilityKey(value)
	followedUnions[key], selections[evidence] = dictionary, dictionary
	bound, err := provenMembers(members, want, structs)
	if err != nil {
		delete(followedUnions, key)
		delete(selections, evidence)
		dictionary.implementation.withdrawn = true
		blanketPending = slices.DeleteFunc(blanketPending, func(fn *fnSig) bool {
			for _, typ := range fn.subst {
				if carriesDictionary(typ, dictionary) {
					return true
				}
			}
			return slices.Contains(fns, fn)
		})
		implementationGeneration++
		unfollowedUnions[key] = implementationGeneration
		return false, nil
	}
	for _, fn := range fns {
		for i, member := range bound {
			fn.subst[fmt.Sprintf("$Member_%d", i)] = member
		}
	}
	return true, nil
}

// followingImplementation lowers `impl want for value` in the interface's own
// package. The types it names are bound to these names, evidence included.
func followingImplementation(target valType, want *ifaceLayout, members []valType, structs map[string]*structLayout) (*ifaceLayout, []*fnSig, error) {
	template := want
	if want.template != nil {
		template = want.template
	}
	subst := map[string]valType{"$Union": target, "$Interface": {kind: kindInterface, class: want.className, arguments: want.args}, "Self": target}
	for i, member := range members {
		subst[fmt.Sprintf("$Member_%d", i)] = member
	}
	impl := &ast.ImplementationDefinition{InterfaceName: ast.ID(want.name), TargetType: ast.Ty("$Union"), Derived: true}
	for i, argument := range want.args {
		name := fmt.Sprintf("$Argument_%d", i)
		subst[name] = argument
		impl.InterfaceArgs = append(impl.InterfaceArgs, ast.Ty(name))
	}
	previous := currentTypes()
	defer previous.activate()
	ifaces := map[string]*ifaceLayout{}
	filename := kernelPackage
	if home := want.home; home != nil {
		home.types.activate()
		structs, ifaces, filename = home.structs, home.ifaces, home.full
	} else {
		for class, layout := range allIfaces { // a program of one package
			ifaces[class] = layout
			if layout.template == nil {
				ifaces[layout.name] = layout
			}
		}
	}
	for _, method := range slices.Concat(want.methods, want.genericMethods) {
		if method.specialization != "" {
			continue
		}
		impl.Definitions = append(impl.Definitions, followingMethod(method, len(members), subst))
	}
	for _, name := range slices.Sorted(maps.Keys(subst)) {
		if name != "Self" {
			impl.GenericParams = append(impl.GenericParams, ast.GenericParam(name))
		}
	}
	// The identity depends on what is implemented, not on when it was asked.
	digest := sha256.Sum256([]byte(want.className + ":" + typeKey(target)))
	index := 1<<40 | int(binary.BigEndian.Uint32(digest[:4]))
	fns, dictionary, err := collectConcreteImpl(filename, impl, template, index, structs, ifaces, subst, "")
	if err != nil {
		return nil, nil, err
	}
	dictionary.implementation.follows = true
	family := typeKey(target) + implementationContractKey(want)
	if followingFamilies[family] == nil {
		followingFamilies[family] = &interfaceImplTemplate{definition: impl, iface: template, home: want.home, selections: map[string]*ifaceLayout{}}
	}
	dictionary.implementation.family = followingFamilies[family]
	for _, fn := range fns {
		if fn.home == nil {
			fn.home = want.home
		}
	}
	blanketPending = append(blanketPending, fns...)
	unscannedImplementations = true
	implementationGeneration++
	return dictionary, fns, nil
}

// followingMethod is method with the body
// `self match { case member: $Member_0 => $Interface.method(member, ...), ... }`.
func followingMethod(method ifaceMethod, members int, subst map[string]valType) *ast.FunctionDefinition {
	params := []*ast.FunctionParameter{ast.Param("$self", ast.Ty("Self"))}
	var arguments []ast.Expression
	for i, parameter := range method.sig.Params[1:] {
		name := fmt.Sprintf("$argument_%d", i)
		typ := paramTypeExpr(parameter)
		if !method.generic {
			label := fmt.Sprintf("$Type_%s_%d", method.name, i)
			subst[label] = method.params[i]
			typ = ast.Ty(label)
		}
		params = append(params, ast.Param(name, typ))
		arguments = append(arguments, ast.ID(name))
	}
	result := method.sig.ReturnType
	if interfaceSelfType(result, method.owner) {
		result = ast.Ty("Self") // The member's Self is a value of the union.
	} else if !method.generic && result != nil {
		label := fmt.Sprintf("$Type_%s", method.name)
		subst[label] = method.ret
		result = ast.Ty(label)
	}
	if method.generic {
		for name, typ := range method.ifaceSubst {
			if _, bound := subst[name]; !bound {
				subst[name] = typ
			}
		}
	}
	var clauses []*ast.MatchClause
	for i := range members {
		member := fmt.Sprintf("$member_%d", i)
		call := ast.CallExpr(ast.Member(ast.ID("$Interface"), method.name), append([]ast.Expression{ast.ID(member)}, arguments...)...)
		for _, parameter := range method.sig.GenericParams {
			call.TypeArguments = append(call.TypeArguments, ast.Ty(parameter.Name.Name))
		}
		clauses = append(clauses, ast.Mc(ast.TypedP(ast.ID(member), ast.Ty(fmt.Sprintf("$Member_%d", i))), call))
	}
	return ast.NewFunctionDefinition(ast.ID(method.name), params, ast.Block(ast.Match(ast.ID("$self"), clauses...)), result,
		method.sig.GenericParams, method.sig.WhereClause, false, false)
}

// followUnionMethod makes the implementations of the interfaces common to the
// members of value that have a method called name, and reports whether there
// are any.
func followUnionMethod(value valType, name string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (bool, error) {
	members := followedMembers(value)
	if members == nil {
		return false, nil
	}
	var candidates []*ifaceLayout
	for _, member := range members {
		// All are asked: one that contains the union may wait for its answer.
		found, err := interfacesWithMethod(member, name, structs, ifaces)
		if err != nil {
			return false, nil // No single method there, so none for the union.
		}
		for _, iface := range found {
			if !slices.ContainsFunc(candidates, func(known *ifaceLayout) bool { return known.className == iface.className }) {
				candidates = append(candidates, iface)
			}
		}
	}
	follows := false
	for _, candidate := range candidates {
		made, err := followUnionMembers(value, candidate, structs)
		if err != nil {
			return false, err
		}
		follows = follows || made
	}
	return follows, nil
}

// interfacesWithMethod lists the interfaces through which value has the
// method, without those that only inherit it from another one listed.
func interfacesWithMethod(value valType, name string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]*ifaceLayout, error) {
	methods, err := methodsNamed(value, name, structs, ifaces)
	if err != nil {
		return nil, err
	}
	generic, err := genericMethodsNamed(value, name, structs, ifaces)
	if err != nil {
		return nil, err
	}
	var found []*ifaceLayout
	add := func(method ifaceMethod, iface *ifaceLayout) {
		if owner := method.owner; owner != nil && !method.static {
			// The dictionary's own type arguments, when it is the owner's.
			if iface != nil && iface.className == owner.className {
				owner = iface
			}
			if declared := allIfaces[owner.className]; declared != nil {
				owner = declared
			}
			if !slices.ContainsFunc(found, func(known *ifaceLayout) bool { return known.className == owner.className }) {
				found = append(found, owner)
			}
		}
	}
	for _, method := range methods {
		add(method.method, method.iface)
	}
	for _, method := range generic {
		add(method, interfaceMethodContext(method))
	}
	return found, nil
}

func followedGenericMethods(value valType, name string, structs map[string]*structLayout) []ifaceMethod {
	var found []ifaceMethod
	seen := map[*ifaceLayout]bool{}
	for _, layout := range implementationLayoutsFor(value, structs) {
		for _, impl := range layout.genericImpls {
			if context := interfaceMethodContext(impl.method); impl.method.name == name && followsMembers(impl.via) && dictionaryAllows(value, impl.via) && !seen[context] {
				seen[context] = true
				found = append(found, impl.method)
			}
		}
	}
	return found
}
