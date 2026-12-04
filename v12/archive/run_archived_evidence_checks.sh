#!/usr/bin/env bash
# Historical performance-evidence checks. NOT MAINTAINED.
#
# These checks audit the compiled-vs-bytecode performance program that ran
# until the legacy Go compiler was archived (v12/archive/go-compiler) and
# performance work moved to the Graal backend (v12/benchmarks/run.py). They
# validate checked-in measurements, scorecards and architecture decision
# records under v12/docs/perf-baselines and v12/bench-*.json. Most of them
# can only be refreshed by re-running benchmarks through the archived
# compiler, or they pin SHA-256 fingerprints of the spec and Go sources that
# every later edit invalidates. Many fail today; nothing gates on them.
# run_all_tests.sh keeps the checks that still guard live code (opcode
# categorization and spec-to-application feature coverage).
#
# Usage: v12/archive/run_archived_evidence_checks.sh
# Runs every check, reports each result, and exits non-zero if any failed.

set -uo pipefail
export PYTHONDONTWRITEBYTECODE=1

V12_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$V12_DIR"

passed=0
failed=()

check() {
  if "$@" >/dev/null 2>&1; then
    passed=$((passed + 1))
    echo "pass: $*"
  else
    failed+=("$*")
    echo "FAIL: $*"
  fi
}

# External application scoreboard (compiled + bytecode rows; refreshing needs
# the archived compiler).
check ./bench_external_scoreboard --check
check python3 bench_scorecard_evidence_check.py \
  --scorecard docs/perf-baselines/external-scoreboard-current.json \
  --selection-manifest bench-selection-manifest.json \
  --require-runs 5
check python3 bench_scorecard_evidence_check_test.py

# Cross-mode performance frontier, evidence ledger and architecture records.
check python3 bench_performance_frontier_test.py
check python3 bench_performance_frontier.py --check
check python3 bench_performance_evidence_ledger_test.py
check ./bench_performance_evidence_ledger --check
check python3 bench_residual_cost_model_test.py
check python3 bench_bytecode_semantic_region_feasibility_test.py
check python3 bench_bytecode_native_hot_tier_budget_test.py
check python3 bench_cross_engine_architecture_budget_test.py
check python3 bench_cross_engine_structural_strategy_test.py
check python3 bench_portable_vm_backend_adr_test.py
check python3 bench_shared_runtime_semantic_abi_test.py
check python3 bench_shared_runtime_closed_region_cutover_test.py
check python3 bench_architecture_evidence_chain_test.py
check ./bench_bytecode_semantic_region_feasibility --check
check ./bench_cross_engine_architecture_budget --check
check ./bench_architecture_evidence_chain --check

# Workload-depth audit over the scoreboard's compiled and Go timings.
check python3 bench_sustained_workload_depth_test.py

# External scorecard selection and refresh tooling (drives compiled mode).
check ./bench_selection_manifest_check
check python3 bench_scorecard_selection_test.py
check python3 bench_execution_contract_test.py
check python3 bench_refresh_external_scorecard_test.py

# Threshold controls over compiled and bytecode protocol records.
check ./bench_external_threshold_controls --check

echo "archived evidence checks: ${passed} passed, ${#failed[@]} failed"
[[ ${#failed[@]} -eq 0 ]]
