package graal

import (
	"errors"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// An interface target keeps its incoming dictionary as the implementation's
// receiver. This is composition of existential views, not nominal inheritance.
type interfaceImplTemplate struct {
	filename         string
	index            int
	name             string // identity, once asked
	definition       *ast.ImplementationDefinition
	target, iface    *ifaceLayout
	home             *pkgScope
	structs          map[string]*structLayout
	ifaces           map[string]*ifaceLayout
	types            typeScope
	primitiveTarget  valType
	applied          map[string]bool
	materializations map[string]*ifaceLayout
	selections       map[string]*ifaceLayout
	resolving        map[string]bool
	closedResolving  bool
	supplies         map[string]bool // canSupply's interface names; "" when unknown
	contract         uint8           // contractFree's answer once known: 1 yes, 2 no
	concrete         bool            // interfaceTargetBlanket: for values other than views
	unfit            bool            // the last apply found that the types differ
	targetName       *targetName     // declaredTarget's answer, once asked
}

var interfaceImplTemplates []*interfaceImplTemplate
var interfaceImplErrors map[string]error

func implParameterNames(impl *ast.ImplementationDefinition) []string {
	var names []string
	for _, parameter := range impl.GenericParams {
		if parameter != nil && parameter.Name != nil {
			names = append(names, parameter.Name.Name)
		}
	}
	return names
}

func inferImplGenerics(impl *ast.ImplementationDefinition, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) {
	// Reuse the free-type traversal, limiting inference to the impl header.
	probe := &ast.FunctionDefinition{GenericParams: impl.GenericParams, WhereClause: impl.WhereClause}
	for _, expr := range append(append([]ast.TypeExpression(nil), impl.InterfaceArgs...), impl.TargetType) {
		probe.Params = append(probe.Params, &ast.FunctionParameter{ParamType: expr})
	}
	inferFreeGenerics(probe, nil, structs, ifaces)
	impl.GenericParams = probe.GenericParams
}

// interfaceTargetBlanket restates an implementation for an interface
// (`impl Iterable T for Iterator T`) for the types implementing that interface:
// `impl<I: Iterator T> Iterable T for I`. Views use the original.
func interfaceTargetBlanket(impl *ast.ImplementationDefinition) *ast.ImplementationDefinition {
	const name = "$Implementor"
	blanket := *impl
	implementor := ast.NewGenericParameter(ast.ID(name), []*ast.InterfaceConstraint{ast.NewInterfaceConstraint(impl.TargetType)})
	blanket.GenericParams = append(append([]*ast.GenericParameter(nil), impl.GenericParams...), implementor)
	blanket.TargetType = ast.Ty(name)
	return &blanket
}

func interfaceImplTarget(expr ast.TypeExpression, ifaces map[string]*ifaceLayout) *ifaceLayout {
	if applied, ok := expr.(*ast.GenericTypeExpression); ok {
		expr = applied.Base
	}
	name, ok := typeNameOf(expr)
	if !ok {
		return nil
	}
	return ifaces[name]
}

func noteInterfaceImpl(filename string, impl *ast.ImplementationDefinition, iface *ifaceLayout, index int, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	target := interfaceImplTarget(impl.TargetType, ifaces)
	if target != nil && target.template != nil {
		target = target.template
	}
	var home *pkgScope
	if activeGlobals != nil {
		home = activeGlobals.home
	}
	template := &interfaceImplTemplate{
		filename: filename, index: index, definition: impl, target: target, iface: iface,
		home: home, structs: structs, ifaces: ifaces, types: currentTypes(),
		primitiveTarget: closedPrimitiveImplTarget(impl),
		applied:         map[string]bool{}, resolving: map[string]bool{},
		materializations: map[string]*ifaceLayout{}, selections: map[string]*ifaceLayout{},
	}
	interfaceImplTemplates = append(interfaceImplTemplates, template)
	if target != nil && impl.ImplName == nil {
		blanket := *template
		blanket.definition, blanket.target, blanket.concrete = interfaceTargetBlanket(impl), nil, true
		blanket.applied, blanket.resolving = map[string]bool{}, map[string]bool{}
		blanket.materializations, blanket.selections = map[string]*ifaceLayout{}, map[string]*ifaceLayout{}
		interfaceImplTemplates = append(interfaceImplTemplates, &blanket)
	}
	implementationGeneration++
	if impl.ImplName != nil {
		activeGlobals.namedImpls[impl.ImplName.Name].setTemplate(template)
	}
	return nil
}

// ensureInterfaceImpls applies the templates that fit value. When a bound asked
// for an implementation that a union has through its members, and the union
// contains value, that is decided afterwards and the templates are tried again.
func ensureInterfaceImpls(value valType, structs map[string]*structLayout, requested ...*ifaceLayout) error {
	for {
		if err := applyInterfaceImpls(value, structs, requested...); err != nil {
			return err
		}
		if len(implementationGuards) != 0 || len(waitingUnions) == 0 {
			return nil
		}
		if made, err := followWaitingUnions(); err != nil || !made {
			return err
		}
	}
}

func applyInterfaceImpls(value valType, structs map[string]*structLayout, requested ...*ifaceLayout) error {
	if value.kind == kindVoid || value.kind == kindNever {
		return nil
	}
	evidenceReads++
	receiverKey := implementationEligibilityKey(value)
	key := receiverKey
	var want *ifaceLayout
	if len(requested) > 0 && requested[0] != nil {
		want = requested[0]
		key += implementationContractKey(want)
	}
	if err := interfaceImplErrors[key]; err != nil {
		return err
	}
	hit := implementationMemo != "off" && implementationSaturated(key, receiverKey)
	if hit && implementationMemo != "verify" {
		return nil
	}
	// The goal is for this request alone, not for what applying needs.
	outerGoal := currentImplementationGoal
	currentImplementationGoal = nil
	defer func() { currentImplementationGoal = outerGoal }()
	goal, passKey := outerGoal, key
	if goal != nil && goal.value != receiverKey {
		goal = nil
	}
	if goal != nil {
		passKey += ":goal:" + goal.class
	}
	guarded := guardedPassKey(passKey)
	if guardedPassDone(guarded) {
		return nil
	}
	startGeneration, startTransients := implementationPassStart()
	selected := false
	var passGeneration, passTransients uint64
	var needsContract bool
	for progress := true; progress; {
		progress = false
		needsContract = false
		passGeneration, passTransients = implementationPassStart()
		candidates := candidatesFor(value)
		var unfit []*interfaceImplTemplate
		for _, template := range candidates.templates {
			if template.applied[receiverKey] || template.applied[key] {
				continue
			}
			if goal != nil && !template.canSupply(goal) {
				continue
			}
			guardKey := key
			if template.contractFree() {
				guardKey = receiverKey
			}
			if template.resolving[guardKey] {
				implementationTransients++
				continue
			}
			release := template.guard(guardKey)
			reads := evidenceReads
			applied, err := template.apply(value, receiverKey, want, &needsContract)
			release()
			if template.unfit && reads == evidenceReads {
				unfit = append(unfit, template)
			} else if applied && candidates.excluded[template] {
				panic(fmt.Sprintf("ablegraal: %sapplies to %s after it was found not to fit", template.identity(), value))
			}
			if err != nil {
				interfaceImplErrors[key] = err
				verifyImplementationPass(key, startGeneration, selected, hit, err)
				return err
			}
			if applied {
				template.applied[key] = true
				progress, selected = true, true
			}
		}
		candidates.exclude(unfit)
	}
	verifyImplementationPass(key, startGeneration, selected, hit, nil)
	if goal == nil {
		noteImplementationPass(key, passGeneration, passTransients, needsContract)
	}
	noteGuardedPass(guarded, passGeneration, startTransients != implementationTransients)
	return nil
}

func ensureNamedImplementation(impl *namedImplementation, value valType, structs map[string]*structLayout) error {
	if impl.i32Ranges != nil {
		if err := impl.i32Ranges.ensureNamed(value, structs); err != nil {
			return err
		}
	}
	return impl.template.ensureNamed(value, structs)
}

func (template *interfaceImplTemplate) ensureNamed(value valType, structs map[string]*structLayout) error {
	if template == nil || len(template.definition.GenericParams) == 0 || value.kind == kindVoid || value.kind == kindNever {
		return nil
	}
	if err := ensureInterfaceImpls(value, structs); err != nil {
		return err
	}
	key := implementationEligibilityKey(value)
	if template.applied[key] || template.resolving[key] || template.staticallyRejects(value) {
		return nil
	}
	defer template.guard(key)()
	applied, err := template.apply(value, key, nil, nil)
	if applied {
		template.applied[key] = true
	}
	return err
}

func (template *interfaceImplTemplate) apply(value valType, receiverKey string, want *ifaceLayout, needsContract *bool) (applied bool, err error) {
	applyingImplementations++
	template.unfit = false
	known := false
	defer func() {
		applyingImplementations--
		if applied && !known {
			implementationGeneration++
		}
		if err == nil {
			err = template.materializeDemandedSlots()
		}
	}()
	// A closed union can admit several member views. Resolving its declared
	// target may itself demand a member, so guard that recursive resolution.
	if len(template.definition.GenericParams) == 0 {
		if template.closedResolving {
			implementationTransients++
			return false, nil
		}
		template.closedResolving = true
		release := template.guard("closed")
		defer func() { template.closedResolving = false; release() }()
	}
	previous := currentTypes()
	defer previous.activate()
	template.types.activate()
	structs, ifaces := template.structs, template.ifaces
	if template.home == nil && template.types.globals != nil {
		template.home = template.types.globals.home
	}
	if template.home != nil {
		template.home.types.activate()
		structs, ifaces = template.home.structs, template.home.ifaces
	}
	definitionGlobals := activeGlobals
	activeGlobals = previous.globals
	impl := template.definition
	parameters := map[string]bool{}
	for _, name := range implParameterNames(impl) {
		parameters[name] = true
	}
	if implementationMemo != "verify" && structTargetCannotMatch(impl.TargetType, value, parameters, structs) {
		template.unfit = true
		return false, nil
	}
	bound := map[string]valType{}
	if err := bindImplementationTarget(impl.TargetType, value, bound, parameters, structs, ifaces); err != nil {
		// A nonmatching instantiation supplies no evidence.
		template.unfit = len(aliasResolving) == 0 && targetNeverFits(err, parameters)
		return false, nil
	}
	var contractKey string
	if len(bound) < len(parameters) {
		// A parameter can occur only in the interface application. In that
		// case an upcast or constraint must supply the missing evidence.
		if want == nil && needsContract != nil {
			*needsContract = true
		}
		if want == nil || impl.ImplName != nil {
			return false, nil
		}
		expected := valType{kind: kindInterface, class: want.className, arguments: want.args}
		if err := bindTypeExpr(implementationInterfaceType(impl), expected, bound, parameters, structs, ifaces, nil); err != nil || len(bound) < len(parameters) {
			return false, nil
		}
		contractKey = implementationContractKey(want)
	}
	// A constrained value already owns its chosen dictionary. Re-applying that
	// interface's templates would capture the dictionary inside another copy of
	// itself and allow a default method to change the caller's selection.
	if impl.ImplName == nil && len(value.dictionaries) != 0 {
		for _, dictionary := range value.dictionaries {
			if template.capturedImplementationMatches(dictionary, bound, parameters) {
				return false, nil
			}
		}
	}
	target, err := resolveTypeEnv(impl.TargetType, structs, ifaces, bound)
	if err != nil {
		return false, err
	}
	target = valueType(target) // `impl X for void`: Self is the void value
	bound["Self"] = bindSelfConstructor(template.iface, target)
	constraints := map[string][]string{}
	for _, parameter := range impl.GenericParams {
		for _, constraint := range parameter.Constraints {
			class, err := constraintClass(constraint, structs, ifaces, bound)
			if err != nil {
				return false, err
			}
			constraints[parameter.Name.Name] = append(constraints[parameter.Name.Name], class)
		}
	}
	if err := addWhereConstraints(impl.WhereClause, append(implParameterNames(impl), "Self"), constraints, structs, ifaces, bound); err != nil {
		return false, err
	}
	for name, classes := range constraints {
		typ := bound[name]
		if name == "Self" {
			typ = implementationSelfEvidence(typ, value, classes)
		}
		typ, err := bindConstraintDictionaries(typ, classes, structs, ifaces)
		if err != nil {
			return false, nil
		}
		bound[name] = typ
	}
	if !template.proveAppliedWhere(target, bound, structs, ifaces) {
		return false, nil
	}
	target, err = resolveTypeEnv(impl.TargetType, structs, ifaces, bound)
	if err != nil {
		return false, err
	}
	if implementationCarrierLayout(valueType(target), structs) == nil {
		// `impl I for T` covers every type that can carry an implementation;
		// the handle of a runtime package, for one, cannot.
		return false, nil
	}
	target = mergeTypeEvidence(target, bound["Self"])
	if strings.HasPrefix(receiverKey, captureRequest) {
		// The kept choice also covers an argument the target names itself.
		target = mergeTypeEvidence(target, value)
	}
	bound["Self"] = bindSelfConstructor(template.iface, target)
	if want != nil {
		iface, err := implementationAliasInterface(impl, structs, ifaces, bound)
		if err != nil {
			return false, err
		}
		if iface.className != want.className {
			return false, nil
		}
	}
	requestKey := receiverKey + contractKey
	receiverEvidence := implementationSpecKey(impl, target, bound, constraints, definitionGlobals)
	materializationContract := contractKey
	if contractKey != "" {
		arguments := make([]valType, 0, len(impl.GenericParams))
		for _, parameter := range impl.GenericParams {
			arguments = append(arguments, bound[parameter.Name.Name])
		}
		materializationContract += dictionarySpecKey(valType{arguments: arguments})
	}
	materializationContract += appliedWhereKey(bound)
	key := receiverEvidence + materializationContract
	// The same full evidence is the same dictionary, whatever the impl's
	// bounds could be read as when it was first materialized.
	fullKey := "full:" + typeKey(target) + dictionarySpecKey(target) + materializationContract
	if dictionary := template.materializations[key]; dictionary != nil {
		known = true
		template.selections[requestKey] = dictionary
		return true, nil
	}
	if dictionary := template.materializations[fullKey]; dictionary != nil {
		known = true
		template.materializations[key] = dictionary
		template.selections[requestKey] = dictionary
		return true, nil
	}
	// Resolving inherited slots can revisit this target in a different caller
	// scope. Do not construct the same dictionary twice while it is unpublished.
	// The key names the full evidence: baseImplementationUnpublished reads it.
	materializationKey := "target:" + typeKey(target) + dictionarySpecKey(target) + contractKey
	if template.resolving[materializationKey] {
		implementationTransients++
		return false, nil
	}
	defer template.guard(materializationKey)()
	if target.kind == kindUnion && !target.same(value) {
		defer template.guard(implementationEligibilityKey(target))()
	}
	activeGlobals = definitionGlobals
	fns, dictionary, err := collectConcreteImpl(template.filename, impl, template.iface, template.index, structs, ifaces, bound, materializationContract)
	if errors.Is(err, errImplementationDeferred) {
		implementationTransients++
		return false, nil // retried once the base implementation is published
	}
	if err != nil {
		return false, err
	}
	dictionary.implementation.family = template
	dictionary.implementation.contextual = contractKey != ""
	template.materializations[key] = dictionary
	template.materializations[fullKey] = dictionary
	template.selections[requestKey] = dictionary
	for _, fn := range fns {
		if fn.home == nil {
			fn.home = template.home
		}
		fn.whereEvidence = append(fn.whereEvidence, appliedWhereEvidence(bound)...)
	}
	if len(impl.GenericParams) != 0 {
		noteSelfConstraints(template, dictionary, target)
	}
	if contractKey == "" {
		noteImplCaptureRoutes(template, previous, value, target, structAppliedValues(bound), want, dictionary, fns)
	}
	blanketPending = append(blanketPending, fns...)
	unscannedImplementations = true
	return true, nil
}

// applyingImplementations counts the applications in progress, and
// unscannedImplementations reports a dictionary added since generic slots
// demanded elsewhere were last materialized for every receiver.
var applyingImplementations int
var unscannedImplementations bool

// materializeDemandedSlots materializes those slots for new dictionaries, once
// no application is in progress: a slot's bounds may be met by an
// implementation whose application needed the new one.
func (template *interfaceImplTemplate) materializeDemandedSlots() error {
	if applyingImplementations != 0 || !unscannedImplementations {
		return nil
	}
	defer currentTypes().activate()
	template.types.activate()
	structs, ifaces := template.structs, template.ifaces
	if template.home != nil {
		template.home.types.activate()
		structs, ifaces = template.home.structs, template.home.ifaces
	}
	for unscannedImplementations {
		unscannedImplementations = false
		applyingImplementations++
		fresh, err := missingGenericImpls(template.filename, allFunctionSpecs, structs, ifaces)
		applyingImplementations--
		if err != nil {
			return err
		}
		blanketPending = append(blanketPending, fresh...)
		implementationGeneration++
	}
	return nil
}

// Match captured physical arguments without re-instantiating the interface.
// Its argument proofs belong to the captured dictionary, not this caller.
func (template *interfaceImplTemplate) capturedImplementationMatches(dictionary *ifaceLayout, bound map[string]valType, parameters map[string]bool) bool {
	if template.iface != nil && !dictionaryProvidesDeclared(dictionary, template.iface) {
		return false // Another interface, even one whose values would convert to this one.
	}
	expression := implementationInterfaceType(template.definition)
	value := valType{kind: kindInterface, class: dictionary.className, arguments: dictionary.args}
	return bindTypeExpr(expression, value, mergeSubst(nil, bound), parameters, template.structs, template.ifaces, nil) == nil
}

// dictionaryProvidesDeclared reports whether the dictionary is of the declared
// interface, any instance of it, or an interface built on it.
func dictionaryProvidesDeclared(dictionary, declared *ifaceLayout) bool {
	if interfaceProvides(dictionary, declared.className) || dictionary.template != nil && dictionary.template == declared {
		return true
	}
	for _, bases := range [][]*ifaceLayout{dictionary.bases, dictionary.concreteBaseLayouts} {
		for _, base := range bases {
			if base != nil && base != dictionary && dictionaryProvidesDeclared(base, declared) {
				return true
			}
		}
	}
	return false
}
