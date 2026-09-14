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

type lateMemberIdentityRow struct {
	Application  string   `json:"application"`
	Caller       string   `json:"caller"`
	Path         string   `json:"path"`
	SourceFile   string   `json:"source_file"`
	SourceLine   uint32   `json:"source_line"`
	Member       string   `json:"member"`
	ReceiverType string   `json:"receiver_type"`
	Origins      []string `json:"origins"`
	Definitions  []string `json:"definitions"`
	Functions    []string `json:"functions"`
}

type lateMemberPreflightRow struct {
	Application     string `json:"application"`
	Baseline        string `json:"baseline"`
	ExactCandidates int    `json:"exact_candidates"`
	Attempted       int    `json:"attempted"`
	Result          string `json:"result"`
	Error           string `json:"error,omitempty"`
}

func TestLateMemberExactIdentityInventory(t *testing.T) {
	applications := []string{
		"concurrent_audio_voices",
		"concurrent_graph_visitors",
		"concurrent_scene_tiles",
		"concurrent_state_machines",
		"versioned_telemetry_pipeline",
	}
	rows := make([]lateMemberIdentityRow, 0)
	for index, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(14_000+index))
		maskStaticAssociationArgumentBuiltin(t, program)
		executor := staticAssociationInventoryExecutor(program)
		for caller := range staticAssociationFunctionClosure(program) {
			function := program.Functions[caller]
			if len(function.Code) == 0 {
				continue
			}
			lateMemberCollectImageRows(t, executor, application, caller, "function", function.Code, &rows)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		left := fmt.Sprintf("%s\x00%s\x00%s\x00%09d", rows[i].Application, rows[i].Caller, rows[i].Path, rows[i].SourceLine)
		right := fmt.Sprintf("%s\x00%s\x00%s\x00%09d", rows[j].Application, rows[j].Caller, rows[j].Path, rows[j].SourceLine)
		return left < right
	})
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	t.Logf("rows=%s", encoded)
	t.Logf("rows=%d bytes=%d sha256=%s", len(rows), len(encoded), hex.EncodeToString(digest[:]))
	if got, want := len(rows), 30; got != want {
		t.Fatalf("rows = %d, want %d", got, want)
	}
	if got, want := hex.EncodeToString(digest[:]), "983942cfa5fa99c441e87fb9ae88f5885155f908c2cc540ea37c0a011e756bd8"; got != want {
		t.Fatalf("digest = %s, want %s", got, want)
	}
}

