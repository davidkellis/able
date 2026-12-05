package semanticruntime_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticruntime"
)

type programArgumentInventoryRow struct {
	Application       string   `json:"application"`
	ExplicitArguments []string `json:"explicit_arguments"`
	Caller            string   `json:"caller"`
	CallName          string   `json:"call_name"`
	Arity             uint32   `json:"arity"`
	Kind              uint32   `json:"kind"`
	Flags             uint32   `json:"flags"`
	TargetFunction    uint32   `json:"target_function"`
	Reachable         bool     `json:"reachable"`
	SourceFile        string   `json:"source_file"`
	SourceLine        uint32   `json:"source_line"`
	ExecutorRejection string   `json:"executor_rejection"`
}

type programArgumentInventorySummary struct {
	Applications             int    `json:"applications"`
	ApplicationsWithCalls    int    `json:"applications_with_calls"`
	ApplicationsWithCLIArgs  int    `json:"applications_with_cli_args"`
	ApplicationsWithBoth     int    `json:"applications_with_both"`
	ReachableOSArgumentCalls int    `json:"reachable_os_argument_calls"`
	DistinctCallers          int    `json:"distinct_callers"`
	AllRejectAtArgumentCall  bool   `json:"all_reject_at_argument_call"`
	AllOneOwnerProjection    bool   `json:"all_one_owner_projection"`
	RowsSHA256               string `json:"rows_sha256"`
	RowsEncodedBytes         int    `json:"rows_encoded_bytes"`
}

func TestProgramArgumentSnapshotInventoryCoversProjectedApplications(t *testing.T) {
	applications := []struct {
		name string
		args []string
	}{
		{name: "concurrent_audio_voices"},
		{name: "concurrent_graph_visitors"},
		{name: "concurrent_packet_codecs"},
		{name: "concurrent_scene_tiles"},
		{name: "concurrent_state_machines"},
		{name: "concurrent_stateful_pipeline"},
		{name: "concurrent_tree_folds"},
		{name: "versioned_telemetry_pipeline", args: []string{"--short"}},
	}
	rows := make([]programArgumentInventoryRow, 0, len(applications))
	callers := make(map[string]bool)
	withCalls := 0
	withCLIArgs := 0
	withBoth := 0
	allReject := true
	for index, application := range applications {
		program := loadGoverningProgram(t, application.name, uint64(12_300+index))
		instance, err := semanticruntime.NewInstanceForProgram(
			program,
			semanticruntime.FeatureSupport(),
			semanticruntime.NewProgramArguments(application.args),
		)
		if err != nil {
			t.Fatalf("%s instance: %v", application.name, err)
		}
		executor, executorErr := semanticruntime.NewExecutor(
			instance,
			semanticruntime.HostServices{},
		)
		if executorErr == nil {
			if closeErr := executor.Close(); closeErr != nil {
				t.Fatalf("%s close: %v", application.name, closeErr)
			}
		}
		rejection := ""
		if executorErr != nil {
			rejection = executorErr.Error()
		}
		if !strings.Contains(rejection, "unresolved call target __able_os_args/0") {
			allReject = false
		}
		applicationRows := programArgumentRows(
			t,
			application.name,
			application.args,
			program,
			rejection,
		)
		if len(applicationRows) > 0 {
			withCalls++
		}
		if len(application.args) > 0 {
			withCLIArgs++
			if len(applicationRows) > 0 {
				withBoth++
			}
		}
		for _, row := range applicationRows {
			callers[row.Caller] = true
		}
		rows = append(rows, applicationRows...)
	}
	sort.Slice(rows, func(i, j int) bool {
		left := rows[i].Application + "\x00" + rows[i].Caller + "\x00" + rows[i].SourceFile
		right := rows[j].Application + "\x00" + rows[j].Caller + "\x00" + rows[j].SourceFile
		if left != right {
			return left < right
		}
		return rows[i].SourceLine < rows[j].SourceLine
	})
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 3; run++ {
		again, marshalErr := json.Marshal(rows)
		if marshalErr != nil || !bytes.Equal(encoded, again) {
			t.Fatalf("inventory run %d changed: %v", run+1, marshalErr)
		}
	}
	digest := sha256.Sum256(encoded)
	summary := programArgumentInventorySummary{
		Applications:             len(applications),
		ApplicationsWithCalls:    withCalls,
		ApplicationsWithCLIArgs:  withCLIArgs,
		ApplicationsWithBoth:     withBoth,
		ReachableOSArgumentCalls: len(rows),
		DistinctCallers:          len(callers),
		AllRejectAtArgumentCall:  allReject,
		AllOneOwnerProjection:    withCalls == len(applications),
		RowsSHA256:               hex.EncodeToString(digest[:]),
		RowsEncodedBytes:         len(encoded),
	}
	const wantRowsSHA256 = "892720548a98f83d2437a89f537a188e4392898c7f60b847138eb3110413ee55"
	if summary.Applications != 8 || summary.ApplicationsWithCalls != 8 ||
		summary.ApplicationsWithCLIArgs != 1 || summary.ApplicationsWithBoth != 1 ||
		summary.ReachableOSArgumentCalls != 8 || summary.DistinctCallers != 1 ||
		summary.AllRejectAtArgumentCall || !summary.AllOneOwnerProjection ||
		summary.RowsSHA256 != wantRowsSHA256 || summary.RowsEncodedBytes != 2196 {
		t.Fatalf("program argument inventory drifted: %+v rows=%+v", summary, rows)
	}
	for _, row := range rows {
		if row.Caller != "args" || row.CallName != "__able_os_args" ||
			row.Arity != 0 || row.Kind != uint32(semanticabi.CallTargetBuiltin) ||
			row.Flags != 0 || row.TargetFunction != semanticabi.NoIndex ||
			!row.Reachable || !strings.HasSuffix(row.SourceFile, "able-stdlib/src/os.able") ||
			row.SourceLine != 84 {
			t.Fatalf("program argument call shape drifted: %+v", row)
		}
	}
	for _, row := range rows {
		t.Logf(
			"application=%s args=%q caller=%s call=%s/%d kind=%d flags=%#x target=%d reachable=%t source=%s:%d rejection=%q",
			row.Application,
			row.ExplicitArguments,
			row.Caller,
			row.CallName,
			row.Arity,
			row.Kind,
			row.Flags,
			row.TargetFunction,
			row.Reachable,
			row.SourceFile,
			row.SourceLine,
			row.ExecutorRejection,
		)
	}
	t.Logf("summary=%+v", summary)
}

