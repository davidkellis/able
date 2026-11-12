# Able v12

go_dir := "v12/interpreters/go"
cmd_able_dir := go_dir / "cmd/able"
kernel_embed_dir := go_dir / "internal/moduleenv/embedded/kernel"

# Copy kernel source into the embedded/ directory for go:embed
embed:
    mkdir -p {{kernel_embed_dir}}/src
    cp v12/kernel/package.yml {{kernel_embed_dir}}/
    cp v12/kernel/src/*.able {{kernel_embed_dir}}/src/

# Build the able binary
build: embed
    cd {{go_dir}} && go build -o able ./cmd/able
    cp {{go_dir}}/able ./able

# Build with optimizations stripped for smaller binary
build-small: embed
    cd {{go_dir}} && go build -ldflags="-s -w" -o able ./cmd/able
    cp {{go_dir}}/able ./able

# Run all tests
test: embed
    cd {{go_dir}} && go test ./pkg/runtime/... ./pkg/interpreter/... ./pkg/compiler/...

# Run CLI tests
test-cli: embed
    cd {{go_dir}} && go test ./cmd/able/...

# Clean build artifacts
clean:
    rm -f able {{go_dir}}/able v12/wasm/ablewasm.wasm
    rm -rf {{cmd_able_dir}}/embedded/

# Build the pre-parsed-AST JS/WASM prototype. The output is ignored and is
# removable with just clean or just cleanup-apply.
wasm-build:
    cd {{go_dir}} && GOOS=js GOARCH=wasm go build -o ../../wasm/ablewasm.wasm ./cmd/ablewasm

# Link and execute the prototype through Node without requiring tree-sitter or
# npm dependencies; the checked-in sample is already fixture-style AST JSON.
wasm-smoke: wasm-build
    cd v12/wasm && node module_loader.test.mjs
    cd v12/wasm && node source_request.test.mjs
    cd v12/wasm && node run_prototype.mjs --module-json ./samples/addition.ast.json --wasm ./ablewasm.wasm --exec-mode treewalker
    cd v12/wasm && node run_prototype.mjs --module-json ./samples/addition.ast.json --wasm ./ablewasm.wasm --exec-mode bytecode
    cd v12/wasm && node run_prototype.mjs --module-json ./samples/host-output.ast.json --wasm ./ablewasm.wasm --exec-mode treewalker --expect-host-stdout 'wasm host output\n' --expect-host-stderr ''
    cd v12/wasm && node run_prototype.mjs --module-json ./samples/host-output.ast.json --wasm ./ablewasm.wasm --exec-mode bytecode --expect-host-stdout 'wasm host output\n' --expect-host-stderr ''
    cd v12/wasm && node run_prototype.mjs --module-json ./samples/host-error.ast.json --wasm ./ablewasm.wasm --exec-mode treewalker --expect-host-stdout '' --expect-host-stderr 'decode module json: decode Module: invalid argument\n' --expect-response-ok false
    cd v12/wasm && node run_prototype.mjs --module-json ./samples/extern-go-unavailable.ast.json --wasm ./ablewasm.wasm --exec-mode treewalker --expect-host-stdout '' --expect-host-stderr 'evaluate module: extern function host_value is unavailable on js/wasm; browser host callbacks are not implemented\n' --expect-response-ok false
    cd v12/wasm && node run_prototype.mjs --module-json ./samples/extern-go-unavailable.ast.json --wasm ./ablewasm.wasm --exec-mode bytecode --expect-host-stdout '' --expect-host-stderr 'evaluate module: extern function host_value is unavailable on js/wasm; browser host callbacks are not implemented\n' --expect-response-ok false

# Exercise browser source parsing plus a dependency-first static import closure.
# Requires `cd v12/wasm && npm ci` because the parser dependency is optional.
wasm-source-module-smoke: wasm-build
    cd v12/wasm && node run_prototype.mjs --source ./samples/modules/main.able --module-root ./samples/modules --wasm ./ablewasm.wasm --exec-mode treewalker --expect-host-stdout '42\n' --expect-host-stderr ''
    cd v12/wasm && node run_prototype.mjs --source ./samples/modules/main.able --module-root ./samples/modules --wasm ./ablewasm.wasm --exec-mode bytecode --expect-host-stdout '42\n' --expect-host-stderr ''

# Runs actual Able source through a real headless Firefox + Go/WASM runtime.
# Requires Firefox, geckodriver, and `cd v12/wasm && npm ci` for tree-sitter.
wasm-browser-smoke: wasm-build
    cd v12/wasm && node browser_smoke.test.mjs

# Preview removable v12-generated artifacts without changing the workspace.
cleanup:
    ./scripts/cleanup.sh

# Remove generated v12 caches, benchmark workspaces, fixture targets, and binaries.
cleanup-apply:
    ./scripts/cleanup.sh --apply

# Preview removal of generated artifacts and archived local profiling evidence.
cleanup-archives-preview:
    ./scripts/cleanup.sh --include-profiles

# Also remove archived local profiling artifacts; they are not needed to build or test.
cleanup-archives:
    ./scripts/cleanup.sh --apply --include-profiles

# Refresh pinned, verifier-backed sibling Go reference measurements.
bench-go-reference *args:
    ./v12/bench_refresh_go_refs {{args}}

# Refresh pinned, verifier-backed sibling Python/Ruby reference measurements.
bench-interpreter-reference *args:
    ./v12/bench_refresh_interpreter_refs {{args}}

# Verify that one CPU is quiet enough before a pinned performance measurement.
bench-host-check *args:
    ./v12/bench_host_cpu_check {{args}}

# Statically validate every active portable benchmark/reference lane and local fixture.
bench-catalog-check *args:
    ./v12/bench_catalog_check {{args}}
    python3 ./v12/bench_feature_coverage_check_test.py
    python3 ./v12/bench_feature_interaction_matrix_test.py
    python3 ./v12/bench_feature_interaction_triples_test.py
    python3 ./v12/bench_operation_depth_check_test.py

# Validate the reviewed mode-aware scorecard selection and its fast protocol tests.
bench-selection-check:
    ./v12/bench_selection_manifest_check
    python3 ./v12/bench_execution_contract_test.py
    python3 ./v12/bench_preserved_compiled_report_test.py
    python3 ./v12/bench_scorecard_selection_test.py
    python3 ./v12/bench_refresh_external_scorecard_test.py

# Refresh fresh references and all compiled/bytecode rows in bounded groups,
# defaulting to five independent verifier-backed samples per row before writing
# one dated aggregate scorecard; pass --no-promote to retain the current report.
bench-scorecard-refresh *args:
    ./v12/bench_refresh_external_scorecard {{args}}

# Emit debug-only compiled boundary counters across verifier-backed applications.
bench-compiled-boundary-audit *args:
    ./v12/bench_compiled_boundary_audit {{args}}

# Emit debug-only residual generated call-path counters across verifier-backed applications.
bench-compiled-call-path-audit *args:
    ./v12/bench_compiled_boundary_audit --telemetry call-path {{args}}

# Build all selected applications first, then time the unchanged binaries in
# forward/reverse verifier-backed cohorts with an explicit variance rejection.
bench-preserved-compiled *args:
    ./v12/bench_compare_preserved_compiled {{args}}

# Rebuild the checked-in report from existing verifier-backed application runs.
bench-scoreboard *args:
    ./v12/bench_external_scoreboard --write-current {{args}}

# Fast CI-safe check: verifies the report is synchronized; never executes benchmarks.
bench-scoreboard-check:
    ./v12/bench_external_scoreboard --check
    python3 ./v12/bench_scorecard_evidence_check.py \
        --scorecard ./v12/docs/perf-baselines/external-scoreboard-current.json \
        --selection-manifest ./v12/bench-selection-manifest.json \
        --require-runs 5
    python3 ./v12/bench_scorecard_evidence_check_test.py
    python3 ./v12/bench_composite_interface_contract_reconciliation_test.py
    ./v12/bench_composite_interface_contract_reconciliation --check
    ./v12/bench_performance_evidence_ledger --check

# Require complete repeated Able/reference evidence for every reviewed row.
bench-scorecard-evidence-check *args:
    python3 ./v12/bench_scorecard_evidence_check.py \
        --scorecard ./v12/docs/perf-baselines/external-scoreboard-current.json \
        --selection-manifest ./v12/bench-selection-manifest.json \
        --require-runs 5 {{args}}

# Rebuild the complete selected-row ownership/disposition ledger without timing.
bench-frontier *args:
    python3 ./v12/bench_performance_frontier.py {{args}}

# Fast CI-safe check that the frontier still matches its pinned inputs.
bench-frontier-check:
    python3 ./v12/bench_performance_frontier_test.py
    python3 ./v12/bench_performance_frontier.py --check

# Reconcile the current frontier with optimistic per-engine architecture bounds.
# This is deterministic and never executes benchmark workloads.
bench-architecture-budget-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && go test ./internal/semanticruntime/... -count=1 -timeout 60s
    cd v12/interpreters/go && go test ./internal/semanticabi/... -count=1 -timeout 60s
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/flowreport -project-root ../../.. -out ../../docs/perf-baselines/2026-07-22-semantic-abi-shadow-image-lowering.json -check
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/programclosureaudit -project-root ../../.. -out ../../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m2r-whole-program-closure-retained.json -check
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/heapreport -out ../../docs/perf-baselines/2026-07-22-shared-value-heap-conformance-contract.json -check
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/bindingreport -out ../../docs/perf-baselines/2026-07-22-shared-value-heap-contract-reconciliation.json -check
    python3 ./v12/bench_runtime_contract_reconciliation_test.py
    ./v12/bench_runtime_contract_reconciliation --check
    python3 ./v12/bench_shared_value_heap_production_pilot_test.py
    ./v12/bench_shared_value_heap_production_pilot --check
    python3 ./v12/bench_shared_runtime_closed_region_cutover_test.py
    ./v12/bench_shared_runtime_closed_region_cutover --check
    python3 ./v12/bench_performance_evidence_ledger_test.py
    ./v12/bench_performance_evidence_ledger --check
    python3 ./v12/bench_bytecode_architecture_budget_test.py
    python3 ./v12/bench_compiled_architecture_budget_test.py
    python3 ./v12/bench_residual_cost_model_test.py
    python3 ./v12/bench_semantic_work_amplification_test.py
    python3 ./v12/bench_cross_engine_architecture_budget_test.py
    python3 ./v12/bench_cross_engine_structural_strategy_test.py
    python3 ./v12/bench_portable_vm_backend_adr_test.py
    python3 ./v12/bench_shared_runtime_semantic_abi_test.py
    python3 ./v12/bench_bytecode_semantic_region_feasibility_test.py
    python3 ./v12/bench_bytecode_native_hot_tier_budget_test.py
    python3 ./v12/bench_architecture_evidence_chain_test.py
    ./v12/bench_cross_engine_architecture_budget --check
    ./v12/bench_bytecode_semantic_region_feasibility --check
    ./v12/bench_architecture_evidence_chain --check

# Check the production-neutral M0 semantic-runtime ownership contract.
bench-semantic-runtime-m0-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && go test ./internal/semanticruntime/... -count=1 -timeout 60s

# Check the non-executing M1 single heap, explicit roots, and test-only binding.
bench-semantic-runtime-m1-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && go test ./internal/semanticruntime/... ./internal/semanticabi/gobinding -count=1 -timeout 60s
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/heapreport -out ../../docs/perf-baselines/2026-07-22-shared-value-heap-conformance-contract.json -check
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/bindingreport -out ../../docs/perf-baselines/2026-07-22-shared-value-heap-contract-reconciliation.json -check

# Check the retained M2 package-local image and M2R whole-program closure.
bench-semantic-runtime-m2-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && go test ./internal/semanticabi/... ./internal/semanticruntime/... -count=1 -timeout 60s
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/programclosureaudit -project-root ../../.. -out ../../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m2r-whole-program-closure-retained.json -check
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/heapreport -out ../../docs/perf-baselines/2026-07-22-shared-value-heap-conformance-contract.json -check
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/bindingreport -out ../../docs/perf-baselines/2026-07-22-shared-value-heap-contract-reconciliation.json -check

# Check M2R: entry-only images fail closure while complete images pass preflight.
bench-semantic-runtime-m3-closure-check:
    cd v12/interpreters/go && go test ./internal/semanticabi/programlower -count=1 -timeout 60s
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/programclosureaudit -project-root ../../.. -out ../../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m2r-whole-program-closure-retained.json -check

# Explicit alias for the repaired whole-program image tranche.
bench-semantic-runtime-m2r-check: bench-semantic-runtime-m2-check

# Check the retained M3R zero-crossing synchronous semantic executor.
bench-semantic-runtime-m3r-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && go test ./internal/semanticabi/... ./internal/semanticruntime/... -count=1 -timeout 60s
    cd v12/interpreters/go && go test ./cmd/able -run 'TestParseSemanticBytecodeExecMode|TestSemanticBytecode(CallableFixtureSelectsBeforeStart|SelectsBeforeProgramEvaluation|TypechecksBeforeSelection)' -count=1 -timeout 60s
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/programclosureaudit -project-root ../../.. -out ../../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m2r-whole-program-closure-retained.json -check

# Check the retained production-neutral M4P preparation instrumentation.
bench-semantic-runtime-m4p-check:
    cd v12/interpreters/go && go test ./internal/semanticabi/cmd/imageprepreport ./internal/semanticabi/programlower ./pkg/driver -run 'Test(CacheRecord|SourceClosure|CheckedProgram|LoaderPhase)' -count=1 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m4p-image-preparation-authorized.json >/dev/null

# Check the M4C exact-invalidated compact image cache and retained M3R owner.
bench-semantic-runtime-m4c-check: bench-semantic-runtime-m3r-check
    cd v12/interpreters/go && go test ./internal/semanticabi/programcache ./pkg/driver -run 'Test(Prepare|BuildKey|CompactRecord|CurrentToolchain|Prune|ProductionDependenciesExcludeLegacyOwners|LoaderRecordsParsedSource)' -count=1 -timeout 60s
    cd v12/interpreters/go && go test ./cmd/able -run 'TestSemanticBytecode(CallableFixtureSelectsBeforeStart|SelectsBeforeProgramEvaluation|TypechecksBeforeSelection|ImageCacheMissHitAndSourceInvalidation)' -count=1 -timeout 60s

# Check M4R structured effects/concurrency over the retained M3R+M4C owner.
bench-semantic-runtime-m4r-check: bench-semantic-runtime-m4c-check
    cd v12/interpreters/go && go test ./internal/semanticruntime -run 'Test(StructuredEffectPayloadCopiesScalarRequestAndResult|SemanticMutexCapabilityUsesStableHostIDAndLeavesNoHostRoots|FutureAwaitRaceSchedulerIsDeterministicAndLeakFree|SemanticExecutorGoverningProgramParityAndZeroOrdinaryCrossings)' -count=1 -timeout 60s
    cd v12/interpreters/go && go test ./cmd/able -run 'TestSemanticBytecodeFutureCacheMissHitParity' -count=1 -timeout 60s

# Check the production-neutral M5P tree-walker ownership model and image gate.
bench-semantic-runtime-m5p-check: bench-semantic-runtime-m4r-check
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/treewalkermigrationreport -project-root ../../.. -out ../../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5p-treewalker-feasibility-no-go.json -check
    cd v12/interpreters/go && go test ./internal/semanticruntime -run '^TestTreewalkerModelUsesOnlyImageIDsCellsAndEnumeratedRoots$' -count=1 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run 'TestStdlib(ChannelMutexPreludeSmoke|ChannelMutexModuleLoader|LinkedListEnumerableMethodsExecuteInBothModes|LinkedListSatisfiesBaseIterableInterfaceInBothModes|LinkedListConcreteForLoopStillExecutesInBothModes|ResultAcceptsImportedErrorImplementation|RaiseUsesImportedErrorMessage)$' -count=1 -timeout 60s

# Check M5I definition-only admission and general AST-free truthiness coverage.
bench-semantic-runtime-m5i-check: bench-semantic-runtime-m5p-check
    cd v12/interpreters/go && go test ./internal/semanticabi ./internal/semanticabi/programlower -run 'TestFlowMoveAssignabilityPreservesNullableAndUnionDirection|TestDefinitionOnlyModuleFreezesWithoutSyntheticFunction' -count=1 -timeout 60s
    cd v12/interpreters/go && go test ./internal/semanticruntime -run '^TestSemanticExecutorTruthinessParityAcrossUnlikePrograms$' -count=3 -timeout 60s
    cd v12/interpreters/go && go run ./cmd/able check ../../../v12/fixtures/exec/12_05_mutex_lock_unlock/main.able
    python3 -m json.tool v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5i-program-image-truthiness-retained.json >/dev/null
    jq -e '.decision == "retain-general-image-coverage-continue-before-live-m5" and .representative_admission.retained_m5i.images_frozen == 12 and .representative_admission.retained_m5i.preflight_admitted == 3 and .gates.three_unlike_programs_wholly_flow_lowered and .gates.zero_ordinary_crossings and (.production_selection_changed | not)' v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5i-program-image-truthiness-retained.json >/dev/null

# Check the production-neutral M5CP callable/closure ABI authorization.
bench-semantic-runtime-m5cp-check: bench-semantic-runtime-m5i-check
    cd v12/interpreters/go && GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestCallableClosureModelUsesOneSemanticOwnerAndDeterministicRecords$' -count=3 -timeout 60s
    cd v12/interpreters/go && GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(07_02_lambdas_closures_capture|12_05_mutex_lock_unlock|06_12_19_stdlib_concurrency_channel_mutex_queue)$' -count=3 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5cp-callable-closure-abi-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-callable-closure-image-implementation" and .gates.one_semantic_owner and .gates.deterministic_encoding and .gates.recursion_proved and .gates.mutable_capture_proved and .gates.generic_callback_proved and .gates.error_unwind_proved and .gates.cleanup_proved and .gates.three_unlike_fixture_parity_repeated and .gates.zero_ordinary_crossings and (.production_selection_changed | not) and (.live_route_retained | not)' v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5cp-callable-closure-abi-authorized.json >/dev/null

# Check the retained M5CR live callable/closure program-image implementation.
bench-semantic-runtime-m5cr-check: bench-semantic-runtime-m5cp-check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run 'TestSemanticExecutorCallableImagesPreserveCapturesAndCleanup|TestCallableProgramEncodingIsDeterministic' -count=3 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/programlower -run '^TestCallableGoverningExecutionClosuresAreAdmitted$' -count=3 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./cmd/able -run '^TestSemanticBytecodeCallableFixtureSelectsBeforeStart$' -count=3 -timeout 60s
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/treewalkermigrationreport -project-root ../../.. -out ../../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5p-treewalker-feasibility-no-go.json -check
    python3 -m json.tool v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5cr-live-callable-image-retained.json >/dev/null
    jq -e '.decision == "retain-live-callable-closure-program-image" and .image.format_version == 4 and .image.semantic_version == 4 and .image.program_format_version == 4 and .image.opcode_count == 46 and .representative_admission.preflight_admitted == 6 and .representative_admission.flow_functions == 1658 and .representative_admission.preflight_functions == 11 and .gates.three_governing_programs_execute and .gates.shared_mutable_bindings and .gates.deterministic_encoding and .gates.zero_ordinary_crossings and .gates.complete_fixture_parity and .gates.broad_stdlib and (.production_selection_changed | not)' v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5cr-live-callable-image-retained.json >/dev/null

# Check the retained M5RR exact rejection evidence and six-program no-go.
bench-semantic-runtime-m5rr-check: bench-semantic-runtime-m5cr-check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/programlower ./internal/semanticabi/programcache -run 'TestFlowRejectionReasonsAreCompleteAndDeterministic|TestCheckedProgramBindsTypecheckToItsLoaderResult|TestCompactRecordIsDeterministicAndRejectsWrongKeyOrTrailingData' -count=3 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -project-root ../../.. -out ../../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5rr-exact-rejection-census-no-go.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(06_08_array_ops_mutability|11_00_errors_match_loop_combo|06_07_iterator_pipeline|10_04_interface_dispatch_defaults_generics|13_04_import_alias_selective_dynimport|12_02_future_fairness_cancellation)$' -count=3 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5rr-exact-rejection-census-no-go.json >/dev/null
    jq -e '.decision == "retain-rejection-evidence-no-shared-owner" and ([.programs[].preflight_functions] | add) == 11 and ([.programs[] | select(.candidate_scope) | .preflight_functions] | add) == 8 and (.unresolved_call_features | length) == 2 and .gates.six_programs_frozen and .gates.all_preflight_functions_classified and .gates.one_reason_per_preflight_function and .gates.dynamic_boundary_separated and (.gates.three_unlike_programs_share_owner | not) and (.gates.execution_code_retained | not) and (.gates.production_selection_changed | not)' v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5rr-exact-rejection-census-no-go.json >/dev/null

# Check the production-neutral M5RC corpus rejection census and authorized owner.
bench-semantic-runtime-m5rc-check: bench-semantic-runtime-m5rr-check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/cmd/rejectionreport -count=3 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5rc-corpus-rejection-census-authorized.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(02_lexical_comments_identifiers|04_04_reserved_underscore_types|04_07_02_alias_generic_substitution|04_07_03_alias_scope_visibility_imports|06_01_compiler_compound_assignment|06_01_compiler_dynamic_member_access|06_01_compiler_index_assignment|06_01_compiler_index_assignment_value|06_01_compiler_index_statement|06_01_compiler_map_literal|06_01_literals_array_map_inference|06_03_operator_overloading_interfaces|06_08_array_ops_mutability|06_09_lexical_trailing_commas_line_join|06_12_02_stdlib_array_helpers|08_01_bytecode_if_indexing|11_03_rescue_rethrow_standard_errors)$' -count=3 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5rc-corpus-rejection-census-authorized.json >/dev/null
    jq -e '.decision == "authorize-general-owner-feasibility-no-execution-change" and .corpus.inventoried_fixtures == 284 and .corpus.typecheck_diagnostic_fixtures == 10 and .corpus.source_backed_executable_fixtures == 274 and .corpus.attempted_executable_fixtures == 274 and .corpus.frozen_fixtures == 204 and .corpus.preflight_functions == 285 and .corpus.reachable_rejections == 148 and .corpus.unreachable_rejections == 137 and .corpus.required_unresolved_call_features == 120 and .corpus.explicit_dynamic_import_features == 5 and .corpus.unresolved_dynamic_call_features == 114 and .corpus.eligible_unresolved_call_features == 1 and .qualified_candidate.owner == "ast-node-indexexpression" and (.qualified_candidate.programs | length) == 17 and (.qualified_candidate.families | length) == 10 and .qualified_candidate.reachable_occurrences == 19 and (.failures | length) == 70 and .gates.complete_executable_inventory and .gates.all_executable_fixtures_classified and (.gates.all_executable_fixtures_frozen | not) and .gates.exact_reason_coverage and .gates.reachability_separated and .gates.dynamic_boundary_separated and .gates.three_unlike_programs_share_owner and (.gates.execution_code_retained | not) and (.gates.production_selection_changed | not) and .required_next_lane == "M5CF-general-index-expression-feasibility"' v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5rc-corpus-rejection-census-authorized.json >/dev/null

# Check the production-neutral M5CF general Index/IndexMut feasibility model.
bench-semantic-runtime-m5cf-check: bench-semantic-runtime-m5rc-check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestIndexProtocolModelUsesFrozenTargetsAndOneSemanticOwner$' -count=3 -timeout 60s
    if rg -n '"able/interpreter-go/pkg/(ast|runtime|interpreter)"' v12/interpreters/go/internal/semanticruntime/index_model_test.go v12/interpreters/go/internal/semanticruntime/index_model_codec_test.go; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(04_07_02_alias_generic_substitution|06_01_compiler_compound_assignment|06_01_compiler_index_assignment_value|06_03_operator_overloading_interfaces|06_08_array_ops_mutability|11_03_rescue_rethrow_standard_errors)$' -count=3 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5cf-general-index-feasibility-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-general-index-program-image-implementation" and .model.functions == 4 and .model.instructions == 8 and .model.expressions == 10 and .model.static_sites == 8 and .model.numeric_nominal_receiver_types == 2 and .model.deterministic_binary_round_trip and (.model.representation.named_type_discrimination | not) and (.model.representation.container_specific_record | not) and .model.assignment_target_validation.requires_index_get and .model.assignment_target_validation.requires_index_mut_set and (.model.assignment_target_validation.plain_assignment_invokes_get | not) and .model.assignment_target_validation.plain_assignment_invokes_set and .unlike_fixture_gate.repeated_parity_runs == 3 and .unlike_fixture_gate.distinct_programs == 6 and .unlike_fixture_gate.distinct_families == 5 and .gates.one_semantic_owner and .gates.frozen_protocol_targets and .gates.two_unrelated_nominal_receiver_types and .gates.no_named_type_discrimination and .gates.shared_nominal_representation and .gates.ast_free_records and .gates.deterministic_encoding and .gates.enumerated_roots and .gates.rhs_first_assignment and .gates.receiver_and_key_single_evaluation and .gates.assignment_value_proved and .gates.alias_identity_proved and .gates.semantic_error_result_proved and .gates.failed_write_atomicity_proved and .gates.dynamic_preflight_proved and .gates.cleanup_proved and .gates.six_program_five_family_parity_repeated and .gates.zero_ordinary_crossings and .gates.production_selection_unchanged and (.production_selection_changed | not) and (.live_route_retained | not) and .required_next_lane == "M5CI-live-general-index-program-image-implementation"' v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5cf-general-index-feasibility-authorized.json >/dev/null

# Check the retained M5CI live general Index/IndexMut program-image tranche.
# This intentionally does not depend on the historical M5CF report chain:
# current admission must differ after the authorized live implementation.
bench-semantic-runtime-m5ci-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run 'TestSemanticExecutor(GeneralIndexFixturesPreserveParityAndCleanup|RejectsDynamicIndexTargetBeforeEvaluation)' -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/flow ./internal/semanticabi/programlower -run 'Test(IndexFlowUsesDistinctFrozenProtocolTargetsAndRoundTrips|IndexProtocolSelectionsFreezeNativeAndNominalTargets)' -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -project-root ../../.. -out ../../docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ci-general-index-retained-representative.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ci-general-index-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(04_07_02_alias_generic_substitution|06_01_compiler_compound_assignment|06_01_compiler_index_assignment_value|06_03_operator_overloading_interfaces|06_08_array_ops_mutability|11_03_rescue_rethrow_standard_errors)$' -count=3 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^(TestStdlibResultAcceptsImportedErrorImplementation|TestStdlibRaiseUsesImportedErrorMessage|TestStdlibChannelMutexPreludeSmoke|TestStdlibChannelMutexModuleLoader|TestStringIteratorRunsAfterStdlibImport|TestArrayHelpersRequireStdlib|TestStringHelpersRequireStdlib|TestStdlibLinkedListEnumerableMethodsExecuteInBothModes|TestStdlibLinkedListSatisfiesBaseIterableInterfaceInBothModes|TestStdlibLinkedListConcreteForLoopStillExecutesInBothModes)$' -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/typechecker ./pkg/driver ./cmd/able -run 'TestSemanticBytecode(SelectsBeforeProgramEvaluation|TypechecksBeforeSelection)' -count=1 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ci-general-index-retained.json >/dev/null
    jq -e '.decision == "retain-live-general-index-program-image" and .image.format_version == 5 and .image.semantic_version == 5 and .image.program_format_version == 5 and .image.opcode_count == 49 and .governing_fixture_gate.repeated_runs == 3 and .governing_fixture_gate.distinct_programs == 6 and .governing_fixture_gate.distinct_families == 5 and .governing_fixture_gate.exact_output and .governing_fixture_gate.zero_ordinary_crossings and .governing_fixture_gate.no_retained_roots and .representative_admission.after.flow_functions == 1661 and .representative_admission.after.preflight_functions == 8 and .corpus_admission.after.flow_functions == 28976 and .corpus_admission.after.preflight_functions == 261 and .corpus_admission.after.reachable_rejections == 126 and .gates.general_protocol_rule and .gates.native_static_array_rule and .gates.no_named_nonprimitive_rule and .gates.dynamic_preflight and .gates.failed_write_atomicity and .gates.rescue_rethrow_ensure and .gates.broad_admission_improved and (.production_selection_changed | not) and .live_route_retained and .required_next_lane == "M5MF-general-match-pattern-lowering-feasibility"' v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ci-general-index-retained.json >/dev/null

# Check the production-neutral M5MF general match-pattern feasibility model.
bench-semantic-runtime-m5mf-check: bench-semantic-runtime-m5ci-check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestMatchPatternModelUsesASTFreeDecisionImage$' -count=3 -timeout 60s
    if rg -n '"able/interpreter-go/pkg/(ast|runtime|interpreter)"' v12/interpreters/go/internal/semanticruntime/match_model_test.go v12/interpreters/go/internal/semanticruntime/match_model_codec_test.go; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(06_01_compiler_compound_assignment_overflow|06_01_compiler_division_by_zero|06_01_compiler_divmod_overflow|06_01_compiler_integer_overflow|06_01_compiler_integer_overflow_mul|06_01_compiler_integer_overflow_sub|06_01_compiler_pow_negative_exponent|06_01_compiler_pow_overflow|06_01_compiler_shift_out_of_range|06_01_compiler_unary_overflow|06_05_control_flow_expr_value|08_01_bytecode_match_basic|08_01_bytecode_match_subject|08_01_union_match_basic)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    python3 -m json.tool v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5mf-general-match-pattern-feasibility-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-general-match-pattern-program-image-implementation" and .starting_gap.reachable_occurrences == 14 and .starting_gap.programs == 14 and .starting_gap.fixture_families == 3 and .starting_gap.all_current_reachable_occurrences_are_literal_patterns and .model.types == 9 and .model.type_members == 2 and .model.constants == 6 and .model.patterns == 12 and .model.child_edges == 4 and .model.guards == 2 and .model.static_sites == 6 and .model.deterministic_binary_round_trip and (.model.representation.named_type_discrimination | not) and (.model.representation.container_specific_record | not) and (.model.representation.ast_or_legacy_value_field | not) and .unlike_fixture_gate.repeated_parity_runs == 3 and .unlike_fixture_gate.distinct_programs == 14 and .unlike_fixture_gate.distinct_families == 3 and .gates.exact_residual_census_inventoried and .gates.one_compositional_pattern_owner and .gates.ast_free_records and .gates.deterministic_encoding and .gates.literal_binding_array_nested_struct_union_guard_coverage and .gates.left_to_right_destructuring and .gates.transactional_binding_scope and .gates.non_exhaustive_semantic_error and .gates.nominal_identity_proved and .gates.error_matching_proved and .gates.enumerated_roots and .gates.cleanup_proved and .gates.dynamic_preflight_proved and .gates.zero_ordinary_crossings and .gates.fourteen_program_three_family_parity_repeated and .gates.full_fixture_parity_batched and .gates.production_selection_unchanged and (.gates.execution_code_retained | not) and (.production_selection_changed | not) and (.live_route_retained | not) and .required_next_lane == "M5MI-live-general-match-pattern-program-image-implementation"' v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5mf-general-match-pattern-feasibility-authorized.json >/dev/null

# Check the retained M5MI live general match-pattern program-image tranche.
# This intentionally does not depend on historical reports whose admission
# counts and semantic ABI identities predate the live implementation.
bench-semantic-runtime-m5mi-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run 'TestSemanticExecutor(GeneralMatchFixturesPreserveParityAndCleanup|MatchGuardFallthroughIsNonExhaustiveAndCleansUp)|TestLiveArrayPatternCommitsBindingsOnlyAfterFullMatch' -count=3 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -project-root ../../.. -out ../../docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5mi-live-general-match-retained-representative.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5mi-live-general-match-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(06_01_compiler_compound_assignment_overflow|06_01_compiler_division_by_zero|06_01_compiler_divmod_overflow|06_01_compiler_integer_overflow|06_01_compiler_integer_overflow_mul|06_01_compiler_integer_overflow_sub|06_01_compiler_pow_negative_exponent|06_01_compiler_pow_overflow|06_01_compiler_shift_out_of_range|06_01_compiler_unary_overflow|06_05_control_flow_expr_value|08_01_bytecode_match_basic|08_01_bytecode_match_subject|08_01_union_match_basic)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^(TestStdlibResultAcceptsImportedErrorImplementation|TestStdlibRaiseUsesImportedErrorMessage|TestStdlibChannelMutexPreludeSmoke|TestStdlibChannelMutexModuleLoader|TestStringIteratorRunsAfterStdlibImport|TestArrayHelpersRequireStdlib|TestStringHelpersRequireStdlib|TestStdlibLinkedListEnumerableMethodsExecuteInBothModes|TestStdlibLinkedListSatisfiesBaseIterableInterfaceInBothModes|TestStdlibLinkedListConcreteForLoopStillExecutesInBothModes)$' -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/typechecker ./pkg/driver ./cmd/able -run 'TestSemanticBytecode(SelectsBeforeProgramEvaluation|TypechecksBeforeSelection)' -count=1 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5mi-live-general-match-retained.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5mi-live-general-match-retained-representative.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5mi-live-general-match-retained-corpus.json >/dev/null
    jq -e '.decision == "retain-live-general-match-pattern-program-image" and .image.format_version == 6 and .image.semantic_version == 6 and .image.program_format_version == 6 and .image.section_count == 9 and .image.opcode_count == 51 and .starting_gap.total_reachable_functions_recovered == 16 and .governing_execution_gate.repeated_runs == 3 and .governing_execution_gate.distinct_programs == 7 and .governing_execution_gate.distinct_families == 4 and .governing_execution_gate.exact_output_or_error and .governing_execution_gate.zero_ordinary_crossings and .governing_execution_gate.no_retained_roots_after_success_or_error and .representative_admission.after.flow_functions == 1661 and .representative_admission.after.preflight_functions == 8 and .corpus_admission.after.flow_functions == 28992 and .corpus_admission.after.preflight_functions == 245 and .corpus_admission.after.reachable_rejections == 110 and .benchmark_admission.current_external_applications == 66 and .benchmark_admission.newly_admitted_applications == 0 and (.benchmark_admission.comparison_required | not) and .gates.general_compositional_rule and .gates.native_primitive_and_array_carriers_preserved and .gates.no_named_nonprimitive_rule and .gates.ast_free_runtime_image and .gates.broad_admission_improved and (.production_selection_changed | not) and .live_route_retained and .required_next_lane == "M5UF-general-interface-existential-upcast-feasibility"' v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5mi-live-general-match-retained.json >/dev/null
    jq -e '([.programs[].flow_functions] | add) == 1661 and ([.programs[].preflight_functions] | add) == 8' v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5mi-live-general-match-retained-representative.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 28992 and .corpus.preflight_functions == 245 and .corpus.reachable_rejections == 110 and .qualified_candidate.owner == "interface-existential-upcast" and (.qualified_candidate.programs | length) == 10 and (.qualified_candidate.families | length) == 10 and .qualified_candidate.reachable_occurrences == 10 and .required_next_lane == "M5UF-general-interface-existential-upcast-feasibility"' v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5mi-live-general-match-retained-corpus.json >/dev/null

# Check the production-neutral M5UF general interface-upcast feasibility model.
bench-semantic-runtime-m5uf-check: bench-semantic-runtime-m5mi-check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestInterfaceUpcast(WitnessesExposeGeneralFrozenConformanceInputs|ModelUsesExistingSemanticOwnership)$' -count=3 -timeout 60s
    if rg -n '"able/interpreter-go/pkg/(ast|runtime|interpreter)"' v12/interpreters/go/internal/semanticruntime/interface_upcast_model_test.go v12/interpreters/go/internal/semanticruntime/interface_upcast_model_codec_test.go v12/interpreters/go/internal/semanticruntime/interface_upcast_inventory_test.go; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(10_01_interface_defaults_composites|10_03_interface_type_dynamic_dispatch|10_04_interface_dispatch_defaults_generics|10_06_interface_generic_param_dispatch|10_07_interface_default_chain|10_08_interface_default_override|10_12_interface_union_target_dispatch|10_15_interface_default_generic_method|10_16_interface_value_storage|10_18_recursive_self_static_safety)$' -count=3 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5uf-general-interface-upcast-feasibility-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-general-interface-upcast-program-image-implementation" and .starting_gap.reachable_occurrences == 10 and .starting_gap.programs == 10 and .starting_gap.fixture_families == 10 and .starting_gap.all_current_occurrences_are_concrete_to_interface_moves and .model.types == 15 and .model.interfaces == 7 and .model.implementations == 7 and .model.static_sites == 7 and .model.dynamic_sites == 1 and .model.dispatch_sites == 11 and .model.deterministic_binary_round_trip and (.model.representation.named_type_discrimination | not) and (.model.representation.container_specific_record | not) and (.model.representation.ast_or_legacy_value_field | not) and .unlike_fixture_gate.repeated_parity_runs == 3 and .unlike_fixture_gate.distinct_programs == 10 and .unlike_fixture_gate.distinct_families == 10 and .gates.exact_residual_census_inventoried and .gates.one_general_interface_owner and .gates.existing_program_definition_inputs_proved and .gates.ast_free_records and .gates.deterministic_encoding and .gates.composite_and_union_conformance and .gates.default_and_override_dispatch and .gates.generic_substitution and .gates.exact_self_reboxing and .gates.interface_storage and .gates.identity_preserved and .gates.enumerated_roots and .gates.cleanup_proved and .gates.dynamic_preflight_proved and .gates.zero_ordinary_crossings and .gates.ten_program_ten_family_parity_repeated and .gates.full_fixture_parity_batched and .gates.production_selection_unchanged and (.gates.execution_code_retained | not) and (.production_selection_changed | not) and (.live_route_retained | not) and .required_next_lane == "M5UI-live-general-interface-upcast-program-image-implementation"' v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5uf-general-interface-upcast-feasibility-authorized.json >/dev/null

# Check the retained M5UI live general interface-upcast program-image tranche.
# This intentionally does not depend on historical reports whose admission
# counts and semantic ABI identities predate the live implementation.
bench-semantic-runtime-m5ui-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run 'TestSemanticExecutor(GeneralInterfaceUpcastsPreserveParityAndCleanup|RejectsUnfrozenInterfaceUpcastBeforeEvaluation)|TestProgramInterfaceUpcast(RecordsAreDeterministicAndValid|ValidatorRejectsIncompleteDictionaries)' -count=3 -timeout 60s
    if rg -n -g '!**/*_test.go' '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -project-root ../../.. -out ../../docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ui-live-general-interface-upcast-retained-representative.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ui-live-general-interface-upcast-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(10_01_interface_defaults_composites|10_03_interface_type_dynamic_dispatch|10_04_interface_dispatch_defaults_generics|10_06_interface_generic_param_dispatch|10_07_interface_default_chain|10_08_interface_default_override|10_12_interface_union_target_dispatch|10_15_interface_default_generic_method|10_16_interface_value_storage|10_18_recursive_self_static_safety)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^(TestStdlibResultAcceptsImportedErrorImplementation|TestStdlibRaiseUsesImportedErrorMessage|TestStdlibChannelMutexPreludeSmoke|TestStdlibChannelMutexModuleLoader|TestStringIteratorRunsAfterStdlibImport|TestArrayHelpersRequireStdlib|TestStringHelpersRequireStdlib|TestStdlibLinkedListEnumerableMethodsExecuteInBothModes|TestStdlibLinkedListSatisfiesBaseIterableInterfaceInBothModes|TestStdlibLinkedListConcreteForLoopStillExecutesInBothModes)$' -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/typechecker -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./cmd/able -run 'TestSemanticBytecode(SelectsBeforeProgramEvaluation|TypechecksBeforeSelection)' -count=1 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ui-live-general-interface-upcast-retained.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ui-live-general-interface-upcast-retained-representative.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ui-live-general-interface-upcast-retained-corpus.json >/dev/null
    jq -e '.decision == "retain-live-general-interface-upcast-program-image" and .image.format_version == 7 and .image.semantic_version == 7 and .image.program_format_version == 7 and .image.section_count == 9 and .image.opcode_count == 52 and .starting_gap.reachable_interface_upcast_rejections == 10 and .governing_execution_gate.repeated_runs == 3 and .governing_execution_gate.distinct_programs == 10 and .governing_execution_gate.distinct_families == 10 and .governing_execution_gate.exact_output and .governing_execution_gate.zero_ordinary_crossings and .governing_execution_gate.no_retained_roots_or_hosts and .representative_admission.after.flow_functions == 1666 and .representative_admission.after.preflight_functions == 4 and .corpus_admission.after.flow_functions == 29065 and .corpus_admission.after.preflight_functions == 192 and .corpus_admission.after.reachable_rejections == 100 and .corpus_admission.after.unreachable_rejections == 92 and .benchmark_admission.current_external_applications == 66 and .benchmark_admission.newly_admitted_applications == 0 and (.benchmark_admission.comparison_required | not) and .gates.general_interface_rule and .gates.frozen_conformance_and_dictionaries and .gates.native_primitive_and_array_carriers_preserved and .gates.no_named_nonprimitive_rule and .gates.ast_free_runtime_image and .gates.no_legacy_interpreter_or_conversion_veneer and .gates.broad_admission_improved and (.production_selection_changed | not) and .live_route_retained and .required_next_lane == "M5IF-general-iterator-literal-feasibility"' v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ui-live-general-interface-upcast-retained.json >/dev/null
    jq -e '([.programs[].flow_functions] | add) == 1666 and ([.programs[].preflight_functions] | add) == 4' v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ui-live-general-interface-upcast-retained-representative.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 29065 and .corpus.preflight_functions == 192 and .corpus.reachable_rejections == 100 and .corpus.unreachable_rejections == 92 and .qualified_candidate.owner == "ast-node-iteratorliteral" and (.qualified_candidate.programs | length) == 7 and (.qualified_candidate.families | length) == 6 and .qualified_candidate.reachable_occurrences == 7 and .required_next_lane == "M5IF-general-iterator-literal-feasibility"' v12/docs/perf-baselines/2026-08-04-bytecode-semanticruntime-m5ui-live-general-interface-upcast-retained-corpus.json >/dev/null

