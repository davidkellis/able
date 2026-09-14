package semanticruntime

import (
	"fmt"
	"math/big"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

// This model is deliberately test-only. It proves that range syntax needs
// only typed endpoint registers, inclusivity, and ordinary Array/loop work
// before any live image or executor support is authorized.
type rangeModelContext uint8

const (
	rangeModelValueContext rangeModelContext = iota + 1
	rangeModelLoopContext
)

const (
	rangeModelInclusive uint32 = 1 << iota
	rangeModelDynamic
)

const (
	rangeModelSiteCompilerLoop uint32 = iota + 7001
	rangeModelSiteStoredValue
	rangeModelSiteFizzBuzz
	rangeModelSiteSumLoop
	rangeModelSiteInclusive
	rangeModelSiteExclusive
	rangeModelSiteDescending
	rangeModelSiteDescendingExclusive
	rangeModelSiteNegative
	rangeModelSiteRescueLoop
	rangeModelSiteDynamic
)

const (
	rangeModelExprOne uint32 = iota + 8001
	rangeModelExprThree
	rangeModelExprFour
	rangeModelExprFive
	rangeModelExprFifteen
	rangeModelExprNegativeTwo
)

const (
	rangeModelProtocolI32 uint32 = iota + 9001
)

const (
	rangeModelTargetInclusiveI32 uint32 = iota + 10001
	rangeModelTargetExclusiveI32
)

type rangeModelExpression struct {
	ID      uint32
	Aux     uint32
	Payload uint64
	Event   uint32
}

type rangeModelProtocol struct {
	ID              uint32
	StartAux        uint32
	EndAux          uint32
	OutputAux       uint32
	InclusiveTarget uint32
	ExclusiveTarget uint32
}

type rangeModelSite struct {
	ID              uint32
	StartExpression uint32
	EndExpression   uint32
	Protocol        uint32
	ElementAux      uint32
	Context         rangeModelContext
	Flags           uint32
}

type rangeModelProgram struct {
	Expressions []rangeModelExpression
	Protocols   []rangeModelProtocol
	Sites       []rangeModelSite
}

type rangeModelPreflight struct {
	StaticSites  uint32
	DynamicSites uint32
	Executable   uint32
}

type rangeModelStats struct {
	EndpointEvents    []uint32
	EndpointEvaluated map[uint32]uint32
	ProtocolTargets   []uint32
	Yielded           uint32
	OrdinaryCrossings uint32
	MaxRoots          uint64
}

type rangeModelExecutor struct {
	heap    *Heap
	program rangeModelProgram
	stats   rangeModelStats
}

func TestRangeModelIsDeterministicGeneralAndProductionNeutral(t *testing.T) {
	program := rangeFeasibilityProgram()
	if len(program.Expressions) != 6 || len(program.Protocols) != 1 || len(program.Sites) != 11 {
		t.Fatalf("range model census changed: expressions=%d protocols=%d sites=%d", len(program.Expressions), len(program.Protocols), len(program.Sites))
	}
	encoded, err := encodeRangeModel(program)
	if err != nil {
		t.Fatal(err)
	}
	again, err := encodeRangeModel(rangeFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(encoded, again) {
		t.Fatal("range model encoding is not deterministic")
	}
	decoded, err := decodeRangeModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, program) {
		t.Fatalf("decoded range model differs:\n got %#v\nwant %#v", decoded, program)
	}
	assertRangeModelFieldKinds(t)

	preflight, err := preflightRangeModel(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (rangeModelPreflight{StaticSites: 10, DynamicSites: 1}) {
		t.Fatalf("preflight = %+v", preflight)
	}
	static := decoded
	static.Sites = append([]rangeModelSite(nil), decoded.Sites[:10]...)
	preflight, err = preflightRangeModel(static)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (rangeModelPreflight{StaticSites: 10, Executable: 1}) {
		t.Fatalf("static preflight = %+v", preflight)
	}

	executor := newRangeModelExecutor(static)
	wants := map[uint32][]int64{
		rangeModelSiteCompilerLoop:        {1, 2, 3},
		rangeModelSiteStoredValue:         {1, 2, 3, 4},
		rangeModelSiteFizzBuzz:            {1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
		rangeModelSiteSumLoop:             {1, 2, 3, 4, 5},
		rangeModelSiteInclusive:           {1, 2, 3},
		rangeModelSiteExclusive:           {1, 2},
		rangeModelSiteDescending:          {3, 2, 1},
		rangeModelSiteDescendingExclusive: {3, 2},
		rangeModelSiteNegative:            {-2, -1, 0, 1},
		rangeModelSiteRescueLoop:          {1, 2, 3},
	}
	for _, site := range static.Sites {
		before := len(executor.stats.EndpointEvents)
		array, err := executor.execute(site.ID)
		if err != nil {
			t.Fatalf("site %d: %v", site.ID, err)
		}
		root, err := executor.heap.Roots().Open(RootFrames, array)
		if err != nil {
			t.Fatal(err)
		}
		got, err := rangeModelArrayValues(executor.heap, array)
		if err != nil {
			t.Fatal(err)
		}
		assertRangeModelValues(t, executor.heap, got, wants[site.ID])
		start := executor.expression(site.StartExpression)
		end := executor.expression(site.EndExpression)
		if !reflect.DeepEqual(executor.stats.EndpointEvents[before:], []uint32{start.Event, end.Event}) {
			t.Fatalf("site %d endpoint events = %v", site.ID, executor.stats.EndpointEvents[before:])
		}
		if err := executor.heap.Roots().Close(root); err != nil {
			t.Fatal(err)
		}
	}
	for _, expression := range static.Expressions {
		if got := executor.stats.EndpointEvaluated[expression.ID]; got == 0 {
			t.Fatalf("endpoint expression %d was never evaluated", expression.ID)
		}
	}
	inclusiveTargets, exclusiveTargets := 0, 0
	for _, target := range executor.stats.ProtocolTargets {
		switch target {
		case rangeModelTargetInclusiveI32:
			inclusiveTargets++
		case rangeModelTargetExclusiveI32:
			exclusiveTargets++
		default:
			t.Fatalf("unexpected range protocol target %d", target)
		}
	}
	if inclusiveTargets != 8 || exclusiveTargets != 2 {
		t.Fatalf("range target selections = inclusive:%d exclusive:%d", inclusiveTargets, exclusiveTargets)
	}
	if executor.stats.OrdinaryCrossings != 0 || executor.stats.MaxRoots == 0 {
		t.Fatalf("range stats = %+v", executor.stats)
	}
	assertRangeModelCollected(t, executor.heap)
}

func TestRangeModelTerminatesAtIntegerLimitsWithoutWrapping(t *testing.T) {
	tests := []struct {
		name      string
		aux       uint32
		start     string
		end       string
		inclusive bool
		want      []string
	}{
		{"i8_max", 1, "126", "127", true, []string{"126", "127"}},
		{"i8_min_descending", 1, "-127", "-128", true, []string{"-127", "-128"}},
		{"u8_max", 6, "254", "255", true, []string{"254", "255"}},
		{"exclusive_equal", 3, "7", "7", false, []string{}},
		{"i128_max", 5, "170141183460469231731687303715884105726", "170141183460469231731687303715884105727", true, []string{"170141183460469231731687303715884105726", "170141183460469231731687303715884105727"}},
		{"u128_max", 10, "340282366920938463463374607431768211454", "340282366920938463463374607431768211455", true, []string{"340282366920938463463374607431768211454", "340282366920938463463374607431768211455"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			heap := NewHeap()
			start := mustRangeModelInteger(t, heap, test.aux, test.start)
			end := mustRangeModelInteger(t, heap, test.aux, test.end)
			root, err := heap.Roots().Open(RootFrames, start, end)
			if err != nil {
				t.Fatal(err)
			}
			array, err := materializeRangeModel(heap, start, end, test.inclusive)
			if err != nil {
				t.Fatal(err)
			}
			if err := heap.Roots().Replace(root, start, end, array); err != nil {
				t.Fatal(err)
			}
			values, err := rangeModelArrayValues(heap, array)
			if err != nil {
				t.Fatal(err)
			}
			got := make([]string, len(values))
			for index, value := range values {
				number, valueErr := rangeModelIntegerValue(heap, value)
				if valueErr != nil {
					t.Fatal(valueErr)
				}
				got[index] = number.String()
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("values = %v, want %v", got, test.want)
			}
			if _, err := heap.Collect(); err != nil {
				t.Fatal(err)
			}
			if err := heap.Roots().Close(root); err != nil {
				t.Fatal(err)
			}
			assertRangeModelCollected(t, heap)
		})
	}
}

func TestRangeModelRejectsDynamicSiteBeforeEndpointEvaluation(t *testing.T) {
	executor := newRangeModelExecutor(rangeFeasibilityProgram())
	before := executor.heap.Stats()
	if _, err := executor.execute(rangeModelSiteDynamic); err == nil {
		t.Fatal("dynamic range site executed")
	}
	if len(executor.stats.EndpointEvents) != 0 || executor.heap.Stats() != before {
		t.Fatalf("dynamic rejection changed state: stats=%+v before=%+v after=%+v", executor.stats, before, executor.heap.Stats())
	}
}

func newRangeModelExecutor(program rangeModelProgram) *rangeModelExecutor {
	return &rangeModelExecutor{
		heap: NewHeap(), program: program,
		stats: rangeModelStats{EndpointEvaluated: make(map[uint32]uint32)},
	}
}

func (executor *rangeModelExecutor) execute(siteID uint32) (semanticabi.Cell, error) {
	site, ok := executor.site(siteID)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("range model: unknown site %d", siteID)
	}
	if site.Flags&rangeModelDynamic != 0 {
		return semanticabi.Cell{}, fmt.Errorf("range model: dynamic site %d requires pre-start legacy selection", siteID)
	}
	start, err := executor.evaluate(site.StartExpression)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	end, err := executor.evaluate(site.EndExpression)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	protocol, ok := executor.protocol(site.Protocol)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("range model: missing frozen protocol %d", site.Protocol)
	}
	target := protocol.ExclusiveTarget
	if site.Flags&rangeModelInclusive != 0 {
		target = protocol.InclusiveTarget
	}
	executor.stats.ProtocolTargets = append(executor.stats.ProtocolTargets, target)
	array, err := materializeRangeModel(executor.heap, start, end, site.Flags&rangeModelInclusive != 0)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	values, err := rangeModelArrayValues(executor.heap, array)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	executor.stats.Yielded += uint32(len(values))
	root, err := executor.heap.Roots().Open(RootFrames, start, end, array)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if roots := uint64(len(executor.heap.EnumerateRoots())); roots > executor.stats.MaxRoots {
		executor.stats.MaxRoots = roots
	}
	if err := executor.heap.Roots().Close(root); err != nil {
		return semanticabi.Cell{}, err
	}
	return array, nil
}

func (executor *rangeModelExecutor) evaluate(id uint32) (semanticabi.Cell, error) {
	expression, ok := executor.expressionRecord(id)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("range model: unknown endpoint expression %d", id)
	}
	executor.stats.EndpointEvents = append(executor.stats.EndpointEvents, expression.Event)
	executor.stats.EndpointEvaluated[id]++
	return semanticabi.ImmediateCell(semanticabi.TagKindInteger, expression.Aux, expression.Payload)
}