func programArgumentRows(
	t *testing.T,
	application string,
	arguments []string,
	program *semanticabi.ProgramImage,
	rejection string,
) []programArgumentInventoryRow {
	t.Helper()
	rows := make([]programArgumentInventoryRow, 0)
	for _, call := range program.Calls {
		if call.Name == semanticabi.NoIndex || int(call.Name) >= len(program.Strings) ||
			program.Strings[call.Name] != "__able_os_args" || call.Arity != 0 {
			continue
		}
		if int(call.Caller) >= len(program.Functions) {
			t.Fatalf("%s argument call has invalid caller %d", application, call.Caller)
		}
		function := program.Functions[call.Caller]
		sourceFile := "<unknown>"
		sourceLine := uint32(0)
		if int(call.Source) < len(program.Sources) {
			source := program.Sources[call.Source]
			sourceLine = source.StartLine
			if int(source.File) < len(program.Strings) {
				sourceFile = program.Strings[source.File]
			}
		}
		rows = append(rows, programArgumentInventoryRow{
			Application:       application,
			ExplicitArguments: append([]string(nil), arguments...),
			Caller:            program.Strings[function.QualifiedName],
			CallName:          program.Strings[call.Name],
			Arity:             call.Arity,
			Kind:              uint32(call.Kind),
			Flags:             call.Flags,
			TargetFunction:    call.TargetFunction,
			Reachable:         function.Flags&semanticabi.ProgramFunctionReachable != 0,
			SourceFile:        sourceFile,
			SourceLine:        sourceLine,
			ExecutorRejection: rejection,
		})
	}
	return rows
}
