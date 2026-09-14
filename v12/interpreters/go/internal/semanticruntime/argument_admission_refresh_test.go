package semanticruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

type argumentAdmissionRefreshRow struct {
	Application       string `json:"application"`
	Preparation       string `json:"preparation"`
	Execution         string `json:"execution"`
	Output            string `json:"output,omitempty"`
	Error             string `json:"error,omitempty"`
	Instructions      uint64 `json:"instructions,omitempty"`
	OrdinaryCrossings uint64 `json:"ordinary_crossings,omitempty"`
	HostCrossings     uint64 `json:"host_crossings,omitempty"`
}

type argumentAdmissionDynamicMemberRow struct {
	Application  string `json:"application"`
	Caller       string `json:"caller"`
	Path         string `json:"path"`
	Disposition  string `json:"disposition"`
	Name         string `json:"name"`
	Owner        string `json:"owner"`
	ReceiverType string `json:"receiver_type,omitempty"`
	SourceFile   string `json:"source_file"`
	SourceLine   uint32 `json:"source_line"`
	Error        string `json:"error,omitempty"`
}

type argumentAdmissionVoidReturnRow struct {
	Application    string `json:"application"`
	Function       string `json:"function"`
	ReturnRegister uint32 `json:"return_register"`
	NilRegister    bool   `json:"nil_register"`
	PropagateSites int    `json:"propagate_sites"`
}

func TestArgumentAdmissionEightApplicationRefresh(t *testing.T) {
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
	wantOutput := map[string]string{
		"concurrent_audio_voices":      "32768:32768:16293:3165:1400,1360,1580,1962:341289,608515,436381,456054:449883,9195,50251,344485:927166,319343,609816,158142:64274,64161,64172,60078:166,256,336,412:842236:242361",
		"concurrent_graph_visitors":    "8192:8192:5942:2250:204689,740309,923614,61231:464714,115365,968398,760636:274,274,275,277:929840:116698",
		"concurrent_packet_codecs":     "16384:16384:14631:10237:2,50,2981,71:65529,65533,9377,65525:478531,117243,169364,286880:610256,204520,462962,420944:695740,94433,664404,109032:8192,3072,8192,3075:52196,22170,3486,31658:0,0,0,0:52015:505771",
		"concurrent_scene_tiles":       "12288:12288:4560:1205:6056:940071,96092,396632,704676:805917,90218,566795,592484:-54,-65,-56,-78:80,67,85,76:137465:353691",
		"concurrent_state_machines":    "8192:8192:7166:1026:732185,669476,501158,348726:567906,647364,128740,255598:251539:653272",
		"concurrent_stateful_pipeline": "4096:4096:4096:4096,4096,4096:1024,1024,1024,1024:711726:931393:107993:489486,499007:726169,351558:141038,412661",
		"concurrent_tree_folds":        "8188:8188:7466:722:922643,289372,588929,95674:177548,703803,682349,373118:859333,470066,876991,363530:10,10,10,10:936815:66051",
	}
	rows := make([]argumentAdmissionRefreshRow, 0, len(applications))
	for index, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(13_500+index))
		arguments := []string(nil)
		if application == "versioned_telemetry_pipeline" {
			arguments = []string{"--short"}
		}
		instance, err := NewInstanceForProgram(
			program, FeatureSupport(), NewProgramArguments(arguments),
		)
		if err != nil {
			t.Fatalf("%s instance: %v", application, err)
		}
		var output []string
		executor, err := NewExecutor(instance, HostServices{
			Print: func(value string) { output = append(output, value) },
		})
		row := argumentAdmissionRefreshRow{Application: application}
		if err != nil {
			row.Preparation = "rejected"
			row.Execution = "not-started"
			row.Error = err.Error()
			rows = append(rows, row)
			continue
		}
		row.Preparation = "prepared"
		stats, executeErr := executor.Execute()
		row.Instructions = stats.Instructions
		row.OrdinaryCrossings = stats.OrdinaryCrossings
		row.HostCrossings = stats.HostCrossings
		if executeErr != nil {
			row.Execution = "runtime-error"
			row.Error = executeErr.Error()
		} else {
			row.Execution = "canonical"
			if len(output) != 1 {
				t.Fatalf("%s output = %q", application, output)
			}
			row.Output = output[0]
			if output[0] != wantOutput[application] {
				t.Fatalf("%s output = %q, want %q", application, output[0], wantOutput[application])
			}
		}
		if live := instance.Heap().Stats().LiveHosts; live != 0 {
			t.Fatalf("%s live host objects = %d", application, live)
		}
		if roots := instance.Heap().EnumerateRoots(); len(roots) != 0 {
			t.Fatalf("%s retained roots = %+v", application, roots)
		}
		collection, collectErr := instance.Heap().Collect()
		if collectErr != nil || collection.Reachable != 0 ||
			instance.Heap().Stats().LiveObjects != 0 {
			t.Fatalf(
				"%s cleanup = %+v stats=%+v err=%v",
				application, collection, instance.Heap().Stats(), collectErr,
			)
		}
		rows = append(rows, row)
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	t.Logf("rows=%s", encoded)
	t.Logf("rows=%d bytes=%d sha256=%s", len(rows), len(encoded), hex.EncodeToString(digest[:]))
	if len(rows) != 8 {
		t.Fatalf("rows = %d, want 8", len(rows))
	}
	if got, want := hex.EncodeToString(digest[:]), "201f4d101ac2c5ac534bcf5e847fe620a4305420507e5185d7bae0d90040e767"; got != want {
		t.Fatalf("digest = %s, want %s", got, want)
	}
}