func (executor *rangeModelExecutor) expression(id uint32) rangeModelExpression {
	expression, _ := executor.expressionRecord(id)
	return expression
}

func (executor *rangeModelExecutor) expressionRecord(id uint32) (rangeModelExpression, bool) {
	for _, expression := range executor.program.Expressions {
		if expression.ID == id {
			return expression, true
		}
	}
	return rangeModelExpression{}, false
}

func (executor *rangeModelExecutor) site(id uint32) (rangeModelSite, bool) {
	for _, site := range executor.program.Sites {
		if site.ID == id {
			return site, true
		}
	}
	return rangeModelSite{}, false
}

func (executor *rangeModelExecutor) protocol(id uint32) (rangeModelProtocol, bool) {
	for _, protocol := range executor.program.Protocols {
		if protocol.ID == id {
			return protocol, true
		}
	}
	return rangeModelProtocol{}, false
}

func materializeRangeModel(heap *Heap, start, end semanticabi.Cell, inclusive bool) (semanticabi.Cell, error) {
	if start.Tag != semanticabi.TagKindInteger || end.Tag != semanticabi.TagKindInteger ||
		start.Aux&^semanticabi.CellAuxIndirect != end.Aux&^semanticabi.CellAuxIndirect {
		return semanticabi.Cell{}, fmt.Errorf("range model: endpoints must share an integer type")
	}
	aux := start.Aux &^ semanticabi.CellAuxIndirect
	startValue, err := rangeModelIntegerValue(heap, start)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	endValue, err := rangeModelIntegerValue(heap, end)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	step := big.NewInt(1)
	if startValue.Cmp(endValue) > 0 {
		step.Neg(step)
	}
	current := new(big.Int).Set(startValue)
	elements := make([]semanticabi.Cell, 0)
	for {
		comparison := current.Cmp(endValue)
		if step.Sign() > 0 && (comparison > 0 || !inclusive && comparison == 0) ||
			step.Sign() < 0 && (comparison < 0 || !inclusive && comparison == 0) {
			break
		}
		value, valueErr := newRangeModelInteger(heap, aux, current)
		if valueErr != nil {
			return semanticabi.Cell{}, valueErr
		}
		elements = append(elements, value)
		if inclusive && comparison == 0 {
			break
		}
		if len(elements) > 100000 {
			return semanticabi.Cell{}, fmt.Errorf("range model: feasibility materialization bound exceeded")
		}
		current = new(big.Int).Add(current, step)
	}
	fields, err := NewFields(semanticabi.LayoutArray)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetCells(semanticabi.LayoutArray, fields, "elements", elements...); err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetScalar(semanticabi.LayoutArray, fields, "element_type", uint64(aux)); err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetScalar(semanticabi.LayoutArray, fields, "revision", 0); err != nil {
		return semanticabi.Cell{}, err
	}
	id, err := heap.AllocateLayout(semanticabi.LayoutArray, fields)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return semanticabi.ReferenceCell(semanticabi.TagKindArray, aux, id)
}

