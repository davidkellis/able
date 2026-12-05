#!/usr/bin/env bash

set -euo pipefail
export PYTHONDONTWRITEBYTECODE=1

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

TYPECHECK_FIXTURES_MODE="strict"
EXPORT_FIXTURES=false
RUN_TREEWALKER=false
RUN_BYTECODE=false
RUN_ALL=true
FILTER=""
GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-30m}"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --typecheck-fixtures)
      TYPECHECK_FIXTURES_MODE="warn"
      shift
      ;;
    --typecheck-fixtures=*)
      TYPECHECK_FIXTURES_MODE="${1#*=}"
      shift
      ;;
    --typecheck-fixtures-warn)
      TYPECHECK_FIXTURES_MODE="warn"
      shift
      ;;
    --typecheck-fixtures-strict)
      TYPECHECK_FIXTURES_MODE="strict"
      shift
      ;;
    --export-fixtures)
      EXPORT_FIXTURES=true
      shift
      ;;
    --treewalker)
      RUN_TREEWALKER=true
      RUN_ALL=false
      shift
      ;;
    --bytecode)
      RUN_BYTECODE=true
      RUN_ALL=false
      shift
      ;;
    --compiler|--compiled-cli)
      echo "$1: the legacy Go compiler is archived (v12/archive/go-compiler)" >&2
      exit 1
      ;;
    --filter)
      FILTER="$2"
      shift 2
      ;;
    --filter=*)
      FILTER="${1#*=}"
      shift
      ;;
    --help|-h)
      cat <<'EOF'
Usage: run_all_tests.sh [options]

Options:
  --treewalker              Run only treewalker interpreter tests.
  --bytecode                Run only bytecode interpreter tests.
  --filter PATTERN          Pass -run PATTERN to narrow tests within selected subsets.
  --export-fixtures         Run fixture export step (Go-based exporter).
  --typecheck-fixtures[=MODE]  Set fixture typechecking (MODE: off|warn|strict, default strict).
  --typecheck-fixtures-warn    Shorthand for --typecheck-fixtures=warn.
  --typecheck-fixtures-strict  Shorthand for --typecheck-fixtures=strict.
  -h, --help                   Show this help text.

When no subset flags (--treewalker, --bytecode) are given, the fast suite
runs: all packages in Go short mode plus a complete bytecode fixture pass.
Subset flags are combinable (e.g. --treewalker --bytecode). The legacy Go
compiler lanes are archived (v12/archive/go-compiler). Historical
performance-evidence checks live in v12/archive/run_archived_evidence_checks.sh.
EOF
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      exit 1
      ;;
  esac
done

echo ">>> Fixture typechecking mode: $TYPECHECK_FIXTURES_MODE"

if [[ "$EXPORT_FIXTURES" == true ]]; then
  echo ">>> Exporting fixtures"
  "$ROOT_DIR/export_fixtures.sh"
fi

echo ">>> Checking exec coverage index"
node "$ROOT_DIR/scripts/check-exec-coverage.mjs"

echo ">>> Checking fixture target exclusions"
node "$ROOT_DIR/scripts/check-fixture-target-exclusions.mjs"
node --test "$ROOT_DIR/scripts/check-fixture-target-exclusions.test.mjs"

echo ">>> Checking bytecode opcode categorization"
python3 "$ROOT_DIR/bench_bytecode_architecture_budget_test.py"

echo ">>> Checking feature-to-application coverage"
"$ROOT_DIR/bench_feature_coverage_check"
python3 "$ROOT_DIR/bench_feature_coverage_check_test.py"

echo ">>> Checking generated-artifact cleanup policy"
bash "$ROOT_DIR/../scripts/cleanup_test.sh"

echo ">>> Checking canonical and embedded kernel synchronization"
bash "$ROOT_DIR/../scripts/check-embedded-kernel.sh"

RUN_FLAG=()
if [[ -n "$FILTER" ]]; then
  RUN_FLAG=(-run "$FILTER")
fi


