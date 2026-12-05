package semanticruntime

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"testing"
	"time"
	"unsafe"

	"able/interpreter-go/internal/semanticabi"
)

// preparedPrimitiveConstantModel remains the independent test oracle for the
// live per-code table. It keeps eligibility and fallback expectations separate
// from the production implementation.
type preparedPrimitiveConstantModel struct {
	value executionValue
	ready bool
}

type preparedPrimitiveConstantTableModel []preparedPrimitiveConstantModel

type primitiveConstantStaticRow struct {
	Application       string `json:"application"`
	Images            int    `json:"images"`
	Constants         int    `json:"constants"`
	PreparedConstants int    `json:"prepared_constants"`
	LoadSites         int    `json:"load_sites"`
	PreparedLoadSites int    `json:"prepared_load_sites"`
}

type primitiveConstantCapturedQuery struct {
	Tag   uint32 `json:"tag"`
	Aux   uint32 `json:"aux"`
	Loads uint64 `json:"loads"`
	model preparedPrimitiveConstantModel
}

type primitiveConstantCapturedApplication struct {
	Name       string                           `json:"application"`
	TotalLoads uint64                           `json:"total_loads"`
	Immediate  uint64                           `json:"immediate_loads"`
	Wide       uint64                           `json:"wide_loads"`
	Strings    uint64                           `json:"string_loads"`
	Fallback   uint64                           `json:"fallback_loads"`
	Queries    []primitiveConstantCapturedQuery `json:"queries"`
}

var primitiveConstantModelSink executionValue

func preparePrimitiveConstantModel(constant semanticabi.ConstantRecord) preparedPrimitiveConstantModel {
	switch constant.Tag {
	case semanticabi.TagKindBool, semanticabi.TagKindNil, semanticabi.TagKindVoid,
		semanticabi.TagKindChar, semanticabi.TagKindFloat:
	case semanticabi.TagKindInteger:
		if integerKind(constant.Aux).bits > 64 {
			return preparedPrimitiveConstantModel{}
		}
	default:
		return preparedPrimitiveConstantModel{}
	}
	value, err := (&Executor{}).loadConstant(constant)
	if err != nil {
		return preparedPrimitiveConstantModel{}
	}
	return preparedPrimitiveConstantModel{value: value, ready: true}
}

func preparePrimitiveConstantTableModel(
	constants []semanticabi.ConstantRecord,
) preparedPrimitiveConstantTableModel {
	result := make(preparedPrimitiveConstantTableModel, len(constants))
	for index, constant := range constants {
		result[index] = preparePrimitiveConstantModel(constant)
	}
	return result
}

func (model preparedPrimitiveConstantModel) load(
	executor *Executor,
	constant semanticabi.ConstantRecord,
) (executionValue, error) {
	if model.ready {
		return model.value, nil
	}
	return executor.loadConstant(constant)
}