func TestArgumentAdmissionRuntimeMemberInventory(t *testing.T) {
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
	rows := make([]argumentAdmissionDynamicMemberRow, 0)
	for index, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(13_600+index))
		maskStaticAssociationArgumentBuiltin(t, program)
		executor := staticAssociationInventoryExecutor(program)
		for caller := range staticAssociationFunctionClosure(program) {
			function := program.Functions[caller]
			if len(function.Code) == 0 {
				continue
			}
			collectArgumentAdmissionDynamicMembers(
				t, executor, application, caller, "function", function.Code, &rows,
			)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		left := fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%09d", rows[i].Application, rows[i].Caller, rows[i].Path, rows[i].Name, rows[i].SourceLine)
		right := fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%09d", rows[j].Application, rows[j].Caller, rows[j].Path, rows[j].Name, rows[j].SourceLine)
		return left < right
	})
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	t.Logf("rows=%s", encoded)
	t.Logf("rows=%d bytes=%d sha256=%s", len(rows), len(encoded), hex.EncodeToString(digest[:]))
	if got, want := len(rows), 55; got != want {
		t.Fatalf("rows = %d, want %d", got, want)
	}
	if got, want := hex.EncodeToString(digest[:]), "23da5d5b85185d4e693b01211e796130eef742e3e1ee1a3b04d96578a1f43284"; got != want {
		t.Fatalf("digest = %s, want %s", got, want)
	}
}

