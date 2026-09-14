package semanticruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"testing"
	"time"
	"unsafe"

	"able/interpreter-go/internal/semanticabi"
)

type primitiveResultAuxQuery struct {
	Name     string             `json:"name"`
	Fallback uint32             `json:"fallback"`
	Count    uint64             `json:"count"`
	Model    primitiveResultAux `json:"-"`
}

type primitiveResultAuxApplication struct {
	Name    string                    `json:"application"`
	Queries []primitiveResultAuxQuery `json:"queries"`
}

type primitiveResultAuxInstructionRow struct {
	Application string `json:"application"`
	Opcode      string `json:"opcode"`
	Operator    string `json:"operator"`
	TypeName    string `json:"type_name"`
	Aux         uint32 `json:"aux"`
	Known       bool   `json:"known"`
	Normalizes  bool   `json:"normalizes"`
	Count       int    `json:"count"`
}

type primitiveResultAuxInventory struct {
	rows         map[string]*primitiveResultAuxInstructionRow
	visited      map[*executableCode]bool
	images       int
	instructions int
	normalizers  int
}

var primitiveResultAuxSink uint32

func TestPrimitiveResultAuxModelPreservesNamesAndFallback(t *testing.T) {
	names := []struct {
		name  string
		aux   uint32
		known bool
	}{
		{"i8", 1, true},
		{"i16", 2, true},
		{"i32", 3, true},
		{"i64", 4, true},
		{"isize", 4, true},
		{"ArrayHandle", 4, true},
		{"i128", 5, true},
		{"u8", 6, true},
		{"u16", 7, true},
		{"u32", 8, true},
		{"u64", 9, true},
		{"usize", 9, true},
		{"u128", 10, true},
		{" pkg.i64 ", 4, true},
		{"pkg.i64<T>", 4, true},
		{"dynamic", 0, false},
		{"bool", 0, false},
		{"", 0, false},
		{"Meter", 0, false},
		{"pkg.Box<i64>", 0, false},
	}
	fallbacks := []uint32{
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
		semanticabi.CellAuxIndirect,
		semanticabi.CellAuxIndirect | 3,
		semanticabi.CellAuxIndirect | 4,
		^uint32(0),
	}
	for _, test := range names {
		model := predecodePrimitiveResultAux(test.name)
		if model.aux != test.aux || model.known != test.known {
			t.Fatalf("predecode(%q)=%+v, want aux=%d known=%t",
				test.name, model, test.aux, test.known)
		}
		for _, fallback := range fallbacks {
			want := auxForType(test.name, fallback)
			if got := model.resolve(fallback); got != want {
				t.Fatalf("resolve(%q,%#x)=%#x, want %#x",
					test.name, fallback, got, want)
			}
		}
	}
	known := predecodePrimitiveResultAux("i64")
	unknown := predecodePrimitiveResultAux("dynamic")
	currentAllocs := testing.AllocsPerRun(10_000, func() {
		primitiveResultAuxSink = auxForType("i64", semanticabi.CellAuxIndirect|3)
		primitiveResultAuxSink = auxForType("dynamic", semanticabi.CellAuxIndirect|4)
	})
	modelAllocs := testing.AllocsPerRun(10_000, func() {
		primitiveResultAuxSink = known.resolve(semanticabi.CellAuxIndirect | 3)
		primitiveResultAuxSink = unknown.resolve(semanticabi.CellAuxIndirect | 4)
	})
	if currentAllocs != 0 || modelAllocs != 0 {
		t.Fatalf("allocations current=%f model=%f", currentAllocs, modelAllocs)
	}
}

func TestPrimitiveResultAuxModelLeavesCastTargetDecodingUnchanged(t *testing.T) {
	targets := []string{
		"i8", "i16", "i32", "i64", "isize", "ArrayHandle", "i128",
		"u8", "u16", "u32", "u64", "usize", "u128",
		"pkg.i64", "i64<T>", "dynamic", "bool", "Meter", "",
	}
	for _, target := range targets {
		wantAux, wantKnown := integerAuxForName(target)
		model := predecodePrimitiveResultAux(target)
		if model.aux != wantAux || model.known != wantKnown {
			t.Fatalf("cast target %q model=%+v, want aux=%d known=%t",
				target, model, wantAux, wantKnown)
		}
	}
}