func TestPreparedPrimitiveConstantsPreserveValuesErrorsAndFallbacks(t *testing.T) {
	float := func(bits uint64) []byte {
		data := make([]byte, 8)
		binary.LittleEndian.PutUint64(data, bits)
		return data
	}
	tests := []struct {
		name     string
		constant semanticabi.ConstantRecord
		ready    bool
	}{
		{"bool_false_empty", semanticabi.ConstantRecord{Tag: semanticabi.TagKindBool}, true},
		{"bool_true_noncanonical", semanticabi.ConstantRecord{Tag: semanticabi.TagKindBool, Data: []byte{2, 3}}, true},
		{"nil_ignores_payload", semanticabi.ConstantRecord{Tag: semanticabi.TagKindNil, Aux: 9, Data: []byte{1}}, true},
		{"void_ignores_payload", semanticabi.ConstantRecord{Tag: semanticabi.TagKindVoid, Aux: 9, Data: []byte{1}}, true},
		{"char_ascii", semanticabi.ConstantRecord{Tag: semanticabi.TagKindChar, Data: []byte("A")}, true},
		{"char_multibyte", semanticabi.ConstantRecord{Tag: semanticabi.TagKindChar, Data: []byte("λtail")}, true},
		{"char_invalid_nonempty", semanticabi.ConstantRecord{Tag: semanticabi.TagKindChar, Data: []byte{0xff}}, true},
		{"char_empty_error", semanticabi.ConstantRecord{Tag: semanticabi.TagKindChar}, false},
		{"float_positive_zero", semanticabi.ConstantRecord{Tag: semanticabi.TagKindFloat, Aux: 2, Data: float(0)}, true},
		{"float_negative_zero", semanticabi.ConstantRecord{Tag: semanticabi.TagKindFloat, Aux: 2, Data: float(1 << 63)}, true},
		{"float_nan_bits", semanticabi.ConstantRecord{Tag: semanticabi.TagKindFloat, Aux: 2, Data: float(math.Float64bits(math.NaN()))}, true},
		{"float_short_error", semanticabi.ConstantRecord{Tag: semanticabi.TagKindFloat, Aux: 2, Data: make([]byte, 7)}, false},
		{"integer_i8", semanticabi.ConstantRecord{Tag: semanticabi.TagKindInteger, Aux: 1, Data: []byte{0, 0x7f}}, true},
		{"integer_negative_i64", semanticabi.ConstantRecord{Tag: semanticabi.TagKindInteger, Aux: 4, Data: []byte{1, 1}}, true},
		{"integer_u64", semanticabi.ConstantRecord{Tag: semanticabi.TagKindInteger, Aux: 9, Data: []byte{0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}}, true},
		{"integer_default_aux", semanticabi.ConstantRecord{Tag: semanticabi.TagKindInteger, Aux: 99, Data: []byte{0, 7}}, true},
		{"integer_truncates_high_bytes", semanticabi.ConstantRecord{Tag: semanticabi.TagKindInteger, Aux: 4, Data: []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}}, true},
		{"integer_empty_error", semanticabi.ConstantRecord{Tag: semanticabi.TagKindInteger, Aux: 4}, false},
		{"wide_i128_fallback", semanticabi.ConstantRecord{Tag: semanticabi.TagKindInteger, Aux: 5, Data: []byte{0, 1}}, false},
		{"wide_u128_fallback", semanticabi.ConstantRecord{Tag: semanticabi.TagKindInteger, Aux: 10, Data: []byte{0, 1}}, false},
		{"string_fallback", semanticabi.ConstantRecord{Tag: semanticabi.TagKindString, Data: []byte("stable")}, false},
		{"unsupported_fallback", semanticabi.ConstantRecord{Tag: 999}, false},
	}
	executor := &Executor{instance: &Instance{heap: NewHeap()}}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := preparePrimitiveConstantModel(test.constant)
			live := preparePrimitiveConstants([]semanticabi.ConstantRecord{test.constant})
			liveReady := len(live) != 0 && live[0].cell.Tag != 0
			if model.ready != test.ready {
				t.Fatalf("ready=%t, want %t", model.ready, test.ready)
			}
			if liveReady != model.ready {
				t.Fatalf("live ready=%t model ready=%t", liveReady, model.ready)
			}
			if model.ready {
				want, err := executor.loadConstant(test.constant)
				if err != nil {
					t.Fatal(err)
				}
				got, err := model.load(executor, test.constant)
				if err != nil || got != want {
					t.Fatalf("model=%+v err=%v, want=%+v", got, err, want)
				}
				if live[0] != want {
					t.Fatalf("live=%+v, want=%+v", live[0], want)
				}
				return
			}
			if test.constant.Tag == semanticabi.TagKindString ||
				integerKind(test.constant.Aux).bits > 64 && test.constant.Tag == semanticabi.TagKindInteger {
				return
			}
			_, wantErr := executor.loadConstant(test.constant)
			_, gotErr := model.load(executor, test.constant)
			if (gotErr == nil) != (wantErr == nil) ||
				gotErr != nil && gotErr.Error() != wantErr.Error() {
				t.Fatalf("model error=%v, want=%v", gotErr, wantErr)
			}
		})
	}
}

