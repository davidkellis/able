package semanticruntime

import (
	"fmt"
	"reflect"
	"testing"
)

// This model is deliberately test-only. It proves that checked where clauses
// become numeric generic metadata and frozen implementation witnesses before
// execution; the source constraint nodes themselves are never executable.
const (
	whereInterfaceDescribable uint32 = iota + 1
	whereInterfaceDisplay
	whereInterfaceHash
	whereInterfaceEq
	whereInterfaceClone
)

const (
	whereTypeItem uint32 = iota + 101
	whereTypeCount
	whereTypeI32
	whereTypeBool
	whereTypeU64
	whereTypeChar
	whereTypeString
	whereTypeBadKey
)

const (
	whereFunctionDescribePair uint32 = iota + 1001
	whereFunctionHashKey
	whereFunctionEqKey
	whereFunctionCreateCollision
	whereFunctionCreateBranch
	whereFunctionAssocSlot
	whereFunctionDissocSlot
	whereFunctionHamtGet
	whereFunctionHamtContains
	whereFunctionVisitKeys
	whereFunctionVerboseLambda
	whereFunctionHashValue
)

const (
	whereFunctionImported uint32 = 1 << iota
	whereFunctionLocalLambda
	whereFunctionKnownFlags = whereFunctionImported | whereFunctionLocalLambda
)

const (
	whereSiteDynamic    uint32 = 1 << iota
	whereSiteKnownFlags        = whereSiteDynamic
)

type whereModelInterface struct {
	ID          uint32
	MethodStart uint32
	MethodCount uint32
}

type whereModelMethod struct {
	ID        uint32
	Interface uint32
	Arity     uint32
}

type whereModelFunction struct {
	ID              uint32
	ParameterStart  uint32
	ParameterCount  uint32
	ConstraintStart uint32
	ConstraintCount uint32
	Flags           uint32
}

type whereModelParameter struct {
	ID       uint32
	Function uint32
	Slot     uint32
}

type whereModelConstraint struct {
	ID        uint32
	Function  uint32
	Parameter uint32
	Interface uint32
}

type whereModelImplementation struct {
	ID           uint32
	Interface    uint32
	ConcreteType uint32
	MethodStart  uint32
	MethodCount  uint32
}

type whereModelImplementationMethod struct {
	Implementation  uint32
	InterfaceMethod uint32
	Target          uint32
}

type whereModelSite struct {
	ID                uint32
	Function          uint32
	SubstitutionStart uint32
	SubstitutionCount uint32
	WitnessStart      uint32
	WitnessCount      uint32
	Flags             uint32
}

type whereModelSubstitution struct {
	Site         uint32
	Parameter    uint32
	ConcreteType uint32
}

type whereModelWitness struct {
	Site           uint32
	Constraint     uint32
	Implementation uint32
}

type whereModelProgram struct {
	Interfaces            []whereModelInterface
	Methods               []whereModelMethod
	Functions             []whereModelFunction
	Parameters            []whereModelParameter
	Constraints           []whereModelConstraint
	Implementations       []whereModelImplementation
	ImplementationMethods []whereModelImplementationMethod
	Sites                 []whereModelSite
	Substitutions         []whereModelSubstitution
	Witnesses             []whereModelWitness
}

type whereModelPreflight struct {
	StaticSites  uint32
	DynamicSites uint32
	Executable   uint32
}

type whereModelStats struct {
	SiteExecutions        uint32
	WitnessDispatches     uint32
	ConstraintEvaluations uint32
	OrdinaryCrossings     uint32
	TargetTrace           []uint32
}

type whereModelExecutor struct {
	heap    *Heap
	program whereModelProgram
	stats   whereModelStats
}

type whereConstraintSpec struct {
	parameter   uint32
	interfaceID uint32
}