echo ">>> Running Go tests"
(
  gocache="$ROOT_DIR/interpreters/go/.gocache"
  if [[ "${ABLE_GOCACHE:-}" == "tmp" ]]; then
    gocache="$(mktemp -d)"
    trap 'rm -rf "$gocache"' EXIT
  elif [[ -n "${GOCACHE:-}" ]]; then
    gocache="$GOCACHE"
  fi

  echo ">>> Running standalone parser Go binding test"
  (
    cd "$ROOT_DIR/parser/tree-sitter-able"
    GOCACHE="$gocache" go test -timeout 1m -count=1 ./bindings/go
  )

  cd "$ROOT_DIR/interpreters/go"
  mapfile -t all_pkgs < <(go list ./... | grep -Ev '^able/interpreter-go/tmp(/|$)')
  if [[ ${#all_pkgs[@]} -eq 0 ]]; then
    echo "No Go packages found to test." >&2
    exit 1
  fi

  run_exec_fixture_batches() {
    local label="$1"
    local test_name="$2"
    local exec_mode="$3"
    local batch_count="$4"
    local i=0

    for ((i=0; i<batch_count; i++)); do
      echo ">>> Running ${label} batch $((i + 1))/${batch_count}"
      env \
        ABLE_TYPECHECK_FIXTURES="$TYPECHECK_FIXTURES_MODE" \
        GOCACHE="$gocache" \
        ABLE_COMPILER_EXEC_GOCACHE="$gocache" \
        ABLE_EXEC_FIXTURE_BATCH_INDEX="$i" \
        ABLE_EXEC_FIXTURE_BATCH_COUNT="$batch_count" \
        go test -timeout "$GO_TEST_TIMEOUT" ./pkg/interpreter \
          -run "^${test_name}$" -count=1 -exec-mode="$exec_mode"
    done
  }

  run_graal_tests() {
    if [[ -n "$FILTER" ]]; then
      GOCACHE="$gocache" go test -short -timeout "$GO_TEST_TIMEOUT" "${RUN_FLAG[@]}" ./pkg/graal
      return
    fi

    local listing test_pattern first
    local -a tests batch
    listing="$(GOCACHE="$gocache" go test -list '^Test' ./pkg/graal)"
    mapfile -t tests < <(sed -n '/^Test[A-Za-z0-9_]*$/p' <<<"$listing")
    if [[ ${#tests[@]} -eq 0 ]]; then
      echo "No Graal tests found." >&2
      return 1
    fi
    for ((first=0; first<${#tests[@]}; first+=40)); do
      batch=("${tests[@]:first:40}")
      test_pattern="$(IFS='|'; printf '%s' "${batch[*]}")"
      echo ">>> Running Graal tests starting at ${batch[0]}"
      GOCACHE="$gocache" go test -short -timeout "$GO_TEST_TIMEOUT" -run "^($test_pattern)$" ./pkg/graal
    done
  }

  if [[ "$RUN_ALL" == true ]]; then
    mapfile -t fast_pkgs < <(
      printf '%s\n' "${all_pkgs[@]}" |
        grep -Ev '^able/interpreter-go/pkg/(compiler|graal|interpreter|parser)$'
    )

    echo ">>> Running parser package with fixture corpus (full mode)"
    ABLE_TYPECHECK_FIXTURES="$TYPECHECK_FIXTURES_MODE" \
      GOCACHE="$gocache" \
      ABLE_COMPILER_EXEC_GOCACHE="$gocache" \
      go test -timeout 1m ./pkg/parser -count=1

    echo ">>> Running remaining non-compiler packages (short mode)"
    ABLE_TYPECHECK_FIXTURES="$TYPECHECK_FIXTURES_MODE" \
      GOCACHE="$gocache" \
      ABLE_COMPILER_EXEC_GOCACHE="$gocache" \
      go test -short -timeout "$GO_TEST_TIMEOUT" "${RUN_FLAG[@]}" "${fast_pkgs[@]}"

    run_graal_tests

    if [[ -z "$FILTER" ]]; then
      echo ">>> Running interpreter package without aggregate fixture tables"
      ABLE_TYPECHECK_FIXTURES="$TYPECHECK_FIXTURES_MODE" \
        GOCACHE="$gocache" \
        ABLE_COMPILER_EXEC_GOCACHE="$gocache" \
        go test -short -timeout "$GO_TEST_TIMEOUT" ./pkg/interpreter \
          -skip '^(TestExecFixtures|TestExecFixtureParity)$' -count=1

      run_exec_fixture_batches \
        "treewalker exec fixtures" \
        "TestExecFixtures" \
        "treewalker" \
        "8"
      run_exec_fixture_batches \
        "treewalker/bytecode exec parity" \
        "TestExecFixtureParity" \
        "treewalker" \
        "8"
    else
      echo ">>> Running filtered interpreter package"
      ABLE_TYPECHECK_FIXTURES="$TYPECHECK_FIXTURES_MODE" \
        GOCACHE="$gocache" \
        ABLE_COMPILER_EXEC_GOCACHE="$gocache" \
        go test -short -timeout "$GO_TEST_TIMEOUT" "${RUN_FLAG[@]}" \
          ./pkg/interpreter -count=1
    fi


    echo ">>> Running bytecode fixture pass"
    if [[ -z "$FILTER" ]]; then
      run_exec_fixture_batches \
        "bytecode exec fixtures" \
        "TestExecFixtures" \
        "bytecode" \
        "8"
    else
      ABLE_TYPECHECK_FIXTURES="$TYPECHECK_FIXTURES_MODE" \
        GOCACHE="$gocache" \
        ABLE_COMPILER_EXEC_GOCACHE="$gocache" \
        go test -timeout "$GO_TEST_TIMEOUT" "${RUN_FLAG[@]}" \
          ./pkg/interpreter -count=1 -exec-mode=bytecode
    fi
  else
    run_go_test_base() {
      ABLE_TYPECHECK_FIXTURES="$TYPECHECK_FIXTURES_MODE" \
        GOCACHE="$gocache" \
        ABLE_COMPILER_EXEC_GOCACHE="$gocache" \
        "$@"
    }

    if [[ "$RUN_TREEWALKER" == true ]]; then
      echo ">>> Running treewalker interpreter tests"
      run_go_test_base go test -timeout "$GO_TEST_TIMEOUT" "${RUN_FLAG[@]}" ./pkg/interpreter -count=1
    fi
    if [[ "$RUN_BYTECODE" == true ]]; then
      echo ">>> Running bytecode interpreter tests"
      run_go_test_base go test -timeout "$GO_TEST_TIMEOUT" "${RUN_FLAG[@]}" ./pkg/interpreter -count=1 -exec-mode=bytecode
    fi
  fi
)

echo "All tests completed successfully."