func TestPreparedPrimitiveConstantsAreCopyOnlyZeroAllocationAndRootNeutral(t *testing.T) {
	constants := []semanticabi.ConstantRecord{
		{Tag: semanticabi.TagKindBool, Data: []byte{1}},
		{Tag: semanticabi.TagKindNil},
		{Tag: semanticabi.TagKindVoid},
		{Tag: semanticabi.TagKindChar, Data: []byte("λ")},
		{Tag: semanticabi.TagKindFloat, Aux: 2, Data: []byte{0, 0, 0, 0, 0, 0, 240, 63}},
		{Tag: semanticabi.TagKindInteger, Aux: 4, Data: []byte{1, 0x7f}},
	}
	first := preparePrimitiveConstantTableModel(constants)
	second := preparePrimitiveConstantTableModel(constants)
	live := preparePrimitiveConstants(constants)
	for index := range first {
		if !first[index].ready || first[index] != second[index] {
			t.Fatalf("entry %d first=%+v second=%+v", index, first[index], second[index])
		}
		if live[index] != first[index].value {
			t.Fatalf("entry %d live=%+v model=%+v", index, live[index], first[index].value)
		}
	}
	constants[5].Data[1] = 1
	if first[5].value != second[5].value || live[5] != first[5].value {
		t.Fatal("prepared value aliases source constant bytes")
	}
	heap := NewHeap()
	executor := &Executor{instance: &Instance{heap: heap}}
	before := heap.Stats()
	allocations := testing.AllocsPerRun(10_000, func() {
		for index, constant := range constants {
			primitiveConstantModelSink, _ = first[index].load(executor, constant)
		}
	})
	if allocations != 0 {
		t.Fatalf("prepared immediate load allocations=%f", allocations)
	}
	liveAllocations := testing.AllocsPerRun(10_000, func() {
		for index := range live {
			primitiveConstantModelSink = live[index]
		}
	})
	if liveAllocations != 0 {
		t.Fatalf("live prepared immediate load allocations=%f", liveAllocations)
	}
	if heap.Stats() != before || len(heap.EnumerateRoots()) != 0 {
		t.Fatalf("heap changed: before=%+v after=%+v roots=%+v",
			before, heap.Stats(), heap.EnumerateRoots())
	}
	collection, err := heap.Collect()
	if err != nil || collection.Reachable != 0 || heap.Stats() != before {
		t.Fatalf("collection=%+v stats=%+v err=%v", collection, heap.Stats(), err)
	}
	withoutTable := unsafe.Sizeof(struct {
		image        *semanticabi.Image
		instructions []executableInstruction
		closures     []*executableCode
		callables    []uint32
		blockStart   []int
		blockEnd     []int
		maxArgs      int
		framePool    []*executionFrame
	}{})
	withTable := unsafe.Sizeof(executableCode{})
	if withTable != withoutTable+unsafe.Sizeof([]executionValue{}) {
		t.Fatalf("prepared table code size: without=%d with=%d slice=%d",
			withoutTable, withTable, unsafe.Sizeof([]executionValue{}))
	}
	withoutCodeTable := unsafe.Sizeof(struct {
		opcode      uint16
		operands    []uint32
		source      uint32
		name        string
		typeName    string
		packageName string
		dispatch    callDispatch
		second      callDispatch
		closure     *executableCode
		callable    uint32
		effectKind  EffectKind
		resultKnown bool
		upcast      uint32
		resultAux   uint32
	}{})
	if got := unsafe.Sizeof(executableInstruction{}); got != withoutCodeTable {
		t.Fatalf("prepared constants grew instruction: got=%d want=%d",
			got, withoutCodeTable)
	}
}