func TestLateMemberExactIdentityLivePreflight(t *testing.T) {
	applications := []string{
		"concurrent_audio_voices",
		"concurrent_graph_visitors",
		"concurrent_scene_tiles",
		"concurrent_state_machines",
		"versioned_telemetry_pipeline",
	}
	wantOutput := map[string]string{
		"concurrent_audio_voices":   "32768:32768:16293:3165:1400,1360,1580,1962:341289,608515,436381,456054:449883,9195,50251,344485:927166,319343,609816,158142:64274,64161,64172,60078:166,256,336,412:842236:242361",
		"concurrent_graph_visitors": "8192:8192:5942:2250:204689,740309,923614,61231:464714,115365,968398,760636:274,274,275,277:929840:116698",
		"concurrent_scene_tiles":    "12288:12288:4560:1205:6056:940071,96092,396632,704676:805917,90218,566795,592484:-54,-65,-56,-78:80,67,85,76:137465:353691",
		"concurrent_state_machines": "8192:8192:7166:1026:732185,669476,501158,348726:567906,647364,128740,255598:251539:653272",
	}
	wantExecutionError := map[string]string{
		"versioned_telemetry_pipeline": "main: invoke apply: no frozen interface upcast accepts AdaptivePolicy.apply",
	}
	rows := make([]lateMemberPreflightRow, 0, len(applications))
	for index, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(14_100+index))
		maskStaticAssociationArgumentBuiltin(t, program)
		instance, err := NewInstanceForProgram(program, FeatureSupport())
		if err != nil {
			t.Fatal(err)
		}
		var output []string
		executor, err := NewExecutor(instance, HostServices{Print: func(value string) { output = append(output, value) }})
		row := lateMemberPreflightRow{Application: application}
		if err != nil {
			row.Baseline = "rejected"
			row.Result = "rejected-before-model"
			row.Error = err.Error()
			rows = append(rows, row)
			continue
		}
		row.Baseline = "prepared"
		candidates := lateMemberExactCandidateFunctions(t, executor)
		row.ExactCandidates = len(candidates)
		for _, function := range candidates {
			row.Attempted++
			if err := executor.compileFunction(function); err != nil {
				row.Result = "rejected-by-exact-candidate"
				row.Error = err.Error()
				break
			}
		}
		if row.Result == "" {
			stats, executeErr := executor.Execute()
			if executeErr != nil {
				row.Result = "runtime-error"
				row.Error = executeErr.Error()
				if row.Error != wantExecutionError[application] {
					t.Fatalf("%s execution error = %q, want %q", application, row.Error, wantExecutionError[application])
				}
			} else if stats.OrdinaryCrossings != 0 {
				t.Fatalf("%s ordinary crossings = %d", application, stats.OrdinaryCrossings)
			} else if len(output) != 1 || output[0] != wantOutput[application] {
				t.Fatalf("%s output = %q, want %q", application, output, wantOutput[application])
			} else {
				row.Result = "canonical"
			}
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
	if got, want := len(rows), 5; got != want {
		t.Fatalf("rows = %d, want %d", got, want)
	}
	if got, want := hex.EncodeToString(digest[:]), "3746a4cb38a5231c30815dae0dc44c97e7b94d2b96436eacbcab613c3f310197"; got != want {
		t.Fatalf("digest = %s, want %s", got, want)
	}
}

func TestLateMemberExactIdentityFailsClosed(t *testing.T) {
	program := loadStaticAssociationProgram(t, "concurrent_graph_visitors", 14_200)
	origins := []lateMemberOrigin{{Kind: "global", Type: "Deque"}}
	definitions := lateMemberNominalDefinitions(program, origins)
	if len(definitions) != 1 {
		t.Fatalf("Deque definitions = %v", lateMemberDefinitionLabels(program, definitions))
	}
	functions := lateMemberDefinitionFunctions(program, definitions, "with_capacity", 2)
	if got := lateMemberFunctionLabels(program, functions); len(got) != 1 || !strings.HasSuffix(got[0], ":Deque<T>.with_capacity") {
		t.Fatalf("Deque.with_capacity functions = %v", got)
	}
	for _, function := range lateMemberFunctionLabels(program, functions) {
		if strings.Contains(function, "HashMap") {
			t.Fatalf("unrelated same-name function admitted: %s", function)
		}
	}
	if function, ok := lateMemberExactFunction(program, origins, "with_capacity", 2); !ok || function != functions[0] {
		t.Fatalf("exact function = (%d, %t), want (%d, true)", function, ok, functions[0])
	}
	if _, ok := lateMemberExactFunction(program, origins, "with_capacity", 99); ok {
		t.Fatal("arity mismatch admitted")
	}
	if _, ok := lateMemberExactFunction(program, []lateMemberOrigin{{Kind: "global", Type: "MissingNominal"}}, "with_capacity", 2); ok {
		t.Fatal("missing nominal admitted")
	}
	duplicate := program.Definitions[definitions[0]]
	program.Definitions = append(program.Definitions, duplicate)
	if got := lateMemberNominalDefinitions(program, origins); len(got) != 2 {
		t.Fatalf("ambiguous nominal definitions = %v", lateMemberDefinitionLabels(program, got))
	}
	if _, ok := lateMemberExactFunction(program, origins, "with_capacity", 2); ok {
		t.Fatal("ambiguous nominal admitted")
	}
}

