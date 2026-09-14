package semanticruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/pkg/driver"
)

type liveStaticAssociationRow struct {
	Application         string `json:"application"`
	Caller              string `json:"caller"`
	Path                string `json:"path"`
	Name                string `json:"name"`
	Kind                uint32 `json:"kind"`
	Package             string `json:"package"`
	Owner               string `json:"owner"`
	Arity               uint32 `json:"arity"`
	SourceFile          string `json:"source_file"`
	SourceLine          uint32 `json:"source_line"`
	Disposition         string `json:"disposition"`
	Function            string `json:"function"`
	LegacyOwnerMismatch bool   `json:"legacy_owner_mismatch"`
	Error               string `json:"error"`
}

type liveStaticAssociationPreparationRow struct {
	Application string `json:"application"`
	Prepared    bool   `json:"prepared"`
	Error       string `json:"error"`
}

func TestLiveStaticCallAssociationEightApplicationInventory(t *testing.T) {
	applications := []string{
		"concurrent_audio_voices",
		"concurrent_graph_visitors",
		"concurrent_packet_codecs",
		"concurrent_scene_tiles",
		"concurrent_state_machines",
		"concurrent_stateful_pipeline",
		"concurrent_tree_folds",
		"versioned_telemetry_pipeline",
	}
	rows := make([]liveStaticAssociationRow, 0)
	preparation := make([]liveStaticAssociationPreparationRow, 0, len(applications))
	for index, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(12_700+index))
		executor := staticAssociationInventoryExecutor(program)
		for caller := range staticAssociationFunctionClosure(program) {
			function := program.Functions[caller]
			if len(function.Code) == 0 {
				continue
			}
			collectLiveStaticAssociationRows(
				t, executor, application, caller, "function", function.Code, &rows,
			)
		}
		maskStaticAssociationArgumentBuiltin(t, program)
		instance, err := NewInstanceForProgram(program, FeatureSupport())
		if err != nil {
			t.Fatalf("%s instance: %v", application, err)
		}
		_, err = NewExecutor(instance, HostServices{})
		row := liveStaticAssociationPreparationRow{Application: application, Prepared: err == nil}
		if err != nil {
			row.Error = err.Error()
		}
		preparation = append(preparation, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		left := fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%09d",
			rows[i].Application, rows[i].Caller, rows[i].Path,
			rows[i].Name, rows[i].SourceLine)
		right := fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%09d",
			rows[j].Application, rows[j].Caller, rows[j].Path,
			rows[j].Name, rows[j].SourceLine)
		return left < right
	})
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	preparationEncoded, err := json.Marshal(preparation)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	preparationDigest := sha256.Sum256(preparationEncoded)
	counts := make(map[string]int)
	applicationsWithFunctions := make(map[string]bool)
	legacyOwnerMismatches := 0
	for _, row := range rows {
		counts[row.Disposition]++
		if row.Disposition == "function" {
			applicationsWithFunctions[row.Application] = true
		}
		if row.LegacyOwnerMismatch {
			legacyOwnerMismatches++
		}
	}
	t.Logf(
		"sites=%d functions=%d dynamic_members=%d unresolved=%d legacy_owner_mismatches=%d applications=%d bytes=%d sha256=%s",
		len(rows), counts["function"], counts["dynamic_member"], counts["unresolved"],
		legacyOwnerMismatches, len(applicationsWithFunctions), len(encoded),
		hex.EncodeToString(digest[:]),
	)
	for _, row := range preparation {
		t.Logf("preparation=%+v", row)
	}
	t.Logf(
		"preparation_bytes=%d preparation_sha256=%s",
		len(preparationEncoded), hex.EncodeToString(preparationDigest[:]),
	)
	const wantRowsSHA256 = "62343b7c05a8acc82cb964a390f43de07aaddbc6fa790541aff3059f15367422"
	const wantPreparationSHA256 = "1ac20aee90d23e226d710a047818346a10f9f3828f2f34aeacfd03dc67edca62"
	if len(rows) != 23 || counts["function"] != 22 ||
		counts["dynamic_member"] != 1 || counts["unresolved"] != 0 ||
		legacyOwnerMismatches != 18 || len(applicationsWithFunctions) != 8 ||
		len(encoded) != 8584 || hex.EncodeToString(digest[:]) != wantRowsSHA256 {
		t.Fatalf("live static association inventory drifted: counts=%v rows=%+v", counts, rows)
	}
	prepared := 0
	for _, row := range preparation {
		if row.Prepared {
			prepared++
			continue
		}
		t.Fatalf("unexpected preparation boundary: %+v", row)
	}
	if prepared != 8 || len(preparationEncoded) != 565 ||
		hex.EncodeToString(preparationDigest[:]) != wantPreparationSHA256 {
		t.Fatalf("preparation inventory drifted: prepared=%d rows=%+v", prepared, preparation)
	}
	for _, row := range rows {
		switch row.Disposition {
		case "dynamic_member":
			if row.Application != "concurrent_graph_visitors" ||
				row.Caller != "Queue<T>.with_capacity" {
				t.Fatalf("unexpected dynamic disposition: %+v", row)
			}
		}
	}
}