func TestPrimitiveResultAuxMetadataFitsExistingInstructionPadding(t *testing.T) {
	withoutResultAux := unsafe.Sizeof(struct {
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
		upcast      uint32
	}{})
	withResultAux := unsafe.Sizeof(executableInstruction{})
	if withResultAux != withoutResultAux {
		t.Fatalf(
			"result aux grew executable instruction: without=%d with=%d",
			withoutResultAux, withResultAux,
		)
	}
}

func TestPrimitiveResultAuxModelPreservesCapturedSixApplicationDistributions(t *testing.T) {
	applications := primitiveResultAuxApplications()
	var total, known uint64
	for _, application := range applications {
		var applicationTotal, applicationKnown uint64
		for _, query := range application.Queries {
			want := auxForType(query.Name, query.Fallback)
			if got := query.Model.resolve(query.Fallback); got != want {
				t.Fatalf("%s resolve(%q,%d)=%d, want %d",
					application.Name, query.Name, query.Fallback, got, want)
			}
			applicationTotal += query.Count
			if query.Model.known {
				applicationKnown += query.Count
			}
		}
		if applicationTotal == 0 {
			t.Fatalf("%s has no captured calls", application.Name)
		}
		t.Logf("application=%s calls=%d known=%d fallback=%d",
			application.Name, applicationTotal, applicationKnown,
			applicationTotal-applicationKnown)
		total += applicationTotal
		known += applicationKnown
	}
	encoded, err := json.Marshal(applications)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	digestText := hex.EncodeToString(digest[:])
	t.Logf("applications=%d calls=%d known=%d fallback=%d bytes=%d sha256=%s",
		len(applications), total, known, total-known, len(encoded),
		digestText)
	const wantDigest = "253301d1ed7c8a96602afe40e0014bce9b664ce7eeac1061b38e8d470c32b1df"
	if len(applications) != 6 || total != 5_675_556 || known != 1_650_192 ||
		digestText != wantDigest {
		t.Fatalf("inventory applications=%d calls=%d known=%d digest=%s",
			len(applications), total, known, digestText)
	}
}

func TestPrimitiveResultAuxModelMeasuresCapturedSixApplicationDistributions(t *testing.T) {
	for _, application := range primitiveResultAuxApplications() {
		current, model := measurePrimitiveResultAuxApplication(application)
		if model >= current {
			t.Fatalf("%s current=%.3f ns/query model=%.3f ns/query",
				application.Name, current, model)
		}
		t.Logf("application=%s current_ns_query=%.3f model_ns_query=%.3f speedup=%.3fx",
			application.Name, current, model, current/model)
	}
}