func lateMemberCollectImageRows(
	t *testing.T,
	executor *Executor,
	application string,
	caller uint32,
	path string,
	encoded []byte,
	rows *[]lateMemberIdentityRow,
) {
	t.Helper()
	image, err := semanticabi.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	for instructionIndex, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpInvoke || len(instruction.Operands) < 4 ||
			int(instruction.Operands[1]) >= len(image.CallTargets) {
			continue
		}
		target := image.CallTargets[instruction.Operands[1]]
		dispatch, resolveErr := executor.resolveCallTarget(
			image, target, caller, semanticabi.NoIndex, instruction.Source,
		)
		if resolveErr != nil || dispatch.member == "" || dispatch.interfaceDispatch {
			continue
		}
		receiver := instruction.Operands[3]
		origins := lateMemberRegisterOrigins(executor.program, image, caller, receiver, instructionIndex, make(map[uint32]bool))
		definitions := lateMemberNominalDefinitions(executor.program, origins)
		functions := lateMemberDefinitionFunctions(executor.program, definitions, dispatch.member, target.Arity)
		sourceFile, sourceLine := staticAssociationImageSource(image, instruction.Source)
		*rows = append(*rows, lateMemberIdentityRow{
			Application:  application,
			Caller:       executor.symbol(executor.program.Functions[caller].QualifiedName),
			Path:         path,
			SourceFile:   sourceFile,
			SourceLine:   sourceLine,
			Member:       dispatch.member,
			ReceiverType: lateMemberRegisterType(image, receiver),
			Origins:      lateMemberOriginLabels(origins),
			Definitions:  lateMemberDefinitionLabels(executor.program, definitions),
			Functions:    lateMemberFunctionLabels(executor.program, functions),
		})
	}
	for index, closure := range image.Closures {
		lateMemberCollectImageRows(t, executor, application, caller, fmt.Sprintf("%s/closure:%d", path, index), closure, rows)
	}
	for index, callable := range image.Callables {
		lateMemberCollectImageRows(t, executor, application, caller, fmt.Sprintf("%s/callable:%d", path, index), callable.Code, rows)
	}
}