func TestLiveStaticCallAssociationMaskedArgumentExecution(t *testing.T) {
	applications := []string{
		"concurrent_audio_voices",
		"concurrent_graph_visitors",
		"concurrent_packet_codecs",
		"concurrent_scene_tiles",
		"concurrent_state_machines",
		"concurrent_stateful_pipeline",
		"concurrent_tree_folds",
	}
	wantOutput := map[string]string{
		"concurrent_audio_voices":      "32768:32768:16293:3165:1400,1360,1580,1962:341289,608515,436381,456054:449883,9195,50251,344485:927166,319343,609816,158142:64274,64161,64172,60078:166,256,336,412:842236:242361",
		"concurrent_graph_visitors":    "8192:8192:5942:2250:204689,740309,923614,61231:464714,115365,968398,760636:274,274,275,277:929840:116698",
		"concurrent_packet_codecs":     "16384:16384:14631:10237:2,50,2981,71:65529,65533,9377,65525:478531,117243,169364,286880:610256,204520,462962,420944:695740,94433,664404,109032:8192,3072,8192,3075:52196,22170,3486,31658:0,0,0,0:52015:505771",
		"concurrent_scene_tiles":       "12288:12288:4560:1205:6056:940071,96092,396632,704676:805917,90218,566795,592484:-54,-65,-56,-78:80,67,85,76:137465:353691",
		"concurrent_state_machines":    "8192:8192:7166:1026:732185,669476,501158,348726:567906,647364,128740,255598:251539:653272",
		"concurrent_stateful_pipeline": "4096:4096:4096:4096,4096,4096:1024,1024,1024,1024:711726:931393:107993:489486,499007:726169,351558:141038,412661",
		"concurrent_tree_folds":        "8188:8188:7466:722:922643,289372,588929,95674:177548,703803,682349,373118:859333,470066,876991,363530:10,10,10,10:936815:66051",
	}
	for index, application := range applications {
		t.Run(application, func(t *testing.T) {
			program := loadStaticAssociationProgram(t, application, uint64(12_800+index))
			maskStaticAssociationArgumentBuiltin(t, program)
			instance, err := NewInstanceForProgram(program, FeatureSupport())
			if err != nil {
				t.Fatal(err)
			}
			var output []string
			executor, err := NewExecutor(instance, HostServices{
				Print: func(value string) { output = append(output, value) },
			})
			if err != nil {
				t.Fatal(err)
			}
			stats, err := executor.Execute()
			if err != nil {
				t.Fatal(err)
			}
			if len(output) != 1 || output[0] != wantOutput[application] {
				t.Fatalf("output = %q, want %q", output, wantOutput[application])
			}
			encoded, err := json.Marshal(output)
			if err != nil {
				t.Fatal(err)
			}
			digest := sha256.Sum256(encoded)
			t.Logf(
				"output_lines=%d output_bytes=%d output_sha256=%s instructions=%d ordinary_crossings=%d host_crossings=%d",
				len(output), len(encoded), hex.EncodeToString(digest[:]), stats.Instructions,
				stats.OrdinaryCrossings, stats.HostCrossings,
			)
			if stats.OrdinaryCrossings != 0 {
				t.Fatalf("ordinary crossings = %d, want 0", stats.OrdinaryCrossings)
			}
			if live := instance.Heap().Stats().LiveHosts; live != 0 {
				t.Fatalf("live host objects = %d, want 0", live)
			}
		})
	}
}