func TestPreparedPrimitiveConstantsCoverTwelveApplicationImages(t *testing.T) {
	applications := primitiveConstantApplicationNames()
	rows := make([]primitiveConstantStaticRow, 0, len(applications))
	var images, constants, preparedConstants, loadSites, preparedLoadSites int
	for index, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(15_100+index))
		instance, err := NewInstanceForProgram(program, FeatureSupport())
		if err != nil {
			t.Fatalf("%s instance: %v", application, err)
		}
		executor, err := NewExecutor(instance, HostServices{})
		if err != nil {
			t.Fatalf("%s executor: %v", application, err)
		}
		row := primitiveConstantStaticRow{Application: application}
		visited := make(map[*executableCode]bool)
		var visit func(*executableCode)
		visit = func(code *executableCode) {
			if code == nil || visited[code] {
				return
			}
			visited[code] = true
			row.Images++
			table := preparePrimitiveConstantTableModel(code.image.Constants)
			if len(code.preparedConstants) != 0 && len(code.preparedConstants) != len(table) {
				t.Fatalf("%s live table=%d model table=%d",
					application, len(code.preparedConstants), len(table))
			}
			row.Constants += len(table)
			for constantIndex, model := range table {
				live := executionValue{}
				if len(code.preparedConstants) != 0 {
					live = code.preparedConstants[constantIndex]
				}
				if !model.ready {
					if live.cell.Tag != 0 {
						t.Fatalf("%s constant %d unexpectedly prepared: %+v",
							application, constantIndex, live)
					}
					continue
				}
				row.PreparedConstants++
				want, loadErr := executor.loadConstant(code.image.Constants[constantIndex])
				if loadErr != nil || model.value != want {
					t.Fatalf("%s constant %d model=%+v want=%+v err=%v",
						application, constantIndex, model, want, loadErr)
				}
				if live != want {
					t.Fatalf("%s constant %d live=%+v want=%+v",
						application, constantIndex, live, want)
				}
			}
			for _, instruction := range code.instructions {
				if instruction.opcode != semanticabi.OpLoadConst {
					continue
				}
				row.LoadSites++
				if table[instruction.operands[1]].ready {
					row.PreparedLoadSites++
				}
			}
			for _, closure := range code.closures {
				visit(closure)
			}
		}
		for _, code := range executor.functions {
			visit(code)
		}
		for _, code := range executor.initializers {
			visit(code)
		}
		for _, callable := range executor.callables {
			visit(callable.code)
		}
		if row.PreparedConstants == 0 || row.PreparedLoadSites == 0 {
			t.Fatalf("%s has no prepared reach: %+v", application, row)
		}
		images += row.Images
		constants += row.Constants
		preparedConstants += row.PreparedConstants
		loadSites += row.LoadSites
		preparedLoadSites += row.PreparedLoadSites
		rows = append(rows, row)
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	digestText := hex.EncodeToString(digest[:])
	t.Logf("rows=%s", encoded)
	t.Logf("applications=%d images=%d constants=%d prepared_constants=%d load_sites=%d prepared_load_sites=%d sha256=%s",
		len(rows), images, constants, preparedConstants, loadSites,
		preparedLoadSites, digestText)
	// Checked module bindings expose the existing Array.with_capacity call in
	// array_slice_window. The isolated comparison retains the historical 402
	// image inventory in graalvm-checked-function-exports.md.
	const wantDigest = "f5c21b7c9978e2fa967ba615f8a3d3b984c24013d79f2be52086bf393fce5ee5"
	if len(rows) != 12 || images != 403 || constants != 745 ||
		preparedConstants != 646 || loadSites != 1143 || preparedLoadSites != 907 ||
		digestText != wantDigest {
		t.Fatalf("static inventory drifted: applications=%d images=%d constants=%d prepared=%d load_sites=%d prepared_load_sites=%d digest=%s",
			len(rows), images, constants, preparedConstants, loadSites,
			preparedLoadSites, digestText)
	}
}