# Check the production-neutral M5IF general iterator-literal feasibility model.
bench-semantic-runtime-m5if-check: bench-semantic-runtime-m5ui-check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestIteratorLiteral' -count=3 -timeout 60s
    if rg -n '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime/iterator_literal_model_test.go v12/interpreters/go/internal/semanticruntime/iterator_literal_model_codec_test.go v12/interpreters/go/internal/semanticruntime/iterator_literal_inventory_test.go; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(06_01_compiler_iterator_literal|06_07_generator_yield_iterator_end|06_07_iterator_pipeline|06_12_18_stdlib_collections_array_range|07_07_bytecode_implicit_iterator|07_09_bytecode_iterator_yield|07_10_iterator_reentrancy)$' -count=3 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5if-general-iterator-literal-feasibility-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-general-iterator-literal-program-image-implementation" and .starting_gap.reachable_occurrences == 7 and .starting_gap.programs == 7 and .starting_gap.fixture_families == 6 and .starting_gap.category == "unsupported-ast-node" and .model.types == 2 and .model.constants == 8 and .model.instructions == 30 and .model.captures == 5 and .model.cleanups == 4 and .model.generators == 5 and .model.static_sites == 5 and .model.dynamic_sites == 1 and .model.deterministic_binary_round_trip and (.model.representation.named_type_discrimination | not) and (.model.representation.container_specific_record | not) and (.model.representation.ast_or_legacy_value_field | not) and (.model.representation.go_callback_or_goroutine_field | not) and .unlike_fixture_gate.repeated_parity_runs == 3 and .unlike_fixture_gate.distinct_programs == 7 and .unlike_fixture_gate.distinct_families == 6 and .gates.exact_residual_census_inventoried and .gates.one_general_iterator_owner and .gates.ast_free_numeric_records and .gates.deterministic_encoding and .gates.lazy_resume_and_sticky_end and .gates.nested_control_flow and .gates.native_primitive_and_array_carriers and .gates.shared_nominal_identity and .gates.reentrancy_proved and .gates.enumerated_roots and .gates.cleanup_proved and .gates.dynamic_preflight_proved and .gates.zero_ordinary_crossings and .gates.seven_program_six_family_parity_repeated and .gates.full_fixture_parity_batched and .gates.production_selection_unchanged and (.gates.execution_code_retained | not) and (.production_selection_changed | not) and (.live_route_retained | not) and .required_next_lane == "M5II-live-general-iterator-literal-program-image-implementation"' v12/docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5if-general-iterator-literal-feasibility-authorized.json >/dev/null