func lateMemberExactCandidateFunctions(t *testing.T, executor *Executor) []uint32 {
	t.Helper()
	seen := make(map[uint32]bool)
	for caller := range staticAssociationFunctionClosure(executor.program) {
		function := executor.program.Functions[caller]
		if len(function.Code) == 0 {
			continue
		}
		lateMemberCollectImageCandidates(t, executor, caller, function.Code, seen)
	}
	result := make([]uint32, 0, len(seen))
	for function := range seen {
		result = append(result, function)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func lateMemberCollectImageCandidates(
	t *testing.T,
	executor *Executor,
	caller uint32,
	encoded []byte,
	seen map[uint32]bool,
) {
	t.Helper()
	image, err := semanticabi.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	for instructionIndex, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpInvoke || len(instruction.Operands) < 4 ||
			int(instruction.Operands[1]) >= len(image.CallTargets) {
			continue
		}
		target := image.CallTargets[instruction.Operands[1]]
		dispatch, resolveErr := executor.resolveCallTarget(
			image, target, caller, semanticabi.NoIndex, instruction.Source,
		)
		if resolveErr != nil || dispatch.member == "" || dispatch.interfaceDispatch {
			continue
		}
		origins := lateMemberRegisterOrigins(
			executor.program, image, caller, instruction.Operands[3], instructionIndex, make(map[uint32]bool),
		)
		if function, ok := lateMemberExactFunction(executor.program, origins, dispatch.member, target.Arity); ok {
			seen[function] = true
		}
	}
	for _, closure := range image.Closures {
		lateMemberCollectImageCandidates(t, executor, caller, closure, seen)
	}
	for _, callable := range image.Callables {
		lateMemberCollectImageCandidates(t, executor, caller, callable.Code, seen)
	}
}

func lateMemberExactFunction(
	program *semanticabi.ProgramImage,
	origins []lateMemberOrigin,
	memberName string,
	arity uint32,
) (uint32, bool) {
	definitions := lateMemberNominalDefinitions(program, origins)
	if len(definitions) != 1 {
		return 0, false
	}
	functions := lateMemberDefinitionFunctions(program, definitions, memberName, arity)
	if len(functions) != 1 {
		return 0, false
	}
	return functions[0], true
}

type lateMemberOrigin struct {
	Kind string
	Type string
}

func lateMemberRegisterOrigins(
	program *semanticabi.ProgramImage,
	image *semanticabi.Image,
	caller,
	register uint32,
	before int,
	visiting map[uint32]bool,
) []lateMemberOrigin {
	if visiting[register] {
		return nil
	}
	visiting[register] = true
	defer delete(visiting, register)
	result := make([]lateMemberOrigin, 0)
	registerType := lateMemberRegisterType(image, register)
	if registerType == "Self" {
		for _, owner := range lateMemberFunctionOwners(program, caller) {
			result = append(result, lateMemberOrigin{Kind: "self", Type: owner})
		}
	} else if lateMemberConcreteType(registerType) {
		result = append(result, lateMemberOrigin{Kind: "register", Type: registerType})
	}
	for index := before - 1; index >= 0; index-- {
		instruction := image.Instructions[index]
		descriptor, ok := semanticabi.OpByCode(instruction.Opcode)
		if !ok {
			continue
		}
		writes := false
		for _, operand := range descriptor.Writes {
			if int(operand) < len(instruction.Operands) && instruction.Operands[operand] == register {
				writes = true
				break
			}
		}
		if !writes {
			continue
		}
		switch instruction.Opcode {
		case semanticabi.OpLoadGlobal:
			if len(instruction.Operands) >= 3 {
				result = append(result, lateMemberOrigin{
					Kind: "global", Type: staticAssociationImageSymbol(image, instruction.Operands[2]),
				})
			}
		case semanticabi.OpMoveValue:
			if len(instruction.Operands) >= 2 {
				result = append(result, lateMemberRegisterOrigins(program, image, caller, instruction.Operands[1], index, visiting)...)
			}
		case semanticabi.OpGetMemberValue:
			if len(instruction.Operands) >= 4 {
				owners := lateMemberRegisterOrigins(program, image, caller, instruction.Operands[2], index, visiting)
				member := staticAssociationImageSymbol(image, instruction.Operands[3])
				for _, owner := range owners {
					for _, fieldType := range lateMemberFieldTypes(program, owner.Type, member) {
						result = append(result, lateMemberOrigin{Kind: "field", Type: fieldType})
					}
				}
			}
		}
	}
	return lateMemberUniqueOrigins(result)
}

func lateMemberRegisterType(image *semanticabi.Image, register uint32) string {
	if len(image.Functions) == 0 {
		return ""
	}
	index := image.Functions[0].RegisterStart + register
	if int(index) >= len(image.RegisterTypes) {
		return ""
	}
	return staticAssociationImageType(image, image.RegisterTypes[index])
}

func lateMemberConcreteType(name string) bool {
	base := baseTypeName(name)
	return base != "" && base != "dynamic" && base != "Self"
}

func lateMemberFunctionOwners(program *semanticabi.ProgramImage, function uint32) []string {
	result := make([]string, 0)
	for _, definition := range program.Definitions {
		if definition.TargetType == semanticabi.NoIndex {
			continue
		}
		for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
			member := program.DefinitionMembers[index]
			if member.Kind == semanticabi.ProgramDefinitionMemberMethod && member.Function == function {
				result = append(result, program.Strings[program.Types[definition.TargetType].Name])
			}
		}
	}
	return lateMemberUniqueStrings(result)
}