func TestPreparedPrimitiveConstantsPreserveCapturedDynamicReach(t *testing.T) {
	applications := primitiveConstantCapturedApplications()
	var total, immediate uint64
	material := 0
	for _, application := range applications {
		var queryLoads uint64
		for _, query := range application.Queries {
			if !query.model.ready {
				t.Fatalf("%s query tag=%d aux=%d is not prepared",
					application.Name, query.Tag, query.Aux)
			}
			queryLoads += query.Loads
		}
		if queryLoads != application.Immediate ||
			application.TotalLoads != application.Immediate+application.Wide+
				application.Strings+application.Fallback {
			t.Fatalf("%s captured totals drifted: %+v query_loads=%d",
				application.Name, application, queryLoads)
		}
		if application.Immediate >= 100_000 {
			material++
		}
		total += application.TotalLoads
		immediate += application.Immediate
	}
	encoded, err := json.Marshal(applications)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	digestText := hex.EncodeToString(digest[:])
	t.Logf("applications=%d total_loads=%d immediate_loads=%d material=%d sha256=%s",
		len(applications), total, immediate, material, digestText)
	const wantDigest = "41a2eaace248235d7a6b18cf32aafa910c55eb58f1f3a9399a0e0c8faf619bda"
	if len(applications) != 12 || total != 56_668_531 ||
		immediate != 55_668_370 || material != 12 || digestText != wantDigest {
		t.Fatalf("dynamic inventory drifted: applications=%d total=%d immediate=%d material=%d digest=%s",
			len(applications), total, immediate, material, digestText)
	}
}

func TestPreparedPrimitiveConstantModelMeasuresCapturedDynamicMix(t *testing.T) {
	executor := &Executor{}
	for _, application := range primitiveConstantCapturedApplications() {
		current, model := measurePrimitiveConstantApplication(executor, application)
		if model >= current {
			t.Fatalf("%s current=%.3f ns/load model=%.3f ns/load",
				application.Name, current, model)
		}
		t.Logf("application=%s current_ns_load=%.3f model_ns_load=%.3f speedup=%.3fx",
			application.Name, current, model, current/model)
	}
}

func primitiveConstantApplicationNames() []string {
	return []string{
		"array_slice_window", "concurrent_audio_voices", "concurrent_packet_codecs",
		"concurrent_scene_tiles", "concurrent_state_machines",
		"concurrent_stateful_pipeline", "concurrent_tree_folds", "distance_field",
		"fixed_width_128", "future_await_race", "future_pipeline", "mutex_ledger",
	}
}