# Check the retained M5II live general iterator-literal program-image tranche.
# This is standalone because current ABI and admission identities supersede
# the historical M5IF/M5UI reports.
bench-semantic-runtime-m5ii-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestSemantic(ExecutorGeneralIteratorLiterals|ExecutorIteratorClose|ExecutorIteratorReentrancy|ProgramFreezesAllSeven|ProgramIteratorImage)' -count=3 -timeout 60s
    if rg -n -g '!**/*_test.go' '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -project-root ../../.. -out ../../docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained-representative.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/benchmarkadmission -project-root ../../.. -out ../../docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained-benchmark-admission.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(06_01_compiler_iterator_literal|06_07_generator_yield_iterator_end|06_07_iterator_pipeline|06_12_18_stdlib_collections_array_range|07_07_bytecode_implicit_iterator|07_09_bytecode_iterator_yield|07_10_iterator_reentrancy)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^(TestStdlibResultAcceptsImportedErrorImplementation|TestStdlibRaiseUsesImportedErrorMessage|TestStdlibChannelMutexPreludeSmoke|TestStdlibChannelMutexModuleLoader|TestStringIteratorRunsAfterStdlibImport|TestArrayHelpersRequireStdlib|TestStringHelpersRequireStdlib|TestStdlibLinkedListEnumerableMethodsExecuteInBothModes|TestStdlibLinkedListSatisfiesBaseIterableInterfaceInBothModes|TestStdlibLinkedListConcreteForLoopStillExecutesInBothModes)$' -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/typechecker -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./cmd/able -run 'TestSemanticBytecode(SelectsBeforeProgramEvaluation|TypechecksBeforeSelection)' -count=1 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained-representative.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained-corpus.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained-benchmark-admission.json >/dev/null
    jq -e '.decision == "retain-live-general-iterator-literal-program-image" and .image.format_version == 8 and .image.semantic_version == 8 and .image.program_format_version == 8 and .image.section_count == 9 and .image.opcode_count == 55 and .starting_gap.reachable_iterator_literal_rejections == 7 and .governing_execution_gate.repeated_runs == 3 and .governing_execution_gate.frozen_programs == 7 and .governing_execution_gate.live_semantic_programs == 5 and .governing_execution_gate.deterministic_program_encoding and .governing_execution_gate.validator_rejects_callable_kind_mismatch and .governing_execution_gate.zero_ordinary_crossings and .representative_admission.after.flow_functions == 1669 and .representative_admission.after.preflight_functions == 1 and .corpus_admission.after.flow_functions == 29116 and .corpus_admission.after.preflight_functions == 141 and .corpus_admission.after.reachable_rejections == 87 and .corpus_admission.after.unreachable_rejections == 54 and .corpus_admission.remaining_iterator_literal_rejections == 0 and .benchmark_admission.current_external_applications == 66 and .benchmark_admission.newly_admitted_applications == 0 and (.benchmark_admission.comparison_required | not) and .gates.general_iterator_rule and .gates.native_primitive_and_array_carriers_preserved and .gates.no_named_nonprimitive_rule and .gates.no_legacy_interpreter_or_conversion_veneer and .gates.unsupported_cleanup_continuations_reject_before_execution and (.production_selection_changed | not) and .live_route_retained and .required_next_lane == "M5PF-general-placeholder-expression-feasibility"' v12/docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained.json >/dev/null
    jq -e '([.programs[].flow_functions] | add) == 1669 and ([.programs[].preflight_functions] | add) == 1' v12/docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained-representative.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 29116 and .corpus.preflight_functions == 141 and .corpus.reachable_rejections == 87 and .corpus.unreachable_rejections == 54 and ([.function_rejections[] | select(.general_owner == "ast-node-iteratorliteral")] | length) == 0 and .qualified_candidate.owner == "ast-node-placeholderexpression" and (.qualified_candidate.programs | length) == 6 and (.qualified_candidate.families | length) == 5 and .qualified_candidate.reachable_occurrences == 6 and .required_next_lane == "M5PF-general-placeholder-expression-feasibility"' v12/docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained-corpus.json >/dev/null
    jq -e '.decision == "no-new-benchmark-admission-no-ab-required" and .summary.current_external_applications == 66 and .summary.applications_with_source_iterator_literals == 0 and .summary.applications_with_iterator_records == 9 and .summary.already_admitted_with_only_unreachable_records == 4 and .summary.blocked_with_only_unreachable_records == 5 and .summary.blocked_with_reachable_records == 0 and .summary.newly_admitted_applications == 0' v12/docs/perf-baselines/2026-08-14-bytecode-semanticruntime-m5ii-live-general-iterator-literal-retained-benchmark-admission.json >/dev/null