func newRangeModelInteger(heap *Heap, aux uint32, value *big.Int) (semanticabi.Cell, error) {
	bits, signed, ok := rangeModelIntegerKind(aux)
	if !ok || !rangeModelIntegerFits(value, bits, signed) {
		return semanticabi.Cell{}, fmt.Errorf("range model: integer %s does not fit format %d", value, aux)
	}
	encoded := new(big.Int).Set(value)
	if encoded.Sign() < 0 {
		encoded.Add(encoded, new(big.Int).Lsh(big.NewInt(1), uint(bits)))
	}
	if bits <= 64 {
		return semanticabi.ImmediateCell(semanticabi.TagKindInteger, aux, encoded.Uint64())
	}
	payload := make([]byte, 16)
	bigEndian := encoded.FillBytes(make([]byte, 16))
	for index := range payload {
		payload[index] = bigEndian[len(bigEndian)-1-index]
	}
	fields, err := NewFields(semanticabi.LayoutWideScalar)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetScalar(semanticabi.LayoutWideScalar, fields, "format", uint64(aux)); err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetBytes(semanticabi.LayoutWideScalar, fields, "payload", payload); err != nil {
		return semanticabi.Cell{}, err
	}
	id, err := heap.AllocateLayout(semanticabi.LayoutWideScalar, fields)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return semanticabi.IndirectImmediateCell(semanticabi.TagKindInteger, aux, id)
}