func TestWhereClauseModelIsDeterministicGeneralAndProductionNeutral(t *testing.T) {
	program := whereClauseFeasibilityProgram()
	if len(program.Interfaces) != 5 || len(program.Methods) != 5 ||
		len(program.Functions) != 12 || len(program.Parameters) != 18 ||
		len(program.Constraints) != 27 || len(program.Implementations) != 15 ||
		len(program.ImplementationMethods) != 15 || len(program.Sites) != 29 ||
		len(program.Substitutions) != 40 || len(program.Witnesses) != 58 {
		t.Fatalf("where model census changed: interfaces=%d methods=%d functions=%d parameters=%d constraints=%d implementations=%d implementation_methods=%d sites=%d substitutions=%d witnesses=%d",
			len(program.Interfaces), len(program.Methods), len(program.Functions),
			len(program.Parameters), len(program.Constraints), len(program.Implementations),
			len(program.ImplementationMethods), len(program.Sites),
			len(program.Substitutions), len(program.Witnesses))
	}
	encoded, err := encodeWhereModel(program)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) != 3568 {
		t.Fatalf("where model encoded bytes = %d", len(encoded))
	}
	again, err := encodeWhereModel(whereClauseFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(encoded, again) {
		t.Fatal("where-clause model encoding is not deterministic")
	}
	decoded, err := decodeWhereModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, program) {
		t.Fatalf("decoded where model differs:\n got %#v\nwant %#v", decoded, program)
	}
	assertWhereModelFieldKinds(t)

	preflight, err := preflightWhereModel(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (whereModelPreflight{StaticSites: 28, DynamicSites: 1}) {
		t.Fatalf("preflight = %+v", preflight)
	}
	static := decoded
	static.Sites = append([]whereModelSite(nil), decoded.Sites[:28]...)
	preflight, err = preflightWhereModel(static)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (whereModelPreflight{StaticSites: 28, Executable: 1}) {
		t.Fatalf("static preflight = %+v", preflight)
	}

	executor := newWhereModelExecutor(static)
	before := executor.heap.Stats()
	for _, site := range static.Sites {
		targets, err := executor.execute(site.ID)
		if err != nil {
			t.Fatalf("site %d: %v", site.ID, err)
		}
		if len(targets) != int(site.WitnessCount) {
			t.Fatalf("site %d targets=%v witness_count=%d", site.ID, targets, site.WitnessCount)
		}
	}
	if executor.stats.SiteExecutions != 28 || executor.stats.WitnessDispatches != 58 ||
		executor.stats.ConstraintEvaluations != 0 || executor.stats.OrdinaryCrossings != 0 ||
		len(executor.stats.TargetTrace) != 58 {
		t.Fatalf("where execution stats = %+v", executor.stats)
	}
	if executor.heap.Stats() != before || len(executor.heap.EnumerateRoots()) != 0 {
		t.Fatalf("constraint metadata changed heap state: before=%+v after=%+v roots=%v",
			before, executor.heap.Stats(), executor.heap.EnumerateRoots())
	}
	collection, err := executor.heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if collection.Reachable != 0 || executor.heap.Stats().LiveObjects != 0 {
		t.Fatalf("constraint metadata retained heap state: collection=%+v stats=%+v",
			collection, executor.heap.Stats())
	}
	assertWhereFunctionCoverage(t, static)
}

func TestWhereClauseModelRejectsDynamicBeforeWitnessDispatch(t *testing.T) {
	executor := newWhereModelExecutor(whereClauseFeasibilityProgram())
	before := executor.heap.Stats()
	dynamic := executor.program.Sites[len(executor.program.Sites)-1]
	if _, err := executor.execute(dynamic.ID); err == nil {
		t.Fatal("dynamic where-clause site executed")
	}
	if !reflect.DeepEqual(executor.stats, whereModelStats{}) || executor.heap.Stats() != before ||
		len(executor.heap.EnumerateRoots()) != 0 {
		t.Fatalf("dynamic rejection changed state: stats=%+v before=%+v after=%+v",
			executor.stats, before, executor.heap.Stats())
	}
}

func newWhereModelExecutor(program whereModelProgram) *whereModelExecutor {
	return &whereModelExecutor{heap: NewHeap(), program: program}
}