# Check the production-neutral M5PF general placeholder-expression model.
# This is standalone because it changes no live image or admission state.
bench-semantic-runtime-m5pf-check:
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestPlaceholderExpression' -count=3 -timeout 60s
    if rg -n '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime/placeholder_expression_model_test.go v12/interpreters/go/internal/semanticruntime/placeholder_expression_model_codec_test.go v12/interpreters/go/internal/semanticruntime/placeholder_expression_inventory_test.go; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(02_lexical_comments_identifiers|06_01_compiler_pipe|06_01_compiler_placeholder_lambda|07_05_partial_application|07_06_shorthand_member_placeholder_lambdas|07_08_bytecode_placeholder_lambda)$' -count=3 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pf-general-placeholder-expression-feasibility-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-general-placeholder-expression-program-image-implementation" and .starting_gap.reachable_occurrences == 6 and .starting_gap.programs == 6 and .starting_gap.fixture_families == 5 and .starting_gap.category == "unsupported-ast-node" and .model.constants == 2 and .model.instructions == 47 and .model.captures == 4 and .model.static_sites == 8 and .model.dynamic_sites == 1 and .model.deterministic_binary_round_trip and (.model.representation.named_type_discrimination | not) and (.model.representation.container_specific_record | not) and (.model.representation.ast_or_legacy_value_field | not) and (.model.representation.go_callback_field | not) and (.model.representation.any_field | not) and .unlike_fixture_gate.repeated_parity_runs == 3 and .unlike_fixture_gate.distinct_programs == 6 and .unlike_fixture_gate.distinct_families == 5 and .gates.exact_residual_census_inventoried and .gates.one_general_placeholder_owner and .gates.ast_free_numeric_records and .gates.deterministic_encoding and .gates.general_hole_and_arity_rule and .gates.call_member_pipe_and_partial_application_coverage and .gates.capture_identity_preserved and .gates.single_evaluation_proved and .gates.left_to_right_evaluation_proved and .gates.nested_lambda_scope_proved and .gates.enumerated_roots and .gates.cleanup_proved and .gates.dynamic_preflight_proved and .gates.zero_ordinary_crossings and .gates.six_program_five_family_parity_repeated and .gates.full_fixture_parity_batched and .gates.production_selection_unchanged and (.gates.execution_code_retained | not) and (.production_selection_changed | not) and (.live_route_retained | not) and .required_next_lane == "M5PI-live-general-placeholder-expression-program-image-implementation"' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pf-general-placeholder-expression-feasibility-authorized.json >/dev/null