func collectLiveStaticAssociationRows(
	t *testing.T,
	executor *Executor,
	application string,
	caller uint32,
	path string,
	encoded []byte,
	rows *[]liveStaticAssociationRow,
) {
	t.Helper()
	image, err := semanticabi.Decode(encoded)
	if err != nil {
		t.Fatalf("%s %s decode: %v", application, path, err)
	}
	for _, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpInvoke || len(instruction.Operands) < 3 ||
			int(instruction.Operands[1]) >= len(image.CallTargets) {
			continue
		}
		target := image.CallTargets[instruction.Operands[1]]
		name := staticAssociationImageSymbol(image, target.Name)
		if name != "args" && name != "with_capacity" {
			continue
		}
		dispatch, resolveErr := executor.resolveCallTarget(
			image, target, caller, semanticabi.NoIndex, instruction.Source,
		)
		sourceFile, sourceLine := staticAssociationImageSource(image, instruction.Source)
		row := liveStaticAssociationRow{
			Application: application,
			Caller:      executor.symbol(executor.program.Functions[caller].QualifiedName),
			Path:        path,
			Name:        name,
			Kind:        uint32(target.Kind),
			Package:     staticAssociationImageSymbol(image, target.PackageName),
			Owner:       staticAssociationImageType(image, target.OwnerType),
			Arity:       target.Arity,
			SourceFile:  sourceFile,
			SourceLine:  sourceLine,
		}
		switch {
		case resolveErr != nil:
			row.Disposition = "unresolved"
			row.Error = resolveErr.Error()
		case dispatch.function != semanticabi.NoIndex:
			row.Disposition = "function"
			row.Function = executor.symbol(
				executor.program.Functions[dispatch.function].QualifiedName,
			)
			row.LegacyOwnerMismatch = legacyStaticAssociationOwnerMismatch(
				executor, image, target, caller, instruction.Source, dispatch.function,
			)
		case dispatch.member != "":
			row.Disposition = "dynamic_member"
		default:
			row.Disposition = "other"
		}
		*rows = append(*rows, row)
	}
	for index, closure := range image.Closures {
		collectLiveStaticAssociationRows(
			t, executor, application, caller,
			fmt.Sprintf("%s/closure:%d", path, index), closure, rows,
		)
	}
	for index, callable := range image.Callables {
		collectLiveStaticAssociationRows(
			t, executor, application, caller,
			fmt.Sprintf("%s/callable:%d", path, index), callable.Code, rows,
		)
	}
}

func legacyStaticAssociationOwnerMismatch(
	executor *Executor,
	image *semanticabi.Image,
	target semanticabi.CallTarget,
	caller, source, function uint32,
) bool {
	if target.OwnerType == semanticabi.NoIndex ||
		int(target.OwnerType) >= len(image.Types) {
		return false
	}
	name := staticAssociationImageSymbol(image, target.Name)
	for _, call := range executor.program.Calls {
		if call.Caller != caller || call.TargetFunction != function ||
			!executor.exactCallSourceMatches(image, source, call.Source) {
			continue
		}
		owner := executor.normalizeProgramOwner(baseTypeName(
			staticAssociationImageType(image, target.OwnerType),
		))
		selectedOwner := ""
		if call.OwnerType != semanticabi.NoIndex {
			selectedOwner = executor.normalizeProgramOwner(baseTypeName(
				executor.symbol(executor.program.Types[call.OwnerType].Name),
			))
		}
		qualified := executor.symbol(executor.program.Functions[function].QualifiedName)
		qualifiedOwner := baseTypeName(strings.TrimSuffix(qualified, "."+name))
		return owner != "" && owner != "dynamic" &&
			selectedOwner != "" && selectedOwner != "dynamic" &&
			(owner != selectedOwner || !strings.Contains(qualifiedOwner, selectedOwner))
	}
	return false
}