func rangeModelIntegerValue(heap *Heap, cell semanticabi.Cell) (*big.Int, error) {
	if cell.Tag != semanticabi.TagKindInteger {
		return nil, fmt.Errorf("range model: endpoint tag %d is not integer", cell.Tag)
	}
	aux := cell.Aux &^ semanticabi.CellAuxIndirect
	bits, signed, ok := rangeModelIntegerKind(aux)
	if !ok {
		return nil, fmt.Errorf("range model: unknown integer format %d", aux)
	}
	encoded := new(big.Int)
	if cell.IsIndirectImmediate() {
		object, err := heap.Resolve(semanticabi.ObjectID(cell.Payload))
		if err != nil {
			return nil, err
		}
		if object.LayoutID != semanticabi.LayoutWideScalar || len(object.Fields) < 2 || len(object.Fields[1].Bytes) != 16 {
			return nil, fmt.Errorf("range model: malformed wide endpoint")
		}
		little := object.Fields[1].Bytes
		bigEndian := make([]byte, len(little))
		for index := range little {
			bigEndian[index] = little[len(little)-1-index]
		}
		encoded.SetBytes(bigEndian)
	} else {
		encoded.SetUint64(cell.Payload)
		if bits < 64 {
			mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits)), big.NewInt(1))
			encoded.And(encoded, mask)
		}
	}
	if signed && encoded.Bit(bits-1) != 0 {
		encoded.Sub(encoded, new(big.Int).Lsh(big.NewInt(1), uint(bits)))
	}
	return encoded, nil
}

func newRangeModelImmediateValue(aux uint32, payload uint64) *big.Int {
	bits, signed, ok := rangeModelIntegerKind(aux)
	if !ok {
		return new(big.Int)
	}
	value := new(big.Int).SetUint64(payload)
	if bits < 64 {
		mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits)), big.NewInt(1))
		value.And(value, mask)
	}
	if signed && value.Bit(bits-1) != 0 {
		value.Sub(value, new(big.Int).Lsh(big.NewInt(1), uint(bits)))
	}
	return value
}

func rangeModelIntegerKind(aux uint32) (bits int, signed bool, ok bool) {
	switch aux {
	case 0, 4, 11:
		return 64, true, true
	case 1:
		return 8, true, true
	case 2:
		return 16, true, true
	case 3:
		return 32, true, true
	case 5:
		return 128, true, true
	case 6:
		return 8, false, true
	case 7:
		return 16, false, true
	case 8:
		return 32, false, true
	case 9, 12:
		return 64, false, true
	case 10:
		return 128, false, true
	default:
		return 0, false, false
	}
}