# Check the retained M5PI live general placeholder-expression tranche.
# This is standalone because version-9 images supersede historical reports.
bench-semantic-runtime-m5pi-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^Test(SemanticExecutorGeneralPlaceholderFixturesPreserveParityAndCleanup|SemanticProgramFreezesAllFivePlaceholderPrograms|PlaceholderRecoveryPreservesAdjacentPreflightRejection|PlaceholderCallableImageIsDeterministicAndRejectsZeroArity)$' -count=3 -timeout 60s
    if rg -n -g '!**/*_test.go' '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -project-root ../../.. -out ../../docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained-representative.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/benchmarkadmission -project-root ../../.. -out ../../docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained-benchmark-admission.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(02_lexical_comments_identifiers|06_01_compiler_pipe|06_01_compiler_placeholder_lambda|07_05_partial_application|07_06_shorthand_member_placeholder_lambdas|07_08_bytecode_placeholder_lambda)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^(TestStdlibResultAcceptsImportedErrorImplementation|TestStdlibRaiseUsesImportedErrorMessage|TestStdlibChannelMutexPreludeSmoke|TestStdlibChannelMutexModuleLoader|TestStringIteratorRunsAfterStdlibImport|TestArrayHelpersRequireStdlib|TestStringHelpersRequireStdlib|TestStdlibLinkedListEnumerableMethodsExecuteInBothModes|TestStdlibLinkedListSatisfiesBaseIterableInterfaceInBothModes|TestStdlibLinkedListConcreteForLoopStillExecutesInBothModes)$' -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/typechecker -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./cmd/able -run 'TestSemanticBytecode(SelectsBeforeProgramEvaluation|TypechecksBeforeSelection)' -count=1 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained-representative.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained-corpus.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained-benchmark-admission.json >/dev/null
    jq -e '.decision == "retain-live-general-placeholder-expression-program-image" and .image.format_version == 9 and .image.semantic_version == 9 and .image.program_format_version == 9 and .image.section_count == 9 and .image.opcode_count == 55 and (.image.new_opcodes | length) == 0 and .starting_gap.reachable_placeholder_expression_rejections == 6 and .governing_execution_gate.repeated_runs == 3 and .governing_execution_gate.frozen_programs == 5 and .governing_execution_gate.frozen_placeholder_callables == 14 and .governing_execution_gate.live_semantic_programs == 2 and .governing_execution_gate.deterministic_program_encoding and .governing_execution_gate.validator_rejects_zero_arity_placeholder_callable and .governing_execution_gate.zero_ordinary_crossings and .representative_admission.after.flow_functions == 1669 and .representative_admission.after.preflight_functions == 1 and .corpus_admission.after.flow_functions == 29121 and .corpus_admission.after.preflight_functions == 136 and .corpus_admission.after.reachable_rejections == 85 and .corpus_admission.after.unreachable_rejections == 51 and .corpus_admission.remaining_placeholder_expression_rejections == 0 and .benchmark_admission.current_external_applications == 66 and .benchmark_admission.source_placeholder_expressions == 0 and .benchmark_admission.newly_admitted_applications == 0 and (.benchmark_admission.comparison_required | not) and .gates.general_placeholder_rule and .gates.native_primitive_and_array_carriers_preserved and .gates.no_named_nonprimitive_rule and .gates.no_legacy_interpreter_or_conversion_veneer and (.production_selection_changed | not) and .live_route_retained and .required_next_lane == "M5CF-general-ast-node-implicitmemberexpression-feasibility"' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained.json >/dev/null
    jq -e '([.programs[].flow_functions] | add) == 1669 and ([.programs[].preflight_functions] | add) == 1' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained-representative.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 29121 and .corpus.preflight_functions == 136 and .corpus.reachable_rejections == 85 and .corpus.unreachable_rejections == 51 and .corpus.required_unresolved_call_features == 93 and ([.function_rejections[] | select(.general_owner == "ast-node-placeholderexpression")] | length) == 0 and .qualified_candidate.owner == "ast-node-implicitmemberexpression" and (.qualified_candidate.programs | length) == 6 and (.qualified_candidate.families | length) == 5 and .qualified_candidate.reachable_occurrences == 9 and .required_next_lane == "M5CF-general-ast-node-implicitmemberexpression-feasibility"' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained-corpus.json >/dev/null
    jq -e '.decision == "no-new-benchmark-admission-no-ab-required" and .summary.current_external_applications == 66 and .summary.newly_admitted_applications == 0' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5pi-live-general-placeholder-expression-retained-benchmark-admission.json >/dev/null
    test $(wc -l < v12/interpreters/go/internal/semanticabi/programlower/program_merge.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticabi/flow/expressions.go) -lt 1000

# Check the production-neutral M5CF general implicit-member model.
# The suffix distinguishes this lane from the earlier general-index M5CF.
bench-semantic-runtime-m5cf-implicit-member-check:
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestImplicitMember' -count=3 -timeout 60s
    if rg -n '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime/implicit_member_model_test.go v12/interpreters/go/internal/semanticruntime/implicit_member_model_codec_test.go v12/interpreters/go/internal/semanticruntime/implicit_member_inventory_test.go; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(06_01_compiler_method_call|06_01_compiler_pipe|07_04_trailing_lambda_method_syntax|07_05_partial_application|07_06_shorthand_member_placeholder_lambdas|07_07_bytecode_implicit_iterator)$' -count=3 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5cf-general-implicit-member-expression-feasibility-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-general-implicit-member-expression-program-image-implementation" and .starting_gap.reachable_occurrences == 9 and .starting_gap.programs == 6 and .starting_gap.fixture_families == 5 and .starting_gap.category == "unsupported-ast-node" and .model.members == 6 and .model.instructions == 35 and .model.functions == 9 and .model.static_sites == 9 and .model.dynamic_sites == 1 and .model.numeric_nominal_receiver_types == 3 and .model.receiver_sources == 2 and .model.deterministic_binary_round_trip and (.model.representation.named_type_discrimination | not) and (.model.representation.container_specific_record | not) and (.model.representation.ast_or_legacy_value_field | not) and (.model.representation.go_callback_field | not) and (.model.representation.any_field | not) and .unlike_fixture_gate.repeated_parity_runs == 3 and .unlike_fixture_gate.distinct_programs == 6 and .unlike_fixture_gate.distinct_families == 5 and .gates.exact_residual_census_inventoried and .gates.one_general_implicit_member_owner and .gates.ast_free_numeric_records and .gates.deterministic_encoding and .gates.first_parameter_and_pipe_receiver_sources and .gates.ordinary_nominal_member_resolution and .gates.read_write_method_and_iterator_contexts and .gates.single_receiver_evaluation_proved and .gates.assignment_order_and_identity_proved and .gates.capture_identity_preserved and .gates.enumerated_roots and .gates.cleanup_proved and .gates.dynamic_preflight_proved and .gates.zero_ordinary_crossings and .gates.six_program_five_family_parity_repeated and .gates.full_fixture_parity_batched and .gates.production_selection_unchanged and (.gates.execution_code_retained | not) and (.production_selection_changed | not) and (.live_route_retained | not) and .required_next_lane == "M5CI-live-general-implicit-member-expression-program-image-implementation"' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5cf-general-implicit-member-expression-feasibility-authorized.json >/dev/null

# Check the retained live general implicit-member tranche.
bench-semantic-runtime-m5ci-implicit-member-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^Test(SemanticExecutorGeneralImplicitMemberFixturesPreserveParityAndCleanup|ImplicitMemberProgramIsDeterministicAndRejectsMissingReceiver)$' -count=1 -timeout 60s
    if rg -n -g '!**/*_test.go' '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -project-root ../../.. -out ../../docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained-representative.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/benchmarkadmission -project-root ../../.. -out ../../docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained-benchmark-admission.json -check
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/typechecker -count=1 -timeout 60s
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained.json >/dev/null
    jq -e '.decision == "retain-live-general-implicit-member-expression-program-image" and .image.format_version == 9 and .image.semantic_version == 9 and .image.program_format_version == 9 and .image.opcode_count == 55 and (.image.version_change_required | not) and (.image.new_opcodes | length) == 0 and .starting_gap.reachable_implicit_member_expression_rejections == 9 and .governing_execution_gate.repeated_runs_per_program == 3 and .governing_execution_gate.programs == 6 and .governing_execution_gate.fixture_families == 5 and .governing_execution_gate.deterministic_program_encoding and .governing_execution_gate.validator_rejects_missing_member_receiver and .governing_execution_gate.zero_ordinary_crossings and .representative_admission.after.flow_functions == 1669 and .representative_admission.after.preflight_functions == 1 and .corpus_admission.after.flow_functions == 29133 and .corpus_admission.after.preflight_functions == 124 and .corpus_admission.after.reachable_rejections == 76 and .corpus_admission.after.unreachable_rejections == 48 and .corpus_admission.remaining_implicit_member_expression_rejections == 0 and .corpus_admission.remaining_unresolved_pipeline_callable_rejections == 0 and .benchmark_admission.current_external_applications == 66 and .benchmark_admission.newly_admitted_applications == 0 and (.benchmark_admission.comparison_required | not) and .gates.general_implicit_receiver_rule and .gates.native_primitive_and_array_carriers_preserved and .gates.no_named_nonprimitive_rule and .gates.no_legacy_interpreter_or_conversion_veneer and (.production_selection_changed | not) and .live_route_retained and .required_next_lane == "M5CF-general-ast-node-rangeexpression-feasibility"' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained.json >/dev/null
    jq -e '([.programs[].flow_functions] | add) == 1669 and ([.programs[].preflight_functions] | add) == 1' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained-representative.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 29133 and .corpus.preflight_functions == 124 and .corpus.reachable_rejections == 76 and .corpus.unreachable_rejections == 48 and .corpus.required_unresolved_call_features == 88 and ([.function_rejections[] | select(.general_owner == "ast-node-implicitmemberexpression")] | length) == 0 and .qualified_candidate.owner == "ast-node-rangeexpression" and (.qualified_candidate.programs | length) == 6 and (.qualified_candidate.families | length) == 5 and .qualified_candidate.reachable_occurrences == 6 and .required_next_lane == "M5CF-general-ast-node-rangeexpression-feasibility"' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained-corpus.json >/dev/null
    jq -e '.decision == "no-new-benchmark-admission-no-ab-required" and .summary.current_external_applications == 66 and .summary.newly_admitted_applications == 0' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained-benchmark-admission.json >/dev/null
    test $(wc -l < v12/interpreters/go/internal/semanticabi/programlower/program_merge.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticabi/flow/expressions.go) -lt 1000