func staticAssociationInventoryExecutor(program *semanticabi.ProgramImage) *Executor {
	functions := make([]*executableCode, len(program.Functions))
	for index := range functions {
		functions[index] = &executableCode{}
	}
	return &Executor{program: program, functions: functions}
}

func staticAssociationFunctionClosure(program *semanticabi.ProgramImage) map[uint32]bool {
	closure := make(map[uint32]bool)
	for index, function := range program.Functions {
		if function.Flags&semanticabi.ProgramFunctionReachable != 0 {
			closure[uint32(index)] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for _, call := range program.Calls {
			if !closure[call.Caller] ||
				call.Flags&semanticabi.ProgramCallDynamic != 0 ||
				call.TargetFunction == semanticabi.NoIndex ||
				int(call.TargetFunction) >= len(program.Functions) ||
				closure[call.TargetFunction] {
				continue
			}
			closure[call.TargetFunction] = true
			changed = true
		}
	}
	return closure
}

func maskStaticAssociationArgumentBuiltin(t *testing.T, program *semanticabi.ProgramImage) {
	t.Helper()
	masked := 0
	for index := range program.Functions {
		if len(program.Functions[index].Code) == 0 {
			continue
		}
		image, err := semanticabi.Decode(program.Functions[index].Code)
		if err != nil {
			t.Fatal(err)
		}
		changed := false
		for stringIndex, value := range image.Strings {
			if value == "__able_os_args" {
				image.Strings[stringIndex] = "__able_array_new"
				changed = true
				masked++
			}
		}
		if !changed {
			continue
		}
		code, err := semanticabi.Encode(image)
		if err != nil {
			t.Fatal(err)
		}
		program.Functions[index].Code = code
		program.Functions[index].CodeIdentity = sha256.Sum256(code)
	}
	if masked != 1 {
		t.Fatalf("masked argument builtins = %d, want 1", masked)
	}
}

func staticAssociationImageSymbol(image *semanticabi.Image, index uint32) string {
	if index == semanticabi.NoIndex || int(index) >= len(image.Strings) {
		return ""
	}
	return image.Strings[index]
}

func staticAssociationImageType(image *semanticabi.Image, index uint32) string {
	if index == semanticabi.NoIndex || int(index) >= len(image.Types) {
		return ""
	}
	return staticAssociationImageSymbol(image, image.Types[index].Name)
}

func staticAssociationImageSource(image *semanticabi.Image, index uint32) (string, uint32) {
	if index == semanticabi.NoIndex || int(index) >= len(image.Sources) {
		return "", 0
	}
	source := image.Sources[index]
	return staticAssociationImageSymbol(image, source.File), source.StartLine
}

func loadStaticAssociationProgram(t *testing.T, name string, id uint64) *semanticabi.ProgramImage {
	t.Helper()
	_, sourceFile, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate semanticruntime test")
	}
	goRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	projectRoot := filepath.Clean(filepath.Join(goRoot, "..", "..", ".."))
	loader, err := driver.NewLoader([]driver.SearchPath{
		{Path: filepath.Join(projectRoot, "v12", "kernel", "src"), Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
		{Path: filepath.Join(projectRoot, "..", "able-stdlib", "src"), Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	entry := filepath.Join(projectRoot, "v12", "examples", "benchmarks", name, name+".able")
	loaded, err := loader.Load(entry)
	if err != nil {
		t.Fatal(err)
	}
	program, coverage, err := programlower.LowerProgram(
		loaded, projectRoot, id,
		programlower.Options{HostFunctions: map[string]string{"able.math.hypot": "f64"}},
	)
	if err != nil {
		t.Fatalf("LowerProgram: %v; coverage=%#v", err, coverage)
	}
	return program
}