func TestPrimitiveResultAuxExecutableInstructionInventory(t *testing.T) {
	applications := []string{
		"concurrent_audio_voices",
		"concurrent_packet_codecs",
		"concurrent_scene_tiles",
		"concurrent_state_machines",
		"concurrent_stateful_pipeline",
		"concurrent_tree_folds",
	}
	inventory := &primitiveResultAuxInventory{
		rows:    make(map[string]*primitiveResultAuxInstructionRow),
		visited: make(map[*executableCode]bool),
	}
	wantNormalizers := map[string]int{
		"concurrent_audio_voices":      109,
		"concurrent_packet_codecs":     124,
		"concurrent_scene_tiles":       99,
		"concurrent_state_machines":    107,
		"concurrent_stateful_pipeline": 86,
		"concurrent_tree_folds":        126,
	}
	for index, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(14_800+index))
		instance, err := NewInstanceForProgram(program, FeatureSupport())
		if err != nil {
			t.Fatalf("%s instance: %v", application, err)
		}
		executor, err := NewExecutor(instance, HostServices{})
		if err != nil {
			t.Fatalf("%s executor: %v", application, err)
		}
		before := inventory.normalizers
		for _, code := range executor.functions {
			inventory.visit(t, application, code)
		}
		for _, code := range executor.initializers {
			inventory.visit(t, application, code)
		}
		for _, callable := range executor.callables {
			inventory.visit(t, application, callable.code)
		}
		if got := inventory.normalizers - before; got != wantNormalizers[application] {
			t.Fatalf("%s normalizers=%d, want %d",
				application, got, wantNormalizers[application])
		}
	}
	rows := inventory.sortedRows()
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	digestText := hex.EncodeToString(digest[:])
	for _, row := range rows {
		t.Logf("application=%s opcode=%s operator=%s type=%s aux=%d known=%t normalizes=%t count=%d",
			row.Application, row.Opcode, row.Operator, row.TypeName,
			row.Aux, row.Known, row.Normalizes, row.Count)
	}
	t.Logf("applications=%d images=%d instructions=%d normalizers=%d rows=%d bytes=%d sha256=%s",
		len(applications), inventory.images, inventory.instructions,
		inventory.normalizers, len(rows), len(encoded), digestText)
	const wantDigest = "ebccb3b91e13f22eb8e3523508a2525ea91e228d0881f0d6b4ae1477b1637c96"
	if inventory.images != 271 || inventory.instructions != 733 ||
		inventory.normalizers != 651 || len(rows) != 80 ||
		digestText != wantDigest {
		t.Fatalf(
			"inventory images=%d instructions=%d normalizers=%d rows=%d digest=%s",
			inventory.images, inventory.instructions, inventory.normalizers,
			len(rows), digestText,
		)
	}
}

func primitiveResultAuxApplications() []primitiveResultAuxApplication {
	application := func(name string, queries ...primitiveResultAuxQuery) primitiveResultAuxApplication {
		for index := range queries {
			queries[index].Model = predecodePrimitiveResultAux(queries[index].Name)
		}
		return primitiveResultAuxApplication{Name: name, Queries: queries}
	}
	return []primitiveResultAuxApplication{
		application("concurrent_audio_voices",
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 0, Count: 32_768},
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 4, Count: 1_532_323},
			primitiveResultAuxQuery{Name: "i64", Fallback: 4, Count: 587_865},
		),
		application("concurrent_packet_codecs",
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 0, Count: 53_254},
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 3, Count: 28_674},
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 4, Count: 598_043},
			primitiveResultAuxQuery{Name: "i32", Fallback: 0, Count: 2_053},
			primitiveResultAuxQuery{Name: "i32", Fallback: 3, Count: 2_051},
			primitiveResultAuxQuery{Name: "i64", Fallback: 4, Count: 335_927},
		),
		application("concurrent_scene_tiles",
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 0, Count: 12_480},
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 4, Count: 411_672},
			primitiveResultAuxQuery{Name: "i64", Fallback: 4, Count: 395_230},
		),
		application("concurrent_state_machines",
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 4, Count: 459_752},
			primitiveResultAuxQuery{Name: "i64", Fallback: 4, Count: 24_613},
		),
		application("concurrent_stateful_pipeline",
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 0, Count: 16_384},
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 3, Count: 4},
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 4, Count: 442_368},
			primitiveResultAuxQuery{Name: "i64", Fallback: 4, Count: 81_920},
		),
		application("concurrent_tree_folds",
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 0, Count: 41_225},
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 3, Count: 24_568},
			primitiveResultAuxQuery{Name: "dynamic", Fallback: 4, Count: 371_849},
			primitiveResultAuxQuery{Name: "i32", Fallback: 0, Count: 8_192},
			primitiveResultAuxQuery{Name: "i64", Fallback: 4, Count: 212_341},
		),
	}
}