func (executor *whereModelExecutor) execute(siteID uint32) ([]uint32, error) {
	var site whereModelSite
	found := false
	for _, candidate := range executor.program.Sites {
		if candidate.ID == siteID {
			site, found = candidate, true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("where model: unknown site %d", siteID)
	}
	if site.Flags&whereSiteDynamic != 0 {
		return nil, fmt.Errorf("where model: dynamic site %d requires pre-start legacy selection", siteID)
	}
	targets := make([]uint32, 0, site.WitnessCount)
	for index := site.WitnessStart; index < site.WitnessStart+site.WitnessCount; index++ {
		witness := executor.program.Witnesses[index]
		implementation, ok := whereModelImplementationByID(executor.program, witness.Implementation)
		if !ok {
			return nil, fmt.Errorf("where model: unknown implementation %d", witness.Implementation)
		}
		for methodIndex := implementation.MethodStart; methodIndex < implementation.MethodStart+implementation.MethodCount; methodIndex++ {
			target := executor.program.ImplementationMethods[methodIndex].Target
			targets = append(targets, target)
			executor.stats.TargetTrace = append(executor.stats.TargetTrace, target)
			executor.stats.WitnessDispatches++
		}
	}
	executor.stats.SiteExecutions++
	return targets, nil
}

func whereModelImplementationByID(program whereModelProgram, id uint32) (whereModelImplementation, bool) {
	for _, implementation := range program.Implementations {
		if implementation.ID == id {
			return implementation, true
		}
	}
	return whereModelImplementation{}, false
}

func assertWhereFunctionCoverage(t *testing.T, program whereModelProgram) {
	t.Helper()
	imported, lambdas, ordinary, multiSubject, multiConstraint := 0, 0, 0, 0, 0
	for _, function := range program.Functions {
		switch {
		case function.Flags&whereFunctionImported != 0:
			imported++
		case function.Flags&whereFunctionLocalLambda != 0:
			lambdas++
		default:
			ordinary++
		}
		if function.ParameterCount > 1 {
			multiSubject++
		}
		if function.ConstraintCount > function.ParameterCount {
			multiConstraint++
		}
	}
	if imported != 9 || lambdas != 1 || ordinary != 2 || multiSubject != 6 || multiConstraint != 5 {
		t.Fatalf("where function coverage imported=%d lambdas=%d ordinary=%d multi_subject=%d multi_constraint=%d",
			imported, lambdas, ordinary, multiSubject, multiConstraint)
	}
}

func whereClauseFeasibilityProgram() whereModelProgram {
	program := whereModelProgram{}
	for interfaceID := whereInterfaceDescribable; interfaceID <= whereInterfaceClone; interfaceID++ {
		method := whereModelMethod{ID: 100 + interfaceID, Interface: interfaceID, Arity: 1}
		program.Interfaces = append(program.Interfaces, whereModelInterface{
			ID: interfaceID, MethodStart: uint32(len(program.Methods)), MethodCount: 1,
		})
		program.Methods = append(program.Methods, method)
	}
	implementations := [][2]uint32{
		{whereInterfaceDescribable, whereTypeItem},
		{whereInterfaceDescribable, whereTypeCount},
		{whereInterfaceDisplay, whereTypeI32},
		{whereInterfaceHash, whereTypeBool},
		{whereInterfaceHash, whereTypeI32},
		{whereInterfaceHash, whereTypeU64},
		{whereInterfaceHash, whereTypeChar},
		{whereInterfaceHash, whereTypeString},
		{whereInterfaceHash, whereTypeBadKey},
		{whereInterfaceEq, whereTypeString},
		{whereInterfaceEq, whereTypeI32},
		{whereInterfaceEq, whereTypeBadKey},
		{whereInterfaceClone, whereTypeString},
		{whereInterfaceClone, whereTypeI32},
		{whereInterfaceClone, whereTypeBadKey},
	}
	implementationByPair := make(map[[2]uint32]uint32, len(implementations))
	for _, pair := range implementations {
		id := uint32(len(program.Implementations) + 1)
		implementationByPair[pair] = id
		program.Implementations = append(program.Implementations, whereModelImplementation{
			ID: id, Interface: pair[0], ConcreteType: pair[1],
			MethodStart: uint32(len(program.ImplementationMethods)), MethodCount: 1,
		})
		program.ImplementationMethods = append(program.ImplementationMethods,
			whereModelImplementationMethod{
				Implementation: id, InterfaceMethod: 100 + pair[0], Target: 7000 + id,
			})
	}
	nextParameter, nextConstraint, nextSite := uint32(1), uint32(1), uint32(1)
	addFunction := func(id, flags, parameterCount uint32, constraints []whereConstraintSpec, sites [][]uint32) {
		function := whereModelFunction{
			ID: id, ParameterStart: uint32(len(program.Parameters)), ParameterCount: parameterCount,
			ConstraintStart: uint32(len(program.Constraints)), ConstraintCount: uint32(len(constraints)), Flags: flags,
		}
		parameters := make([]uint32, parameterCount)
		for slot := uint32(0); slot < parameterCount; slot++ {
			parameters[slot] = nextParameter
			program.Parameters = append(program.Parameters, whereModelParameter{nextParameter, id, slot})
			nextParameter++
		}
		constraintIDs := make([]uint32, len(constraints))
		for index, constraint := range constraints {
			constraintIDs[index] = nextConstraint
			program.Constraints = append(program.Constraints, whereModelConstraint{
				ID: nextConstraint, Function: id, Parameter: parameters[constraint.parameter], Interface: constraint.interfaceID,
			})
			nextConstraint++
		}
		program.Functions = append(program.Functions, function)
		for _, concreteTypes := range sites {
			site := whereModelSite{
				ID: nextSite, Function: id,
				SubstitutionStart: uint32(len(program.Substitutions)), SubstitutionCount: parameterCount,
				WitnessStart: uint32(len(program.Witnesses)), WitnessCount: uint32(len(constraints)),
			}
			for slot, concreteType := range concreteTypes {
				program.Substitutions = append(program.Substitutions, whereModelSubstitution{
					Site: nextSite, Parameter: parameters[slot], ConcreteType: concreteType,
				})
			}
			for index, constraint := range constraints {
				implementation := implementationByPair[[2]uint32{constraint.interfaceID, concreteTypes[constraint.parameter]}]
				program.Witnesses = append(program.Witnesses, whereModelWitness{
					Site: nextSite, Constraint: constraintIDs[index], Implementation: implementation,
				})
			}
			program.Sites = append(program.Sites, site)
			nextSite++
		}
	}
	one := func(interfaceID uint32) []whereConstraintSpec {
		return []whereConstraintSpec{{0, interfaceID}}
	}
	clonePair := []whereConstraintSpec{{0, whereInterfaceClone}, {1, whereInterfaceClone}}
	hashEqClonePair := []whereConstraintSpec{
		{0, whereInterfaceHash}, {0, whereInterfaceEq}, {0, whereInterfaceClone}, {1, whereInterfaceClone},
	}
	pairSites := [][]uint32{{whereTypeString, whereTypeI32}, {whereTypeBadKey, whereTypeString}}
	addFunction(whereFunctionDescribePair, 0, 1, one(whereInterfaceDescribable), [][]uint32{{whereTypeItem}, {whereTypeCount}})
	addFunction(whereFunctionHashKey, whereFunctionImported, 1, one(whereInterfaceHash), [][]uint32{{whereTypeString}, {whereTypeBadKey}, {whereTypeI32}})
	addFunction(whereFunctionEqKey, whereFunctionImported, 1, one(whereInterfaceEq), [][]uint32{{whereTypeString}, {whereTypeBadKey}, {whereTypeI32}})
	addFunction(whereFunctionCreateCollision, whereFunctionImported, 2, clonePair, pairSites)
	addFunction(whereFunctionCreateBranch, whereFunctionImported, 2, clonePair, pairSites)
	addFunction(whereFunctionAssocSlot, whereFunctionImported, 2, hashEqClonePair, pairSites)
	addFunction(whereFunctionDissocSlot, whereFunctionImported, 2, hashEqClonePair, pairSites)
	addFunction(whereFunctionHamtGet, whereFunctionImported, 2, hashEqClonePair, pairSites)
	addFunction(whereFunctionHamtContains, whereFunctionImported, 2, hashEqClonePair, pairSites)
	addFunction(whereFunctionVisitKeys, whereFunctionImported, 1,
		[]whereConstraintSpec{{0, whereInterfaceHash}, {0, whereInterfaceEq}},
		[][]uint32{{whereTypeI32}, {whereTypeString}})
	addFunction(whereFunctionVerboseLambda, whereFunctionLocalLambda, 1,
		one(whereInterfaceDisplay), [][]uint32{{whereTypeI32}})
	addFunction(whereFunctionHashValue, 0, 1, one(whereInterfaceHash),
		[][]uint32{{whereTypeBool}, {whereTypeI32}, {whereTypeU64}, {whereTypeChar}, {whereTypeString}})
	program.Sites = append(program.Sites, whereModelSite{
		ID: nextSite, Function: whereFunctionDescribePair, Flags: whereSiteDynamic,
	})
	return program
}