func TestArgumentAdmissionLiveLateMemberCompilation(t *testing.T) {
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
	want := map[string]struct {
		names      int
		candidates int
		err        string
	}{
		"concurrent_audio_voices":      {4, 5, ""},
		"concurrent_graph_visitors":    {9, 5, "function HashMap<K,V>.with_capacity: unresolved call target __able_hash_map_with_capacity/1"},
		"concurrent_packet_codecs":     {5, 6, ""},
		"concurrent_scene_tiles":       {3, 4, ""},
		"concurrent_state_machines":    {2, 3, ""},
		"concurrent_stateful_pipeline": {1, 2, ""},
		"concurrent_tree_folds":        {2, 3, ""},
		"versioned_telemetry_pipeline": {5, 9, ""},
	}
	for index, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(13_700+index))
		maskStaticAssociationArgumentBuiltin(t, program)
		instance, err := NewInstanceForProgram(program, FeatureSupport())
		if err != nil {
			t.Fatalf("%s instance: %v", application, err)
		}
		executor, err := NewExecutor(instance, HostServices{})
		if err != nil {
			t.Logf("application=%s baseline_preflight=%q", application, err)
			expected := want[application]
			if expected.names != 0 || expected.candidates != 0 || err.Error() != expected.err {
				t.Fatalf("%s preflight error = %q, want %q", application, err, want[application].err)
			}
			continue
		}
		names := argumentAdmissionRuntimeMemberNames(t, executor)
		compiled := 0
		var compileErr error
		for function := range program.Functions {
			qualified := executor.symbol(program.Functions[function].QualifiedName)
			dot := strings.LastIndexByte(qualified, '.')
			if dot < 0 || !names[qualified[dot+1:]] {
				continue
			}
			compiled++
			if err := executor.compileFunction(uint32(function)); err != nil {
				compileErr = err
				break
			}
		}
		gotErr := ""
		if compileErr != nil {
			gotErr = compileErr.Error()
		}
		t.Logf("application=%s member_names=%d candidates=%d error=%q", application, len(names), compiled, gotErr)
		expected := want[application]
		if len(names) != expected.names || compiled != expected.candidates || gotErr != expected.err {
			t.Fatalf(
				"%s result = (%d, %d, %q), want (%d, %d, %q)",
				application, len(names), compiled, gotErr,
				expected.names, expected.candidates, expected.err,
			)
		}
	}
}

func TestArgumentAdmissionDeclaredVoidInventory(t *testing.T) {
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
	rows := make([]argumentAdmissionVoidReturnRow, 0)
	for index, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(13_800+index))
		for _, function := range program.Functions {
			if len(function.Code) == 0 || argumentAdmissionProgramTypeName(program, function.ReturnType) != "void" {
				continue
			}
			image, err := semanticabi.Decode(function.Code)
			if err != nil {
				t.Fatal(err)
			}
			nilRegisters := make(map[uint32]bool)
			propagateSites := 0
			for _, instruction := range image.Instructions {
				if instruction.Opcode == semanticabi.OpPropagateValue {
					propagateSites++
				}
				if instruction.Opcode != semanticabi.OpLoadConst || len(instruction.Operands) < 2 || int(instruction.Operands[1]) >= len(image.Constants) {
					continue
				}
				if image.Constants[instruction.Operands[1]].Tag == semanticabi.TagKindNil {
					nilRegisters[instruction.Operands[0]] = true
				}
			}
			for _, instruction := range image.Instructions {
				if instruction.Opcode != semanticabi.OpReturnValue || len(instruction.Operands) == 0 {
					continue
				}
				if nilRegisters[instruction.Operands[0]] || propagateSites != 0 {
					rows = append(rows, argumentAdmissionVoidReturnRow{
						Application:    application,
						Function:       program.Strings[function.QualifiedName],
						ReturnRegister: instruction.Operands[0],
						NilRegister:    nilRegisters[instruction.Operands[0]],
						PropagateSites: propagateSites,
					})
				}
			}
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		left := rows[i].Application + "\x00" + rows[i].Function
		right := rows[j].Application + "\x00" + rows[j].Function
		return left < right
	})
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	t.Logf("rows=%s", encoded)
	t.Logf("rows=%d bytes=%d sha256=%s", len(rows), len(encoded), hex.EncodeToString(digest[:]))
	if got, want := len(rows), 18; got != want {
		t.Fatalf("rows = %d, want %d", got, want)
	}
	if got, want := len(encoded), 2344; got != want {
		t.Fatalf("bytes = %d, want %d", got, want)
	}
	if got, want := hex.EncodeToString(digest[:]), "6b143388e374430816e85b817f4ca9665302acc2502a9ff2d0f1fc0a12484a5f"; got != want {
		t.Fatalf("digest = %s, want %s", got, want)
	}
}