func rangeModelIntegerFits(value *big.Int, bits int, signed bool) bool {
	if !signed {
		return value.Sign() >= 0 && value.BitLen() <= bits
	}
	min := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), uint(bits-1)))
	max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits-1)), big.NewInt(1))
	return value.Cmp(min) >= 0 && value.Cmp(max) <= 0
}

func rangeModelArrayValues(heap *Heap, cell semanticabi.Cell) ([]semanticabi.Cell, error) {
	if cell.Tag != semanticabi.TagKindArray {
		return nil, fmt.Errorf("range model: value is not Array")
	}
	object, err := heap.Resolve(semanticabi.ObjectID(cell.Payload))
	if err != nil {
		return nil, err
	}
	if object.LayoutID != semanticabi.LayoutArray || len(object.Fields) == 0 {
		return nil, fmt.Errorf("range model: malformed Array")
	}
	return append([]semanticabi.Cell(nil), object.Fields[0].Cells...), nil
}

func mustRangeModelInteger(t *testing.T, heap *Heap, aux uint32, raw string) semanticabi.Cell {
	t.Helper()
	value, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		t.Fatalf("invalid test integer %q", raw)
	}
	cell, err := newRangeModelInteger(heap, aux, value)
	if err != nil {
		t.Fatal(err)
	}
	return cell
}

func assertRangeModelValues(t *testing.T, heap *Heap, cells []semanticabi.Cell, want []int64) {
	t.Helper()
	got := make([]int64, len(cells))
	for index, cell := range cells {
		value, err := rangeModelIntegerValue(heap, cell)
		if err != nil {
			t.Fatal(err)
		}
		got[index] = value.Int64()
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("range values = %v, want %v", got, want)
	}
}

func assertRangeModelCollected(t *testing.T, heap *Heap) {
	t.Helper()
	collection, err := heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if heap.Stats().LiveObjects != 0 {
		t.Fatalf("range heap retained objects after collection: %+v %+v", collection, heap.Stats())
	}
}

func rangeFeasibilityProgram() rangeModelProgram {
	const i32 = uint32(3)
	expressions := []rangeModelExpression{
		{rangeModelExprOne, i32, 1, 1},
		{rangeModelExprThree, i32, 3, 3},
		{rangeModelExprFour, i32, 4, 4},
		{rangeModelExprFive, i32, 5, 5},
		{rangeModelExprFifteen, i32, 15, 15},
		{rangeModelExprNegativeTwo, i32, ^uint64(1), 2},
	}
	site := func(id, start, end uint32, context rangeModelContext, inclusive bool) rangeModelSite {
		flags := uint32(0)
		if inclusive {
			flags = rangeModelInclusive
		}
		return rangeModelSite{id, start, end, rangeModelProtocolI32, i32, context, flags}
	}
	return rangeModelProgram{
		Expressions: expressions,
		Protocols: []rangeModelProtocol{{
			rangeModelProtocolI32, i32, i32, i32,
			rangeModelTargetInclusiveI32, rangeModelTargetExclusiveI32,
		}},
		Sites: []rangeModelSite{
			site(rangeModelSiteCompilerLoop, rangeModelExprOne, rangeModelExprThree, rangeModelLoopContext, true),
			site(rangeModelSiteStoredValue, rangeModelExprOne, rangeModelExprFour, rangeModelValueContext, true),
			site(rangeModelSiteFizzBuzz, rangeModelExprOne, rangeModelExprFifteen, rangeModelLoopContext, true),
			site(rangeModelSiteSumLoop, rangeModelExprOne, rangeModelExprFive, rangeModelLoopContext, true),
			site(rangeModelSiteInclusive, rangeModelExprOne, rangeModelExprThree, rangeModelLoopContext, true),
			site(rangeModelSiteExclusive, rangeModelExprOne, rangeModelExprThree, rangeModelLoopContext, false),
			site(rangeModelSiteDescending, rangeModelExprThree, rangeModelExprOne, rangeModelLoopContext, true),
			site(rangeModelSiteDescendingExclusive, rangeModelExprThree, rangeModelExprOne, rangeModelLoopContext, false),
			site(rangeModelSiteNegative, rangeModelExprNegativeTwo, rangeModelExprOne, rangeModelLoopContext, true),
			site(rangeModelSiteRescueLoop, rangeModelExprOne, rangeModelExprThree, rangeModelLoopContext, true),
			{ID: rangeModelSiteDynamic, Context: rangeModelLoopContext, Flags: rangeModelDynamic},
		},
	}
}