# Check the production-neutral M5CF general range-expression model.
bench-semantic-runtime-m5cf-range-check:
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestRange' -count=3 -timeout 60s
    if rg -n '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime/range_expression_model_test.go v12/interpreters/go/internal/semanticruntime/range_expression_model_codec_test.go; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(06_01_compiler_for_loop|06_02_bytecode_unary_range_cast|08_01_control_flow_fizzbuzz|08_02_numeric_sum_loop|08_02_range_inclusive_exclusive|11_00_errors_match_loop_combo)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained-corpus.json -check
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5cf-general-range-expression-feasibility-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-general-range-expression-program-image-implementation" and .starting_gap.reachable_rejection_rows == 6 and .starting_gap.source_range_sites == 10 and .starting_gap.programs == 6 and .starting_gap.fixture_families == 5 and .source_inventory.inclusive_sites == 8 and .source_inventory.exclusive_sites == 2 and .source_inventory.descending_sites == 2 and .source_inventory.stored_range_value_sites == 1 and .model.endpoint_expression_records == 6 and .model.range_protocol_records == 1 and .model.static_sites == 10 and .model.dynamic_sites == 1 and .model.integer_formats_representable == 13 and .model.deterministic_binary_round_trip and .model.representation.numeric_fields_only and (.model.representation.ast_or_legacy_value_field | not) and (.model.representation.go_callback_field | not) and (.model.representation.any_field | not) and (.model.representation.named_range_factory_rule | not) and (.model.representation.named_kernel_range_rule | not) and .unlike_fixture_gate.repeated_model_runs == 3 and .unlike_fixture_gate.repeated_parity_runs == 3 and .gates.range_protocol_dispatch_preserved and .gates.start_before_end_single_evaluation_proved and .gates.integer_limit_termination_without_wrap_proved and .gates.wide_integer_root_tracing_proved and .gates.dynamic_preflight_proved and .gates.zero_ordinary_crossings and .gates.full_fixture_parity_batched and (.gates.execution_code_retained | not) and (.production_selection_changed | not) and (.live_route_retained | not) and .required_next_lane == "M5RI-live-general-range-expression-program-image-implementation"' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5cf-general-range-expression-feasibility-authorized.json >/dev/null
    jq -e '.corpus.flow_functions == 29133 and .corpus.preflight_functions == 124 and .corpus.reachable_rejections == 76 and .corpus.unreachable_rejections == 48 and .qualified_candidate.owner == "ast-node-rangeexpression" and .qualified_candidate.reachable_occurrences == 6' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained-corpus.json >/dev/null
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/range_expression_model_test.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/range_expression_model_codec_test.go) -lt 1000

# Check the retained M5RI live general integer range-expression tranche.
bench-semantic-runtime-m5ri-range-check:
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^(TestSemanticExecutorGeneralRangeFixturesPreserveParityAndCleanup|TestSemanticExecutorRejectsDynamicRangeBeforeEvaluation|TestSemanticExecutorLowersRangeInProgramInitializer|TestRangeProgramIsDeterministicAndRejectsConflictingMode|TestLiveFloatIntegerCastTruncatesAndRangeChecks|TestLiveRaiseWrapsPrimitiveMessageAsError|TestLiveStringEqualityUsesContents|TestLiveRangeMaterializationStopsAtIntegerLimitsWithoutWrapping|TestLiveWideRangeMaterializationStopsBeforeOverflow)$' -count=3 -timeout 60s
    if rg -n -g '!**/*_test.go' '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -project-root ../../.. -out ../../docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-representative.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/benchmarkadmission -project-root ../../.. -out ../../docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-benchmark-admission.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(06_01_compiler_for_loop|06_02_bytecode_unary_range_cast|08_01_control_flow_fizzbuzz|08_02_numeric_sum_loop|08_02_range_inclusive_exclusive|11_00_errors_match_loop_combo)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/typechecker -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./cmd/able -run 'TestSemanticBytecode(SelectsBeforeProgramEvaluation|TypechecksBeforeSelection)' -count=1 -timeout 60s
    TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB ./run_stdlib_tests.sh
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-representative.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-corpus.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-benchmark-admission.json >/dev/null
    jq -e '.decision == "retain-live-general-range-expression-program-image" and .image.format_version == 10 and .image.semantic_version == 10 and .image.program_format_version == 10 and .image.opcode_count == 55 and .image.version_change_required and (.image.new_opcodes | length) == 0 and .starting_gap.reachable_range_expression_rejections == 6 and .starting_gap.source_range_sites == 10 and .governing_execution_gate.repeated_runs_per_program == 3 and .governing_execution_gate.programs == 6 and .governing_execution_gate.fixture_families == 5 and .governing_execution_gate.deterministic_program_encoding and .governing_execution_gate.validator_rejects_conflicting_range_modes and .governing_execution_gate.program_initializer_range and .governing_execution_gate.signed_unsigned_and_128_bit_limit_termination and .governing_execution_gate.dynamic_prestart_rejection and .governing_execution_gate.zero_ordinary_crossings and .representative_admission.after.flow_functions == 1670 and .representative_admission.after.preflight_functions == 0 and .corpus_admission.after.flow_functions == 29139 and .corpus_admission.after.preflight_functions == 118 and .corpus_admission.after.reachable_rejections == 70 and .corpus_admission.after.unreachable_rejections == 48 and .corpus_admission.remaining_range_expression_rejections == 0 and .benchmark_admission.current_external_applications == 66 and .benchmark_admission.direct_application_sources_with_range_syntax == 0 and .benchmark_admission.newly_admitted_applications == 0 and (.benchmark_admission.comparison_required | not) and .gates.general_integer_range_rule and .gates.range_protocol_not_bypassed and .gates.native_primitive_and_array_carriers_preserved and .gates.no_named_nonprimitive_rule and .gates.no_legacy_interpreter_or_conversion_veneer and (.production_selection_changed | not) and .live_route_retained and .required_next_lane == "M5CF-general-ast-node-whereclauseconstraint-feasibility"' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained.json >/dev/null
    jq -e '([.programs[].flow_functions] | add) == 1670 and ([.programs[].preflight_functions] | add) == 0' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-representative.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 29139 and .corpus.preflight_functions == 118 and .corpus.reachable_rejections == 70 and .corpus.unreachable_rejections == 48 and .corpus.required_unresolved_call_features == 88 and ([.function_rejections[] | select(.general_owner == "ast-node-rangeexpression")] | length) == 0 and .qualified_candidate.owner == "ast-node-whereclauseconstraint" and (.qualified_candidate.programs | length) == 5 and (.qualified_candidate.families | length) == 4 and .qualified_candidate.reachable_occurrences == 12 and .required_next_lane == "M5CF-general-ast-node-whereclauseconstraint-feasibility"' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-corpus.json >/dev/null
    jq -e '.decision == "no-new-benchmark-admission-no-ab-required" and .summary.current_external_applications == 66 and .summary.newly_admitted_applications == 0' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-benchmark-admission.json >/dev/null
    cmp -s v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ci-live-general-implicit-member-expression-retained-benchmark-admission.json v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-benchmark-admission.json
    test $(wc -l < v12/interpreters/go/internal/semanticabi/programlower/program_merge.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticabi/flow/expressions.go) -lt 1000
    test $(wc -l < v12/interpreters/go/pkg/typechecker/program_checker.go) -lt 1000

# Check the production-neutral M5CF general where-clause metadata model.
bench-semantic-runtime-m5cf-where-clause-check:
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestWhereClause' -count=3 -timeout 60s
    if rg -n '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime/where_clause_constraint_model_test.go v12/interpreters/go/internal/semanticruntime/where_clause_constraint_model_codec_test.go; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(04_01_type_inference_constraints|06_12_12_stdlib_collections_persistent_map_set|06_12_15_stdlib_collections_hash_map_set|07_02_01_verbose_anonymous_fn|14_02_hash_eq_primitives)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/typechecker -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./cmd/able -run 'TestSemanticBytecode(SelectsBeforeProgramEvaluation|TypechecksBeforeSelection)' -count=1 -timeout 60s
    TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB ./run_stdlib_tests.sh
    python3 -m json.tool v12/docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5cf-general-where-clause-constraint-feasibility-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-general-where-clause-constraint-program-image-implementation" and .starting_gap.reachable_rejection_rows == 12 and .starting_gap.source_where_clause_subjects == 18 and .starting_gap.source_interface_obligations == 27 and .starting_gap.programs == 5 and .starting_gap.fixture_families == 4 and .source_inventory.ordinary_generic_functions == 2 and .source_inventory.imported_stdlib_generic_functions == 9 and .source_inventory.verbose_generic_anonymous_functions == 1 and .source_inventory.functions_with_multiple_type_parameters == 6 and .source_inventory.functions_with_more_obligations_than_type_parameters == 5 and .model.encoding_magic == "AWC1" and .model.encoded_bytes == 3568 and .model.functions == 12 and .model.type_parameters == 18 and .model.constraints == 27 and .model.static_sites == 28 and .model.dynamic_sites == 1 and .model.substitutions == 40 and .model.witnesses == 58 and .model.deterministic_binary_round_trip and .model.representation.numeric_fields_only and (.model.representation.ast_or_legacy_value_field | not) and (.model.representation.go_callback_field | not) and (.model.representation.any_field | not) and (.model.representation.named_container_or_nonprimitive_nominal_rule | not) and .execution_proof.static_site_executions == 28 and .execution_proof.witness_dispatches == 58 and .execution_proof.constraint_ast_evaluations == 0 and .execution_proof.ordinary_crossings == 0 and .execution_proof.dynamic_site_rejected_before_dispatch and .unlike_fixture_gate.repeated_model_runs == 3 and .unlike_fixture_gate.repeated_parity_runs == 3 and .corpus_admission.flow_functions == 29139 and .corpus_admission.preflight_functions == 118 and .corpus_admission.reachable_rejections == 70 and .corpus_admission.unreachable_rejections == 48 and .benchmark_admission.current_external_applications == 66 and .benchmark_admission.newly_admitted_applications == 0 and (.benchmark_admission.comparison_required | not) and .gates.checked_obligations_not_executable_ast and .gates.exact_substitution_per_type_parameter and .gates.exact_witness_per_constraint and .gates.unique_implementation_pair and .gates.exact_method_target and .gates.zero_ordinary_crossings and .gates.full_fixture_parity_batched and (.gates.execution_code_retained | not) and (.production_selection_changed | not) and (.live_route_retained | not) and .required_next_lane == "M5WI-live-general-where-clause-constraint-program-image-implementation"' v12/docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5cf-general-where-clause-constraint-feasibility-authorized.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 29139 and .corpus.preflight_functions == 118 and .corpus.reachable_rejections == 70 and .corpus.unreachable_rejections == 48 and .qualified_candidate.owner == "ast-node-whereclauseconstraint" and .qualified_candidate.reachable_occurrences == 12' v12/docs/perf-baselines/2026-08-15-bytecode-semanticruntime-m5ri-live-general-range-expression-retained-corpus.json >/dev/null
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/where_clause_constraint_model_test.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/where_clause_constraint_model_codec_test.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/where_clause_constraint_inventory_test.go) -lt 1000

# Check the live M5WI general where-clause program-image route.
bench-semantic-runtime-m5wi-where-clause-check:
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver ./pkg/typechecker -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(04_01_type_inference_constraints|06_12_12_stdlib_collections_persistent_map_set|06_12_15_stdlib_collections_hash_map_set|07_02_01_verbose_anonymous_fn|14_02_hash_eq_primitives)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -scope representative -project-root ../../.. -out ../../docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5wi-live-general-where-clause-constraint-retained-representative.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5wi-live-general-where-clause-constraint-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/benchmarkadmission -project-root ../../.. -out ../../docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5wi-live-general-where-clause-constraint-retained-benchmark-admission.json -check
    TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB ./run_stdlib_tests.sh
    jq -e '.decision == "retain-live-general-where-clause-constraint-program-image" and .image.program_format_version == 11 and .image.opcode_count == 55 and .starting_gap.reachable_rejection_rows == 12 and .corpus_admission.after.flow_functions == 29170 and .corpus_admission.after.preflight_functions == 87 and .corpus_admission.after.reachable_rejections == 60 and .corpus_admission.after.unreachable_rejections == 27 and .corpus_admission.remaining_where_clause_constraint_rejections == 0 and .benchmark_admission.newly_admitted_applications == 0 and .gates.general_where_clause_metadata_rule and .gates.native_primitive_carriers_preserved and .gates.no_named_nonprimitive_rule and .live_route_retained and .required_next_lane == "M5AF-general-array-pattern-assignment-target-feasibility"' v12/docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5wi-live-general-where-clause-constraint-retained.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 29170 and .corpus.preflight_functions == 87 and .corpus.reachable_rejections == 60 and .corpus.unreachable_rejections == 27 and ([.function_rejections[] | select(.general_owner == "ast-node-whereclauseconstraint")] | length) == 0 and .qualified_candidate.owner == "unsupported-assignment-target-unsupported-assignment-target-ast-arraypattern" and .qualified_candidate.reachable_occurrences == 5' v12/docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5wi-live-general-where-clause-constraint-retained-corpus.json >/dev/null
    test $(wc -l < v12/interpreters/go/internal/semanticabi/programlower/program_merge.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticabi/programlower/interface_upcasts.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/executor_interfaces.go) -lt 1000