func argumentAdmissionProgramTypeName(program *semanticabi.ProgramImage, typeIndex uint32) string {
	if typeIndex == semanticabi.NoIndex || int(typeIndex) >= len(program.Types) {
		return ""
	}
	name := program.Types[typeIndex].Name
	if int(name) >= len(program.Strings) {
		return ""
	}
	return program.Strings[name]
}

func argumentAdmissionRuntimeMemberNames(t *testing.T, executor *Executor) map[string]bool {
	t.Helper()
	result := make(map[string]bool)
	for caller := range staticAssociationFunctionClosure(executor.program) {
		function := executor.program.Functions[caller]
		argumentAdmissionCollectRuntimeMemberNames(t, executor, caller, function.Code, result)
	}
	return result
}

func argumentAdmissionCollectRuntimeMemberNames(
	t *testing.T,
	executor *Executor,
	caller uint32,
	encoded []byte,
	result map[string]bool,
) {
	t.Helper()
	image, err := semanticabi.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpInvoke || len(instruction.Operands) < 3 || int(instruction.Operands[1]) >= len(image.CallTargets) {
			continue
		}
		target := image.CallTargets[instruction.Operands[1]]
		dispatch, resolveErr := executor.resolveCallTarget(image, target, caller, semanticabi.NoIndex, instruction.Source)
		if resolveErr == nil && dispatch.member != "" && !dispatch.interfaceDispatch {
			result[dispatch.member] = true
		}
	}
	for _, closure := range image.Closures {
		argumentAdmissionCollectRuntimeMemberNames(t, executor, caller, closure, result)
	}
	for _, callable := range image.Callables {
		argumentAdmissionCollectRuntimeMemberNames(t, executor, caller, callable.Code, result)
	}
}

func collectArgumentAdmissionDynamicMembers(
	t *testing.T,
	executor *Executor,
	application string,
	caller uint32,
	path string,
	encoded []byte,
	rows *[]argumentAdmissionDynamicMemberRow,
) {
	t.Helper()
	image, err := semanticabi.Decode(encoded)
	if err != nil {
		t.Fatalf("%s %s: %v", application, path, err)
	}
	for _, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpInvoke || len(instruction.Operands) < 3 || int(instruction.Operands[1]) >= len(image.CallTargets) {
			continue
		}
		target := image.CallTargets[instruction.Operands[1]]
		dispatch, resolveErr := executor.resolveCallTarget(
			image, target, caller, semanticabi.NoIndex, instruction.Source,
		)
		if resolveErr == nil && dispatch.member == "" {
			continue
		}
		sourceFile, sourceLine := staticAssociationImageSource(image, instruction.Source)
		row := argumentAdmissionDynamicMemberRow{
			Application: application,
			Caller:      executor.symbol(executor.program.Functions[caller].QualifiedName),
			Path:        path,
			Disposition: "runtime-member",
			Name:        dispatch.member,
			Owner:       staticAssociationImageType(image, target.OwnerType),
			SourceFile:  sourceFile,
			SourceLine:  sourceLine,
		}
		if len(instruction.Operands) > 3 {
			register := instruction.Operands[3]
			function := image.Functions[0]
			registerType := function.RegisterStart + register
			if int(registerType) < len(image.RegisterTypes) {
				row.ReceiverType = staticAssociationImageType(image, image.RegisterTypes[registerType])
			}
		}
		if resolveErr != nil {
			row.Disposition = "unresolved"
			row.Name = staticAssociationImageSymbol(image, target.Name)
			row.Error = resolveErr.Error()
		}
		*rows = append(*rows, row)
	}
	for index, closure := range image.Closures {
		collectArgumentAdmissionDynamicMembers(t, executor, application, caller, fmt.Sprintf("%s/closure:%d", path, index), closure, rows)
	}
	for index, callable := range image.Callables {
		collectArgumentAdmissionDynamicMembers(t, executor, application, caller, fmt.Sprintf("%s/callable:%d", path, index), callable.Code, rows)
	}
}
