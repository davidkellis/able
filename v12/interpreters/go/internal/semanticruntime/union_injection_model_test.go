package semanticruntime

import (
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

// This model is deliberately test-only. It proves that a checked union
// injection can select a canonical member while leaving the semantic Cell
// untouched, before any live image or lowering change is authorized.
const (
	unionInjectionTypePrimitive uint32 = iota + 1
	unionInjectionTypeNominal
	unionInjectionTypeInterface
	unionInjectionTypeParameter
	unionInjectionTypeUnion
)

const (
	unionInjectionValueImmediate uint32 = iota + 1
	unionInjectionValueString
	unionInjectionValueNominal
)

const unionInjectionSiteDynamic uint32 = 1

const (
	uiSymbolI32 uint32 = iota + 1001
	uiSymbolString
	uiSymbolNil
	uiSymbolAdd
	uiSymbolNeg
	uiSymbolNone
	uiSymbolSome
	uiSymbolUserOption
	uiSymbolBuiltinOption
	uiSymbolResult
	uiSymbolError
	uiSymbolDivisionError
	uiSymbolVal
	uiSymbolHamtEmpty
	uiSymbolHamtLeaf
	uiSymbolHamtNode
	uiSymbolHamtCollision
	uiSymbolHamtSlot
	uiSymbolOp
	uiParameterUserT
	uiParameterBuiltinT
	uiParameterResultT
	uiParameterHamtK
	uiParameterHamtV
)

const (
	uiTypeI32 uint32 = iota + 2001
	uiTypeString
	uiTypeNil
	uiTypeAdd
	uiTypeNeg
	uiTypeNone
	uiTypeUserT
	uiTypeSomeT
	uiTypeSomeI32
	uiTypeUserOptionI32
	uiTypeBuiltinT
	uiTypeBuiltinOptionI32
	uiTypeResultT
	uiTypeError
	uiTypeResultI32
	uiTypeDivisionError
	uiTypeVal
	uiTypeHamtK
	uiTypeHamtV
	uiTypeHamtEmpty
	uiTypeHamtLeafKV
	uiTypeHamtNodeKV
	uiTypeHamtCollisionKV
	uiTypeHamtLeafI32String
	uiTypeHamtNodeI32String
	uiTypeHamtCollisionI32String
	uiTypeHamtSlotI32String
	uiTypeOp
)

const (
	uiSiteAddToOp uint32 = iota + 3001
	uiSiteNegToOp
	uiSiteSomeToUserOption
	uiSiteNoneToUserOption
	uiSiteI32ToBuiltinOption
	uiSiteNilToBuiltinOption
	uiSiteI32ToResult
	uiSiteErrorToResult
	uiSiteStringToVal
	uiSiteI32ToVal
	uiSiteLeafToHamt
	uiSiteNodeToHamt
	uiSiteEmptyToHamt
	uiSiteCollisionToHamt
	uiSiteDynamic
)

type unionInjectionModelType struct {
	ID        uint32
	Kind      uint32
	Symbol    uint32
	LinkStart uint32
	LinkCount uint32
}

type unionInjectionModelUnion struct {
	Symbol         uint32
	ParameterStart uint32
	ParameterCount uint32
	VariantStart   uint32
	VariantCount   uint32
}

type unionInjectionModelConformance struct {
	SourceType    uint32
	InterfaceType uint32
}

type unionInjectionModelValue struct {
	Slot    uint32
	Type    uint32
	Kind    uint32
	Tag     uint32
	Aux     uint32
	Payload uint64
}

type unionInjectionModelSite struct {
	ID              uint32
	SourceType      uint32
	TargetUnionType uint32
	ExpectedVariant uint32
	ValueSlot       uint32
	Flags           uint32
}

type unionInjectionModelProgram struct {
	Types        []unionInjectionModelType
	TypeLinks    []uint32
	Unions       []unionInjectionModelUnion
	Parameters   []uint32
	Variants     []uint32
	Conformances []unionInjectionModelConformance
	Values       []unionInjectionModelValue
	Sites        []unionInjectionModelSite
}

type unionInjectionModelPreflight struct {
	StaticSites  uint32
	DynamicSites uint32
	Executable   uint32
}

type unionInjectionModelExecutor struct {
	heap              *Heap
	program           unionInjectionModelProgram
	values            map[uint32]semanticabi.Cell
	stateRoot         uint64
	evaluations       map[uint32]uint32
	ordinaryCrossings uint32
}

func TestUnionInjectionModelSelectsCanonicalMemberWithoutBoxing(t *testing.T) {
	program := unionInjectionFeasibilityProgram()
	encoded, err := encodeUnionInjectionModel(program)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) != 1560 || len(program.Types) != 28 || len(program.TypeLinks) != 16 ||
		len(program.Unions) != 6 || len(program.Parameters) != 5 || len(program.Variants) != 14 ||
		len(program.Conformances) != 1 || len(program.Values) != 12 || len(program.Sites) != 15 {
		t.Fatalf("union injection model census = bytes:%d types:%d links:%d unions:%d parameters:%d variants:%d conformances:%d values:%d sites:%d",
			len(encoded), len(program.Types), len(program.TypeLinks), len(program.Unions), len(program.Parameters),
			len(program.Variants), len(program.Conformances), len(program.Values), len(program.Sites))
	}
	again, err := encodeUnionInjectionModel(unionInjectionFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(encoded, again) {
		t.Fatal("union injection model encoding is not deterministic")
	}
	decoded, err := decodeUnionInjectionModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, program) {
		t.Fatal("decoded union injection model differs")
	}
	assertUnionInjectionModelFieldKinds(t)
	preflight, err := preflightUnionInjectionModel(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (unionInjectionModelPreflight{StaticSites: 14, DynamicSites: 1}) {
		t.Fatalf("preflight = %+v", preflight)
	}
	static := decoded
	static.Sites = append([]unionInjectionModelSite(nil), decoded.Sites[:14]...)
	preflight, err = preflightUnionInjectionModel(static)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (unionInjectionModelPreflight{StaticSites: 14, Executable: 1}) {
		t.Fatalf("static preflight = %+v", preflight)
	}

	executor := newUnionInjectionModelExecutor(t, static)
	before := executor.heap.Stats()
	for _, site := range static.Sites {
		source := executor.values[site.ValueSlot]
		injected, variant, injectErr := executor.inject(site.ID)
		if injectErr != nil {
			t.Fatalf("site %d: %v", site.ID, injectErr)
		}
		if injected != source || variant != site.ExpectedVariant {
			t.Fatalf("site %d injection = cell:%+v variant:%d, want unchanged %+v/%d",
				site.ID, injected, variant, source, site.ExpectedVariant)
		}
		root := executor.heap.OpenRootFrame(injected)
		collection, collectErr := executor.heap.Collect()
		if collectErr != nil || collection.Reachable == 0 && injected.Tag != semanticabi.TagKindInteger && injected.Tag != semanticabi.TagKindNil {
			t.Fatalf("site %d rooted collection = %+v: %v", site.ID, collection, collectErr)
		}
		if err := executor.heap.CloseRootFrame(root); err != nil {
			t.Fatal(err)
		}
	}
	if executor.heap.Stats() != before {
		t.Fatalf("injection allocated or released storage: before=%+v after=%+v", before, executor.heap.Stats())
	}
	if executor.ordinaryCrossings != 0 {
		t.Fatalf("ordinary crossings = %d", executor.ordinaryCrossings)
	}
	for _, site := range static.Sites {
		if executor.evaluations[site.ID] != 1 {
			t.Fatalf("site %d evaluations = %d", site.ID, executor.evaluations[site.ID])
		}
	}
	if err := executor.heap.CloseRootFrame(executor.stateRoot); err != nil {
		t.Fatal(err)
	}
	collection, err := executor.heap.Collect()
	if err != nil || collection.Reachable != 0 || executor.heap.Stats().LiveObjects != 0 {
		t.Fatalf("cleanup = %+v heap=%+v: %v", collection, executor.heap.Stats(), err)
	}

	t.Run("union member order is not semantic", func(t *testing.T) {
		permuted := unionInjectionFeasibilityProgram()
		permuted.Variants[0], permuted.Variants[1] = permuted.Variants[1], permuted.Variants[0]
		if got, err := selectUnionInjectionVariant(permuted, permuted.Sites[0]); err != nil || got != uiTypeAdd {
			t.Fatalf("permuted Op selection = %d: %v", got, err)
		}
	})

	t.Run("dynamic rejection precedes evaluation and allocation", func(t *testing.T) {
		fresh := newUnionInjectionModelExecutor(t, decoded)
		before := fresh.heap.Stats()
		if _, _, err := fresh.inject(uiSiteDynamic); err == nil {
			t.Fatal("dynamic injection executed")
		}
		if fresh.evaluations[uiSiteDynamic] != 0 || fresh.heap.Stats() != before {
			t.Fatalf("dynamic rejection mutated state: evaluations=%v before=%+v after=%+v",
				fresh.evaluations, before, fresh.heap.Stats())
		}
	})
}

func unionInjectionFeasibilityProgram() unionInjectionModelProgram {
	links := []uint32{
		uiTypeUserT, uiTypeI32, uiTypeI32, uiTypeI32,
		uiTypeHamtK, uiTypeHamtV, uiTypeHamtK, uiTypeHamtV,
		uiTypeHamtK, uiTypeHamtV, uiTypeI32, uiTypeString,
		uiTypeI32, uiTypeString, uiTypeI32, uiTypeString,
	}
	return unionInjectionModelProgram{
		Types: []unionInjectionModelType{
			{uiTypeI32, unionInjectionTypePrimitive, uiSymbolI32, 0, 0},
			{uiTypeString, unionInjectionTypePrimitive, uiSymbolString, 0, 0},
			{uiTypeNil, unionInjectionTypePrimitive, uiSymbolNil, 0, 0},
			{uiTypeAdd, unionInjectionTypeNominal, uiSymbolAdd, 0, 0},
			{uiTypeNeg, unionInjectionTypeNominal, uiSymbolNeg, 0, 0},
			{uiTypeNone, unionInjectionTypeNominal, uiSymbolNone, 0, 0},
			{uiTypeUserT, unionInjectionTypeParameter, uiParameterUserT, 0, 0},
			{uiTypeSomeT, unionInjectionTypeNominal, uiSymbolSome, 0, 1},
			{uiTypeSomeI32, unionInjectionTypeNominal, uiSymbolSome, 1, 1},
			{uiTypeUserOptionI32, unionInjectionTypeUnion, uiSymbolUserOption, 2, 1},
			{uiTypeBuiltinT, unionInjectionTypeParameter, uiParameterBuiltinT, 0, 0},
			{uiTypeBuiltinOptionI32, unionInjectionTypeUnion, uiSymbolBuiltinOption, 3, 1},
			{uiTypeResultT, unionInjectionTypeParameter, uiParameterResultT, 0, 0},
			{uiTypeError, unionInjectionTypeInterface, uiSymbolError, 0, 0},
			{uiTypeResultI32, unionInjectionTypeUnion, uiSymbolResult, 2, 1},
			{uiTypeDivisionError, unionInjectionTypeNominal, uiSymbolDivisionError, 0, 0},
			{uiTypeVal, unionInjectionTypeUnion, uiSymbolVal, 0, 0},
			{uiTypeHamtK, unionInjectionTypeParameter, uiParameterHamtK, 0, 0},
			{uiTypeHamtV, unionInjectionTypeParameter, uiParameterHamtV, 0, 0},
			{uiTypeHamtEmpty, unionInjectionTypeNominal, uiSymbolHamtEmpty, 0, 0},
			{uiTypeHamtLeafKV, unionInjectionTypeNominal, uiSymbolHamtLeaf, 4, 2},
			{uiTypeHamtNodeKV, unionInjectionTypeNominal, uiSymbolHamtNode, 6, 2},
			{uiTypeHamtCollisionKV, unionInjectionTypeNominal, uiSymbolHamtCollision, 8, 2},
			{uiTypeHamtLeafI32String, unionInjectionTypeNominal, uiSymbolHamtLeaf, 10, 2},
			{uiTypeHamtNodeI32String, unionInjectionTypeNominal, uiSymbolHamtNode, 12, 2},
			{uiTypeHamtCollisionI32String, unionInjectionTypeNominal, uiSymbolHamtCollision, 14, 2},
			{uiTypeHamtSlotI32String, unionInjectionTypeUnion, uiSymbolHamtSlot, 10, 2},
			{uiTypeOp, unionInjectionTypeUnion, uiSymbolOp, 0, 0},
		},
		TypeLinks:  links,
		Parameters: []uint32{uiParameterUserT, uiParameterBuiltinT, uiParameterResultT, uiParameterHamtK, uiParameterHamtV},
		Variants: []uint32{
			uiTypeAdd, uiTypeNeg,
			uiTypeNone, uiTypeSomeT,
			uiTypeNil, uiTypeBuiltinT,
			uiTypeError, uiTypeResultT,
			uiTypeI32, uiTypeString,
			uiTypeHamtEmpty, uiTypeHamtLeafKV, uiTypeHamtNodeKV, uiTypeHamtCollisionKV,
		},
		Unions: []unionInjectionModelUnion{
			{uiSymbolOp, 0, 0, 0, 2},
			{uiSymbolUserOption, 0, 1, 2, 2},
			{uiSymbolBuiltinOption, 1, 1, 4, 2},
			{uiSymbolResult, 2, 1, 6, 2},
			{uiSymbolVal, 0, 0, 8, 2},
			{uiSymbolHamtSlot, 3, 2, 10, 4},
		},
		Conformances: []unionInjectionModelConformance{{uiTypeDivisionError, uiTypeError}},
		Values: []unionInjectionModelValue{
			{1, uiTypeAdd, unionInjectionValueNominal, semanticabi.TagKindStructInstance, 0, 0},
			{2, uiTypeNeg, unionInjectionValueNominal, semanticabi.TagKindStructInstance, 0, 0},
			{3, uiTypeSomeI32, unionInjectionValueNominal, semanticabi.TagKindStructInstance, 0, 4},
			{4, uiTypeNone, unionInjectionValueNominal, semanticabi.TagKindStructInstance, 0, 0},
			{5, uiTypeI32, unionInjectionValueImmediate, semanticabi.TagKindInteger, 3, 9},
			{6, uiTypeNil, unionInjectionValueImmediate, semanticabi.TagKindNil, 0, 0},
			{7, uiTypeDivisionError, unionInjectionValueNominal, semanticabi.TagKindStructInstance, 0, 0},
			{8, uiTypeString, unionInjectionValueString, semanticabi.TagKindString, 0, 2},
			{9, uiTypeHamtLeafI32String, unionInjectionValueNominal, semanticabi.TagKindStructInstance, 0, 1},
			{10, uiTypeHamtNodeI32String, unionInjectionValueNominal, semanticabi.TagKindStructInstance, 0, 2},
			{11, uiTypeHamtEmpty, unionInjectionValueNominal, semanticabi.TagKindStructInstance, 0, 0},
			{12, uiTypeHamtCollisionI32String, unionInjectionValueNominal, semanticabi.TagKindStructInstance, 0, 3},
		},
		Sites: []unionInjectionModelSite{
			{uiSiteAddToOp, uiTypeAdd, uiTypeOp, uiTypeAdd, 1, 0},
			{uiSiteNegToOp, uiTypeNeg, uiTypeOp, uiTypeNeg, 2, 0},
			{uiSiteSomeToUserOption, uiTypeSomeI32, uiTypeUserOptionI32, uiTypeSomeT, 3, 0},
			{uiSiteNoneToUserOption, uiTypeNone, uiTypeUserOptionI32, uiTypeNone, 4, 0},
			{uiSiteI32ToBuiltinOption, uiTypeI32, uiTypeBuiltinOptionI32, uiTypeBuiltinT, 5, 0},
			{uiSiteNilToBuiltinOption, uiTypeNil, uiTypeBuiltinOptionI32, uiTypeNil, 6, 0},
			{uiSiteI32ToResult, uiTypeI32, uiTypeResultI32, uiTypeResultT, 5, 0},
			{uiSiteErrorToResult, uiTypeDivisionError, uiTypeResultI32, uiTypeError, 7, 0},
			{uiSiteStringToVal, uiTypeString, uiTypeVal, uiTypeString, 8, 0},
			{uiSiteI32ToVal, uiTypeI32, uiTypeVal, uiTypeI32, 5, 0},
			{uiSiteLeafToHamt, uiTypeHamtLeafI32String, uiTypeHamtSlotI32String, uiTypeHamtLeafKV, 9, 0},
			{uiSiteNodeToHamt, uiTypeHamtNodeI32String, uiTypeHamtSlotI32String, uiTypeHamtNodeKV, 10, 0},
			{uiSiteEmptyToHamt, uiTypeHamtEmpty, uiTypeHamtSlotI32String, uiTypeHamtEmpty, 11, 0},
			{uiSiteCollisionToHamt, uiTypeHamtCollisionI32String, uiTypeHamtSlotI32String, uiTypeHamtCollisionKV, 12, 0},
			{uiSiteDynamic, 0, 0, 0, 0, unionInjectionSiteDynamic},
		},
	}
}

func newUnionInjectionModelExecutor(t *testing.T, program unionInjectionModelProgram) *unionInjectionModelExecutor {
	t.Helper()
	executor := &unionInjectionModelExecutor{
		heap: NewHeap(), program: program, values: make(map[uint32]semanticabi.Cell),
		evaluations: make(map[uint32]uint32),
	}
	rooted := make([]semanticabi.Cell, 0, len(program.Values))
	for _, value := range program.Values {
		var cell semanticabi.Cell
		var err error
		switch value.Kind {
		case unionInjectionValueImmediate:
			cell, err = semanticabi.ImmediateCell(value.Tag, value.Aux, value.Payload)
		case unionInjectionValueString:
			cell, err = newUnionInjectionModelString(executor.heap, value.Payload)
		case unionInjectionValueNominal:
			fields := []semanticabi.Cell(nil)
			if value.Payload != 0 {
				fields = []semanticabi.Cell{mustUnionInjectionInteger(t, value.Payload)}
			}
			cell = mustUnionInjectionStruct(t, executor.heap, value.Type, fields...)
		default:
			err = fmt.Errorf("unknown modeled value kind %d", value.Kind)
		}
		if err != nil {
			t.Fatal(err)
		}
		executor.values[value.Slot] = cell
		rooted = append(rooted, cell)
	}
	executor.stateRoot = executor.heap.OpenRootFrame(rooted...)
	return executor
}

func (executor *unionInjectionModelExecutor) inject(siteID uint32) (semanticabi.Cell, uint32, error) {
	var site unionInjectionModelSite
	found := false
	for _, candidate := range executor.program.Sites {
		if candidate.ID == siteID {
			site, found = candidate, true
			break
		}
	}
	if !found {
		return semanticabi.Cell{}, 0, fmt.Errorf("union injection model: unknown site %d", siteID)
	}
	if site.Flags&unionInjectionSiteDynamic != 0 {
		return semanticabi.Cell{}, 0, fmt.Errorf("union injection model: dynamic site %d requires legacy selection", siteID)
	}
	variant, err := selectUnionInjectionVariant(executor.program, site)
	if err != nil {
		return semanticabi.Cell{}, 0, err
	}
	executor.evaluations[site.ID]++
	return executor.values[site.ValueSlot], variant, nil
}

func mustUnionInjectionStruct(t *testing.T, heap *Heap, typeID uint32, fields ...semanticabi.Cell) semanticabi.Cell {
	t.Helper()
	definition, err := allocate(heap, semanticabi.LayoutStructDefinition, func(values []FieldValue) error {
		return SetScalar(semanticabi.LayoutStructDefinition, values, "definition", uint64(typeID))
	})
	if err != nil {
		t.Fatal(err)
	}
	instance, err := allocate(heap, semanticabi.LayoutStructInstance, func(values []FieldValue) error {
		if err := SetObjects(semanticabi.LayoutStructInstance, values, "definition", definition); err != nil {
			return err
		}
		return SetCells(semanticabi.LayoutStructInstance, values, "fields", fields...)
	})
	if err != nil {
		t.Fatal(err)
	}
	cell, err := heap.Cell(semanticabi.TagKindStructInstance, instance)
	if err != nil {
		t.Fatal(err)
	}
	return cell
}

func newUnionInjectionModelString(heap *Heap, size uint64) (semanticabi.Cell, error) {
	id, err := allocate(heap, semanticabi.LayoutString, func(fields []FieldValue) error {
		return SetBytes(semanticabi.LayoutString, fields, "utf8", make([]byte, size))
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return heap.Cell(semanticabi.TagKindString, id)
}

func mustUnionInjectionInteger(t *testing.T, value uint64) semanticabi.Cell {
	t.Helper()
	cell, err := semanticabi.ImmediateCell(semanticabi.TagKindInteger, 3, value)
	if err != nil {
		t.Fatal(err)
	}
	return cell
}