# Check the production-neutral M5AF general array-pattern assignment model.
bench-semantic-runtime-m5af-array-assignment-check:
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestArrayAssignment' -count=3 -timeout 60s
    if rg -n '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime/array_assignment_model_test.go v12/interpreters/go/internal/semanticruntime/array_assignment_model_codec_test.go v12/interpreters/go/internal/semanticruntime/array_assignment_inventory_test.go; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(05_02_array_nested_patterns|05_02_identifier_wildcard_typed_patterns|05_03_assignment_evaluation_order|06_01_compiler_assignment_pattern_errors|06_01_compiler_assignment_pattern_rest_mismatch)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5wi-live-general-where-clause-constraint-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/benchmarkadmission -project-root ../../.. -out ../../docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5wi-live-general-where-clause-constraint-retained-benchmark-admission.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/typechecker -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./cmd/able -run 'TestSemanticBytecode(SelectsBeforeProgramEvaluation|TypechecksBeforeSelection)' -count=1 -timeout 60s
    TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB ./run_stdlib_tests.sh
    python3 -m json.tool v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5af-general-array-pattern-assignment-feasibility-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-general-array-pattern-assignment-program-image-implementation" and .starting_gap.reachable_rejection_rows == 5 and .starting_gap.source_array_assignment_sites == 7 and .starting_gap.programs == 5 and .starting_gap.fixture_families == 3 and .source_inventory.declaration_sites == 6 and .source_inventory.reassignment_sites == 1 and .source_inventory.exact_arity_sites == 4 and .source_inventory.rest_sites == 3 and .source_inventory.nested_nominal_sites == 1 and .source_inventory.wildcard_sites == 1 and .source_inventory.mismatch_sites == 2 and .model.encoding_magic == "AAP1" and .model.encoded_bytes == 3236 and .model.patterns == 30 and .model.pattern_edges == 20 and .model.binding_records == 19 and .model.rhs_expressions == 8 and .model.static_sites == 8 and .model.dynamic_sites == 1 and .model.deterministic_binary_round_trip and .model.representation.numeric_fields_only and .model.representation.reuses_shared_pattern_records and (.model.representation.ast_or_legacy_value_field | not) and (.model.representation.go_callback_field | not) and (.model.representation.any_field | not) and (.model.representation.named_container_or_nonprimitive_nominal_rule | not) and .execution_proof.rhs_executions == 8 and .execution_proof.rhs_events_left_to_right and .execution_proof.rhs_single_evaluation and .execution_proof.pattern_visits == 27 and .execution_proof.committed_writes == 13 and .execution_proof.mismatch_error_results == 3 and .execution_proof.failed_binding_commits == 0 and .execution_proof.ordinary_crossings == 0 and .execution_proof.dynamic_site_rejected_before_rhs and .unlike_fixture_gate.repeated_model_runs == 3 and .unlike_fixture_gate.repeated_parity_runs == 3 and .corpus_admission.flow_functions == 29170 and .corpus_admission.preflight_functions == 87 and .corpus_admission.reachable_rejections == 60 and .corpus_admission.unreachable_rejections == 27 and .benchmark_admission.current_external_applications == 66 and .benchmark_admission.newly_admitted_applications == 0 and (.benchmark_admission.comparison_required | not) and .gates.reuses_compositional_match_pattern_records and .gates.rhs_first_single_evaluation and .gates.transactional_binding_commit and .gates.zero_ordinary_crossings and .gates.full_fixture_parity_batched and (.gates.execution_code_retained | not) and (.production_selection_changed | not) and (.live_route_retained | not) and .required_next_lane == "M5AI-live-general-array-pattern-assignment-program-image-implementation"' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5af-general-array-pattern-assignment-feasibility-authorized.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 29170 and .corpus.preflight_functions == 87 and .corpus.reachable_rejections == 60 and .corpus.unreachable_rejections == 27 and .qualified_candidate.owner == "unsupported-assignment-target-unsupported-assignment-target-ast-arraypattern" and .qualified_candidate.reachable_occurrences == 5' v12/docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5wi-live-general-where-clause-constraint-retained-corpus.json >/dev/null
    jq -e '.decision == "no-new-benchmark-admission-no-ab-required" and .summary.current_external_applications == 66 and .summary.newly_admitted_applications == 0' v12/docs/perf-baselines/2026-08-16-bytecode-semanticruntime-m5wi-live-general-where-clause-constraint-retained-benchmark-admission.json >/dev/null
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/array_assignment_model_test.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/array_assignment_model_codec_test.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/array_assignment_inventory_test.go) -lt 1000

# Check the live M5AI general array-pattern assignment program-image route.
bench-semantic-runtime-m5ai-array-assignment-check:
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver ./pkg/typechecker -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^(TestSemanticExecutorArray|TestArrayAssignment)' -count=3 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(05_02_array_nested_patterns|05_02_identifier_wildcard_typed_patterns|05_03_assignment_evaluation_order|06_01_compiler_assignment_pattern_errors|06_01_compiler_assignment_pattern_rest_mismatch)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./cmd/able -run 'TestSemanticBytecode(SelectsBeforeProgramEvaluation|TypechecksBeforeSelection)' -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -scope representative -project-root ../../.. -out ../../docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-representative.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/benchmarkadmission -project-root ../../.. -out ../../docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-benchmark-admission.json -check
    TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB ./run_stdlib_tests.sh
    python3 -m json.tool v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-representative.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-corpus.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-benchmark-admission.json >/dev/null
    jq -e '.decision == "retain-live-general-array-pattern-assignment-program-image" and .image.format_version == 11 and .image.semantic_version == 11 and .image.program_format_version == 12 and .image.opcode_count == 56 and .image.new_opcodes == ["PatternMismatch"] and .starting_gap.reachable_rejection_rows == 5 and .starting_gap.source_array_assignment_sites == 7 and .governing_execution_gate.parity_programs == 5 and .governing_execution_gate.repeated_parity_runs_per_program == 3 and (.governing_execution_gate.live_semantic_programs | length) == 4 and .governing_execution_gate.live_source_sites == 6 and .governing_execution_gate.repeated_live_runs_per_program == 3 and .governing_execution_gate.rhs_first_single_evaluation and .governing_execution_gate.failed_reassignment_preserves_existing_bindings and .governing_execution_gate.zero_ordinary_crossings and .corpus_admission.after.flow_functions == 29174 and .corpus_admission.after.preflight_functions == 83 and .corpus_admission.after.reachable_rejections == 56 and .corpus_admission.after.unreachable_rejections == 27 and .corpus_admission.remaining_array_assignment_rejections == 0 and .benchmark_admission.newly_admitted_applications == 0 and (.benchmark_admission.comparison_required | not) and .gates.general_array_pattern_assignment_rule and .gates.transactional_binding_commit and .gates.no_named_nonprimitive_rule and .live_route_retained and .required_next_lane == "M5CF-general-union-injection-assignability-feasibility"' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained.json >/dev/null
    jq -e '([.programs[].flow_functions] | add) == 1670 and ([.programs[].preflight_functions] | add) == 0' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-representative.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 29174 and .corpus.preflight_functions == 83 and .corpus.reachable_rejections == 56 and .corpus.unreachable_rejections == 27 and .corpus.required_unresolved_call_features == 88 and ([.function_rejections[] | select(.general_owner == "unsupported-assignment-target-unsupported-assignment-target-ast-arraypattern")] | length) == 0 and .qualified_candidate.owner == "union-injection-assignability" and (.qualified_candidate.programs | length) == 4 and (.qualified_candidate.families | length) == 3 and .qualified_candidate.reachable_occurrences == 4 and .required_next_lane == "M5CF-general-union-injection-assignability-feasibility"' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-corpus.json >/dev/null
    jq -e '.decision == "no-new-benchmark-admission-no-ab-required" and .summary.current_external_applications == 66 and .summary.newly_admitted_applications == 0' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-benchmark-admission.json >/dev/null
    test $(wc -l < v12/interpreters/go/internal/semanticabi/flow/assignment_patterns.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticabi/flow/expressions.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/executor_frame.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/executor_patterns.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticabi/pattern_validate.go) -lt 1000

# Check the production-neutral M5CF general union-injection model.
bench-semantic-runtime-m5cf-union-injection-check:
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^TestUnionInjection' -count=3 -timeout 60s
    if rg -n '"able/interpreter-go/pkg/(ast|runtime|interpreter|compiler)"' v12/interpreters/go/internal/semanticruntime/union_injection_model_test.go v12/interpreters/go/internal/semanticruntime/union_injection_model_codec_test.go v12/interpreters/go/internal/semanticruntime/union_injection_inventory_test.go; then exit 1; fi
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(04_06_01_union_payload_patterns|04_06_03_union_construction_result_option|05_02_identifier_wildcard_typed_patterns|06_12_12_stdlib_collections_persistent_map_set)$' -count=3 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/benchmarkadmission -project-root ../../.. -out ../../docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-benchmark-admission.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver ./pkg/typechecker -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./cmd/able -run 'TestSemanticBytecode(SelectsBeforeProgramEvaluation|TypechecksBeforeSelection)' -count=1 -timeout 60s
    TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB ./run_stdlib_tests.sh
    python3 -m json.tool v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5cf-general-union-injection-assignability-feasibility-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-general-union-injection-assignability-program-image-implementation" and .starting_gap.reachable_rejection_rows == 4 and .starting_gap.source_union_injection_sites == 14 and .starting_gap.programs == 4 and .starting_gap.fixture_families == 3 and .source_inventory.direct_member_sites == 5 and .source_inventory.generic_substitution_sites == 8 and .source_inventory.interface_mediated_sites == 1 and .source_inventory.primitive_payload_sites == 5 and .source_inventory.nominal_payload_sites == 9 and .model.encoding_magic == "AUI1" and .model.encoded_bytes == 1560 and .model.types == 28 and .model.union_definitions == 6 and .model.variants == 14 and .model.static_sites == 14 and .model.dynamic_sites == 1 and .model.deterministic_binary_round_trip and .model.representation.numeric_fields_only and .model.representation.canonical_type_identity and .model.representation.generic_substitution and .model.representation.interface_conformance and (.model.representation.variant_order_semantic | not) and (.model.representation.ast_or_legacy_value_field | not) and (.model.representation.go_callback_field | not) and (.model.representation.any_field | not) and (.model.representation.named_container_or_nonprimitive_nominal_rule | not) and .execution_proof.static_injections == 14 and .execution_proof.selected_unique_variants == 14 and .execution_proof.unchanged_semantic_cells == 14 and .execution_proof.injection_allocations == 0 and .execution_proof.ordinary_crossings == 0 and .execution_proof.dynamic_site_rejected_before_source_evaluation and .unlike_fixture_gate.repeated_model_runs == 3 and .unlike_fixture_gate.repeated_parity_runs == 3 and .corpus_admission.flow_functions == 29174 and .corpus_admission.preflight_functions == 83 and .corpus_admission.reachable_rejections == 56 and .corpus_admission.unreachable_rejections == 27 and .benchmark_admission.current_external_applications == 66 and .benchmark_admission.newly_admitted_applications == 0 and (.benchmark_admission.comparison_required | not) and .gates.one_general_union_injection_owner and .gates.identity_preserving_unboxed_injection and .gates.zero_ordinary_crossings and .gates.full_fixture_parity_batched and (.gates.execution_code_retained | not) and (.production_selection_changed | not) and (.live_route_retained | not) and .required_next_lane == "M5UAI-live-general-union-injection-assignability-program-image-implementation"' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5cf-general-union-injection-assignability-feasibility-authorized.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 29174 and .corpus.preflight_functions == 83 and .corpus.reachable_rejections == 56 and .corpus.unreachable_rejections == 27 and .qualified_candidate.owner == "union-injection-assignability" and .qualified_candidate.reachable_occurrences == 4' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-corpus.json >/dev/null
    jq -e '.decision == "no-new-benchmark-admission-no-ab-required" and .summary.current_external_applications == 66 and .summary.newly_admitted_applications == 0' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5ai-live-general-array-pattern-assignment-retained-benchmark-admission.json >/dev/null
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/union_injection_model_test.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/union_injection_model_codec_test.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/union_injection_inventory_test.go) -lt 1000