func measurePrimitiveResultAuxApplication(application primitiveResultAuxApplication) (float64, float64) {
	const samples = 7
	currentSamples := make([]float64, samples)
	modelSamples := make([]float64, samples)
	var calls uint64
	for _, query := range application.Queries {
		calls += query.Count
	}
	measureCurrent := func() float64 {
		started := time.Now()
		for _, query := range application.Queries {
			for range query.Count {
				primitiveResultAuxSink = auxForType(query.Name, query.Fallback)
			}
		}
		return float64(time.Since(started).Nanoseconds()) / float64(calls)
	}
	measureModel := func() float64 {
		started := time.Now()
		for _, query := range application.Queries {
			for range query.Count {
				primitiveResultAuxSink = query.Model.resolve(query.Fallback)
			}
		}
		return float64(time.Since(started).Nanoseconds()) / float64(calls)
	}
	for sample := 0; sample < samples; sample++ {
		if sample%2 == 0 {
			currentSamples[sample] = measureCurrent()
			modelSamples[sample] = measureModel()
		} else {
			modelSamples[sample] = measureModel()
			currentSamples[sample] = measureCurrent()
		}
	}
	sort.Float64s(currentSamples)
	sort.Float64s(modelSamples)
	return currentSamples[samples/2], modelSamples[samples/2]
}

func (inventory *primitiveResultAuxInventory) visit(
	t *testing.T,
	application string,
	code *executableCode,
) {
	if code == nil || inventory.visited[code] {
		return
	}
	inventory.visited[code] = true
	inventory.images++
	for _, instruction := range code.instructions {
		if instruction.opcode != semanticabi.OpUnaryValue &&
			instruction.opcode != semanticabi.OpBinaryValue {
			continue
		}
		inventory.instructions++
		opcode := "unary"
		normalizes := true
		if instruction.opcode == semanticabi.OpBinaryValue {
			opcode = "binary"
			normalizes = instruction.dispatch.function == semanticabi.NoIndex &&
				!isComparison(instruction.name)
		}
		if normalizes {
			inventory.normalizers++
		}
		model := predecodePrimitiveResultAux(instruction.typeName)
		actual := primitiveResultAux{
			aux: instruction.resultAux, known: instruction.resultKnown,
		}
		if normalizes {
			if actual != model {
				t.Fatalf(
					"%s %s %s result aux=%+v, want %+v",
					application, opcode, instruction.name,
					actual, model,
				)
			}
		} else if actual != (primitiveResultAux{}) {
			t.Fatalf(
				"%s %s %s excluded result aux=%+v",
				application, opcode, instruction.name, actual,
			)
		}
		key := application + "\x00" + opcode + "\x00" + instruction.name +
			"\x00" + instruction.typeName + "\x00" +
			primitiveResultAuxBool(model.known) + "\x00" +
			primitiveResultAuxBool(normalizes)
		row := inventory.rows[key]
		if row == nil {
			row = &primitiveResultAuxInstructionRow{
				Application: application,
				Opcode:      opcode,
				Operator:    instruction.name,
				TypeName:    instruction.typeName,
				Aux:         model.aux,
				Known:       model.known,
				Normalizes:  normalizes,
			}
			inventory.rows[key] = row
		}
		row.Count++
	}
	for _, closure := range code.closures {
		inventory.visit(t, application, closure)
	}
}

func (inventory *primitiveResultAuxInventory) sortedRows() []primitiveResultAuxInstructionRow {
	rows := make([]primitiveResultAuxInstructionRow, 0, len(inventory.rows))
	for _, row := range inventory.rows {
		rows = append(rows, *row)
	}
	sort.Slice(rows, func(i, j int) bool {
		left := rows[i]
		right := rows[j]
		if left.Application != right.Application {
			return left.Application < right.Application
		}
		if left.Opcode != right.Opcode {
			return left.Opcode < right.Opcode
		}
		if left.Operator != right.Operator {
			return left.Operator < right.Operator
		}
		if left.TypeName != right.TypeName {
			return left.TypeName < right.TypeName
		}
		return !left.Known && right.Known
	})
	return rows
}

func primitiveResultAuxBool(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