func primitiveConstantCapturedApplications() []primitiveConstantCapturedApplication {
	query := func(tag, aux uint32, loads uint64) primitiveConstantCapturedQuery {
		constant := primitiveConstantRepresentative(tag, aux)
		return primitiveConstantCapturedQuery{
			Tag: tag, Aux: aux, Loads: loads,
			model: preparePrimitiveConstantModel(constant),
		}
	}
	application := func(
		name string, total, immediate, wide, strings, fallback uint64,
		queries ...primitiveConstantCapturedQuery,
	) primitiveConstantCapturedApplication {
		return primitiveConstantCapturedApplication{
			Name: name, TotalLoads: total, Immediate: immediate, Wide: wide,
			Strings: strings, Fallback: fallback, Queries: queries,
		}
	}
	return []primitiveConstantCapturedApplication{
		application("array_slice_window", 2462092, 2462091, 0, 1, 0,
			query(4, 0, 912522), query(5, 0, 288261), query(6, 0, 661300),
			query(6, 4, 312002), query(6, 9, 288006)),
		application("concurrent_audio_voices", 1665619, 1665590, 0, 29, 0,
			query(4, 0, 32772), query(5, 0, 1), query(6, 0, 32775),
			query(6, 4, 1600040), query(6, 9, 2)),
		application("concurrent_packet_codecs", 858319, 858282, 0, 37, 0,
			query(4, 0, 71695), query(5, 0, 32773), query(6, 0, 120874),
			query(6, 4, 632938), query(6, 9, 2)),
		application("concurrent_scene_tiles", 566147, 566125, 0, 22, 0,
			query(4, 0, 12676), query(5, 0, 1), query(6, 0, 12682),
			query(6, 4, 540764), query(6, 9, 2)),
		application("concurrent_state_machines", 248366, 248353, 0, 13, 0,
			query(4, 0, 8196), query(5, 0, 1), query(6, 0, 3),
			query(6, 4, 240151), query(6, 9, 2)),
		application("concurrent_stateful_pipeline", 213066, 213048, 0, 18, 0,
			query(4, 0, 4105), query(5, 0, 4101), query(6, 0, 12302),
			query(6, 4, 192538), query(6, 9, 2)),
		application("concurrent_tree_folds", 438412, 438391, 0, 21, 0,
			query(4, 0, 53252), query(5, 0, 16377), query(6, 0, 110996),
			query(6, 4, 257764), query(6, 9, 2)),
		application("distance_field", 24000014, 24000012, 2, 0, 0,
			query(4, 0, 5999977), query(6, 0, 4000004), query(6, 3, 1),
			query(6, 4, 1), query(6, 9, 2), query(7, 2, 14000027)),
		application("fixed_width_128", 22104819, 21104813, 4, 1000002, 0,
			query(2, 0, 1875001), query(4, 0, 5566906), query(5, 0, 1000003),
			query(6, 0, 10662893), query(6, 4, 2000000), query(6, 9, 10)),
		application("future_await_race", 130287, 130285, 0, 2, 0,
			query(4, 0, 18722), query(5, 0, 1), query(6, 0, 1),
			query(6, 4, 111559), query(6, 9, 2)),
		application("future_pipeline", 2711601, 2711596, 0, 5, 0,
			query(4, 0, 548876), query(5, 0, 1), query(6, 0, 3),
			query(6, 4, 2162714), query(6, 9, 2)),
		application("mutex_ledger", 1269789, 1269784, 0, 5, 0,
			query(4, 0, 212996), query(5, 0, 8193), query(6, 4, 1048593),
			query(6, 9, 2)),
	}
}

func primitiveConstantRepresentative(tag, aux uint32) semanticabi.ConstantRecord {
	constant := semanticabi.ConstantRecord{Tag: tag, Aux: aux}
	switch tag {
	case semanticabi.TagKindBool:
		constant.Data = []byte{1}
	case semanticabi.TagKindChar:
		constant.Data = []byte("λ")
	case semanticabi.TagKindFloat:
		constant.Data = make([]byte, 8)
		binary.LittleEndian.PutUint64(constant.Data, math.Float64bits(1.25))
	case semanticabi.TagKindInteger:
		constant.Data = []byte{0, 1}
	}
	return constant
}

func measurePrimitiveConstantApplication(
	executor *Executor,
	application primitiveConstantCapturedApplication,
) (float64, float64) {
	const samples = 7
	var currentTotal, modelTotal time.Duration
	scale := max(uint64(1), application.Immediate/1_000_000)
	measure := func(prepared bool) time.Duration {
		started := time.Now()
		for _, query := range application.Queries {
			constant := primitiveConstantRepresentative(query.Tag, query.Aux)
			loads := max(uint64(1), query.Loads/scale)
			for range loads {
				if prepared {
					primitiveConstantModelSink, _ = query.model.load(executor, constant)
				} else {
					primitiveConstantModelSink, _ = executor.loadConstant(constant)
				}
			}
		}
		return time.Since(started)
	}
	for sample := 0; sample < samples; sample++ {
		if sample%2 == 0 {
			currentTotal += measure(false)
			modelTotal += measure(true)
		} else {
			modelTotal += measure(true)
			currentTotal += measure(false)
		}
	}
	loads := uint64(0)
	for _, query := range application.Queries {
		loads += max(uint64(1), query.Loads/scale)
	}
	denominator := float64(loads * samples)
	return float64(currentTotal.Nanoseconds()) / denominator,
		float64(modelTotal.Nanoseconds()) / denominator
}