# Check the retained M5UAI live general union-injection route.
bench-semantic-runtime-m5uai-union-injection-check:
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go test ./internal/semanticabi ./internal/semanticabi/flow -run 'UnionInjection' -count=3 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go test ./internal/semanticruntime -run '^(TestSemanticExecutorGeneralUnionInjectionFixturesPreserveParityAndCleanup|TestPersistentMapGenericUnionInjectionFunctionIsFlowFrozen)$' -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity/(04_06_01_union_payload_patterns|04_06_03_union_construction_result_option|05_02_identifier_wildcard_typed_patterns|06_12_12_stdlib_collections_persistent_map_set)$' -count=3 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB go run ./internal/semanticruntime/cmd/ownershipgen -policy internal/semanticruntime/ownership_policy.json -out internal/semanticruntime/ownership_generated.go -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver ./pkg/typechecker -count=1 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB ./run_stdlib_tests.sh
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -scope representative -project-root ../../.. -out ../../docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5uai-live-general-union-injection-assignability-retained-representative.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out ../../docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5uai-live-general-union-injection-assignability-retained-corpus.json -check
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/benchmarkadmission -project-root ../../.. -out ../../docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5uai-live-general-union-injection-assignability-retained-benchmark-admission.json -check
    python3 -m json.tool v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5uai-live-general-union-injection-assignability-retained.json >/dev/null
    jq -e '.decision == "retain-live-general-union-injection-assignability-program-image" and .image.format_version == 12 and .image.semantic_version == 12 and .image.program_format_version == 13 and .image.opcode_count == 56 and (.image.new_opcodes | length) == 0 and .starting_gap.reachable_rejection_rows == 4 and .starting_gap.source_union_injection_sites == 14 and .governing_execution_gate.parity_programs == 4 and .governing_execution_gate.repeated_parity_runs_per_program == 3 and (.governing_execution_gate.live_semantic_programs | length) == 2 and .governing_execution_gate.repeated_live_runs_per_program == 3 and .governing_execution_gate.zero_ordinary_crossings and .corpus_admission.after.flow_functions == 29177 and .corpus_admission.after.preflight_functions == 80 and .corpus_admission.after.reachable_rejections == 53 and .corpus_admission.after.unreachable_rejections == 27 and .corpus_admission.removed_original_union_injection_rows == 4 and .benchmark_admission.newly_admitted_applications == 0 and (.benchmark_admission.comparison_required | not) and .gates.general_union_injection_rule and .gates.no_named_nonprimitive_rule and .live_route_retained and .required_next_lane == "bytecode-frontier-architecture-reconciliation"' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5uai-live-general-union-injection-assignability-retained.json >/dev/null
    jq -e '([.programs[].flow_functions] | add) == 1670 and ([.programs[].preflight_functions] | add) == 0' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5uai-live-general-union-injection-assignability-retained-representative.json >/dev/null
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.flow_functions == 29177 and .corpus.preflight_functions == 80 and .corpus.reachable_rejections == 53 and .corpus.unreachable_rejections == 27 and .corpus.required_unresolved_call_features == 88 and ([.function_rejections[] | select(.general_owner == "union-injection-assignability")] | length) == 0 and .qualified_candidate == null and .required_next_lane == "bytecode-frontier-architecture-reconciliation"' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5uai-live-general-union-injection-assignability-retained-corpus.json >/dev/null
    jq -e '.decision == "no-new-benchmark-admission-no-ab-required" and .summary.current_external_applications == 66 and .summary.newly_admitted_applications == 0' v12/docs/perf-baselines/2026-08-17-bytecode-semanticruntime-m5uai-live-general-union-injection-assignability-retained-benchmark-admission.json >/dev/null
    test $(wc -l < v12/interpreters/go/internal/semanticabi/programlower/program_merge.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticabi/flow/union_injections.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticabi/union_injection.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticruntime/executor_union_injection_test.go) -lt 1000

# Reproduce the frontier reconciliation that retains generic interface
# instantiations in program-image function identity.
bench-bytecode-frontier-generic-interface-identity-check:
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... -count=1 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/benchmarkadmission -project-root ../../.. -out /var/tmp/able-bytecode-frontier-generic-interface-admission.json
    jq -e '.summary.current_external_applications == 66 and .summary.successful_image_audits == 60 and .summary.applications_with_audit_errors == 6 and ([.applications[] | select(.preflight_admitted)] | length) == 12 and ([.applications[] | select(has("audit_error") and (.audit_error | contains("duplicate function \"AutomataDSL.seq\"")))] | length) == 6' /var/tmp/able-bytecode-frontier-generic-interface-admission.json >/dev/null
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=1GiB go run ./internal/semanticabi/cmd/rejectionreport -scope corpus -project-root ../../.. -out /var/tmp/able-bytecode-frontier-generic-interface-corpus.json
    jq -e '.corpus.inventoried_fixtures == 284 and .corpus.frozen_fixtures == 219 and .corpus.flow_functions == 33675 and .corpus.preflight_functions == 123 and .corpus.reachable_rejections == 65 and .corpus.unreachable_rejections == 58 and .qualified_candidate.owner == "primitive-contextual-move-assignability" and (.qualified_candidate.programs | length) == 4 and (.qualified_candidate.families | length) == 3 and .qualified_candidate.reachable_occurrences == 5' /var/tmp/able-bytecode-frontier-generic-interface-corpus.json >/dev/null
    python3 -m json.tool v12/docs/perf-baselines/2026-08-17-bytecode-frontier-architecture-reconciliation-generic-interface-identity-retained.json >/dev/null
    jq -e '.decision == "retain-general-generic-interface-instantiation-function-identity" and .external_admission_after.successful_image_audits == 60 and .external_admission_after.image_audit_failures == 6 and (.external_admission_after.newly_preflight_admitted | length) == 3 and .gates.material_in_three_unlike_external_applications and .gates.no_dispatch_or_execution_change and .gates.no_named_nonprimitive_rule and .required_next_lane == "bytecode-program-image-overload-identity-feasibility"' v12/docs/perf-baselines/2026-08-17-bytecode-frontier-architecture-reconciliation-generic-interface-identity-retained.json >/dev/null
    test $(wc -l < v12/interpreters/go/internal/semanticabi/programlower/types.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticabi/programlower/lower_test.go) -lt 1000
    rm -f /var/tmp/able-bytecode-frontier-generic-interface-admission.json /var/tmp/able-bytecode-frontier-generic-interface-corpus.json

# Check the production-neutral numeric callable-identity model and its exact
# six-application / 24-family overload inventory.
bench-bytecode-overload-identity-feasibility-check:
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/programlower -run '^TestOverloadIdentity' -count=3 -timeout 60s
    cd v12/interpreters/go && TMPDIR=/var/tmp GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./internal/semanticabi/... -count=1 -timeout 60s
    cd v12/interpreters/go && for index in $(seq 0 15); do TMPDIR=/var/tmp ABLE_EXEC_FIXTURE_BATCH_COUNT=16 ABLE_EXEC_FIXTURE_BATCH_INDEX=$index GOMAXPROCS=2 GOMEMLIMIT=2GiB go test ./pkg/interpreter -run '^TestExecFixtureParity$' -count=1 -timeout 60s || exit 1; done
    TMPDIR=/var/tmp GOMAXPROCS=1 GOMEMLIMIT=2GiB ./run_stdlib_tests.sh
    python3 -m json.tool v12/docs/perf-baselines/2026-08-17-bytecode-program-image-overload-identity-feasibility-authorized.json >/dev/null
    jq -e '.decision == "authorize-live-general-overload-aware-callable-identity" and .starting_gap.external_applications == 6 and .starting_gap.corpus_programs == 24 and .starting_gap.corpus_families == 24 and .model.encoding_magic == "OCI1" and .model.encoded_bytes == 712 and .model.callables == 6 and .model.exact_call_targets == 6 and .model.deterministic_binary_round_trip and .coverage.external_applications_modeled == 6 and .coverage.external_application_model_runs_each == 3 and .coverage.affected_corpus_programs_modeled == 24 and .coverage.affected_corpus_families_modeled == 24 and .gates.numeric_identity_not_display_string_identity and .gates.exact_typechecker_callable_selection_required and .gates.no_dispatch_or_execution_change_retained and .gates.no_named_nonprimitive_rule and (.retained.production_typechecker | not) and (.retained.production_program_image_or_lowerer | not) and .required_next_lane == "bytecode-program-image-overload-identity-live-implementation"' v12/docs/perf-baselines/2026-08-17-bytecode-program-image-overload-identity-feasibility-authorized.json >/dev/null
    test $(wc -l < v12/interpreters/go/internal/semanticabi/programlower/callable_identity_model_test.go) -lt 1000
    test $(wc -l < v12/interpreters/go/internal/semanticabi/programlower/callable_identity_inventory_test.go) -lt 1000


# Check or safely refresh the topologically ordered architecture evidence.
bench-architecture-evidence-chain-check:
    python3 ./v12/bench_architecture_evidence_chain_test.py
    ./v12/bench_architecture_evidence_chain --check

bench-architecture-evidence-chain-refresh:
    ./v12/bench_architecture_evidence_chain --refresh

# Compare the remaining cross-engine structural routes without running benchmarks.
bench-structural-strategy-check:
    python3 ./v12/bench_cross_engine_structural_strategy_test.py
    ./v12/bench_cross_engine_structural_strategy --check

# Check the foreign backend ownership/ABI decision without compiling native code.
bench-portable-vm-backend-adr-check:
    python3 ./v12/bench_portable_vm_backend_adr_test.py
    ./v12/bench_portable_vm_backend_adr --check

# Check the backend-neutral program/value/effect ABI feasibility decision.
bench-semantic-abi-feasibility-check:
    python3 ./v12/bench_shared_runtime_semantic_abi_test.py
    ./v12/bench_shared_runtime_semantic_abi --check

# Decide whether a shared semantic runtime has a bounded, adapter-free
# production ownership cut across three unlike hot-function families.
bench-shared-runtime-cutover-check:
    python3 ./v12/bench_shared_runtime_closed_region_cutover_test.py
    ./v12/bench_shared_runtime_closed_region_cutover --check

# Validate the non-executing shared semantic ABI cell, codec, manifests, and
# representative whole-function shadow images.
bench-semantic-abi-codec-check:
    cd v12/interpreters/go && go test ./internal/semanticabi/... -count=1 -timeout 60s
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check

# Check execution-complete but non-executing register/CFG shadow images for
# three unlike whole functions.
bench-semantic-abi-flow-check:
    cd v12/interpreters/go && go test ./internal/semanticabi/... -count=1 -timeout 60s
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/flowreport -project-root ../../.. -out ../../docs/perf-baselines/2026-07-22-semantic-abi-shadow-image-lowering.json -check

# Check the generated shared-value layouts and deterministic identity/lifetime
# model without changing or executing the production runtime.
bench-semantic-abi-heap-contract-check:
    cd v12/interpreters/go && go test ./internal/semanticabi/... -count=1 -timeout 60s
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/heapreport -out ../../docs/perf-baselines/2026-07-22-shared-value-heap-conformance-contract.json -check

# Check the reconciled test-only binding between current Go runtime graphs and
# the shared heap contract. This does not import it into production execution.
bench-semantic-abi-go-binding-check:
    cd v12/interpreters/go && go test ./internal/semanticabi/... -count=1 -timeout 60s
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/manifestgen -runtime pkg/runtime/values.go -out internal/semanticabi/manifest_generated.go -check
    cd v12/interpreters/go && go run ./internal/semanticabi/cmd/bindingreport -out ../../docs/perf-baselines/2026-07-22-shared-value-heap-contract-reconciliation.json -check

# Report closures whose evidence was invalidated; this never runs benchmarks.
bench-evidence-ledger *args:
    ./v12/bench_performance_evidence_ledger {{args}}

# Fast selector contract and checked-artifact integrity gate.
bench-evidence-ledger-check:
    python3 ./v12/bench_performance_evidence_ledger_test.py
    ./v12/bench_performance_evidence_ledger --check

# Check the repeated-process review that permits the current shared-runtime
# scope snapshot to replace the pre-contract-reconciliation closure baseline.
bench-runtime-contract-reconciliation-check:
    python3 ./v12/bench_runtime_contract_reconciliation_test.py
    ./v12/bench_runtime_contract_reconciliation --check

# Check the reviewed v12-spec scope rebase after the composite-interface
# Self-pattern contract became canonical.
bench-composite-interface-contract-reconciliation-check:
    python3 ./v12/bench_composite_interface_contract_reconciliation_test.py
    ./v12/bench_composite_interface_contract_reconciliation --check

# Check the repeated call/return cell pilot and prove its rejected live path
# remains fully reverted.
bench-shared-value-production-pilot-check:
    python3 ./v12/bench_shared_value_heap_production_pilot_test.py
    ./v12/bench_shared_value_heap_production_pilot --check

# Aggregate independent verifier-backed comparison runs; this reports spread only.
bench-variance-report *args:
    ./v12/bench_variance_report {{args}}

# Refresh the report-only guard-band classification from retained five-pair controls.
bench-threshold-controls *args:
    ./v12/bench_external_threshold_controls --write-current {{args}}

# Fast CI-safe integrity check; validates evidence classification but never runs timings.
bench-threshold-controls-check:
    ./v12/bench_external_threshold_controls --check