func lateMemberFieldTypes(program *semanticabi.ProgramImage, owner, memberName string) []string {
	owner = baseTypeName(owner)
	result := make([]string, 0)
	for _, definition := range program.Definitions {
		if definition.Kind != semanticabi.ProgramDefinitionStruct ||
			baseTypeName(program.Strings[definition.Name]) != owner {
			continue
		}
		for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
			member := program.DefinitionMembers[index]
			if member.Kind == semanticabi.ProgramDefinitionMemberField &&
				program.Strings[member.Name] == memberName && member.Type != semanticabi.NoIndex {
				result = append(result, program.Strings[program.Types[member.Type].Name])
			}
		}
	}
	return lateMemberUniqueStrings(result)
}

func lateMemberNominalDefinitions(program *semanticabi.ProgramImage, origins []lateMemberOrigin) []uint32 {
	seen := make(map[uint32]bool)
	for _, origin := range origins {
		name := baseTypeName(origin.Type)
		for index, definition := range program.Definitions {
			if (definition.Kind == semanticabi.ProgramDefinitionStruct || definition.Kind == semanticabi.ProgramDefinitionUnion) &&
				baseTypeName(program.Strings[definition.Name]) == name {
				seen[uint32(index)] = true
			}
		}
	}
	result := make([]uint32, 0, len(seen))
	for definition := range seen {
		result = append(result, definition)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func lateMemberDefinitionFunctions(
	program *semanticabi.ProgramImage,
	definitions []uint32,
	memberName string,
	arity uint32,
) []uint32 {
	seen := make(map[uint32]bool)
	for _, nominalIndex := range definitions {
		nominal := program.Definitions[nominalIndex]
		owner := baseTypeName(program.Strings[nominal.Name])
		for _, definition := range program.Definitions {
			if definition.TargetType == semanticabi.NoIndex || definition.Package != nominal.Package ||
				baseTypeName(program.Strings[program.Types[definition.TargetType].Name]) != owner {
				continue
			}
			for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
				member := program.DefinitionMembers[index]
				if member.Kind != semanticabi.ProgramDefinitionMemberMethod || member.Function == semanticabi.NoIndex ||
					program.Strings[member.Name] != memberName {
					continue
				}
				parameters := program.Functions[member.Function].ParameterCount
				if parameters == arity || parameters+1 == arity {
					seen[member.Function] = true
				}
			}
		}
	}
	result := make([]uint32, 0, len(seen))
	for function := range seen {
		result = append(result, function)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func lateMemberDefinitionLabels(program *semanticabi.ProgramImage, definitions []uint32) []string {
	result := make([]string, len(definitions))
	for index, definition := range definitions {
		record := program.Definitions[definition]
		result[index] = fmt.Sprintf("%d:%s:%s", definition, program.Strings[record.Package], program.Strings[record.Name])
	}
	return result
}

func lateMemberFunctionLabels(program *semanticabi.ProgramImage, functions []uint32) []string {
	result := make([]string, len(functions))
	for index, function := range functions {
		result[index] = fmt.Sprintf("%d:%s", function, program.Strings[program.Functions[function].QualifiedName])
	}
	return result
}

func lateMemberOriginLabels(origins []lateMemberOrigin) []string {
	result := make([]string, len(origins))
	for index, origin := range origins {
		result[index] = origin.Kind + ":" + origin.Type
	}
	sort.Strings(result)
	return result
}

func lateMemberUniqueOrigins(values []lateMemberOrigin) []lateMemberOrigin {
	seen := make(map[string]lateMemberOrigin)
	for _, value := range values {
		if strings.TrimSpace(value.Type) != "" {
			seen[value.Kind+"\x00"+value.Type] = value
		}
	}
	result := make([]lateMemberOrigin, 0, len(seen))
	for _, value := range seen {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Kind+"\x00"+result[i].Type < result[j].Kind+"\x00"+result[j].Type
	})
	return result
}

func lateMemberUniqueStrings(values []string) []string {
	seen := make(map[string]bool)
	for _, value := range values {
		if value != "" {
			seen[value] = true
		}
	}
	result := make([]string, 0, len(seen))
	for value := range seen {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
