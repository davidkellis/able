# Able Testing Matchers

This document describes the implemented **user-facing** `able.spec` matchers
for Able program authors. It is not related to language implementation
fixtures, parity harnesses, or spec conformance testing, which use separate
tooling.

The canonical source is `../able-stdlib/src/spec.able` and
`src/spec/assertions.able`. `able test` discovers `.test.able` and
`.spec.able` modules; see spec §17 and
`v12/design/testing-cli-protocol.md` for command behavior.

## Usage Basics

```able
import able.spec{describe, expect, eq, be_truthy}

describe("Math") { suite =>
  suite.it("adds numbers") { _ctx =>
    expect(2 + 2).to(eq(4))
    expect(1 < 2).to(be_truthy())
  }
}
```

- Use `suite.it_only` to focus a single example (tagged with `focus`; others are filtered out automatically).
- Use `suite.it_skip` to mark pending examples (emits `case_skipped`).

- `expect(value).to(matcher)` raises `AssertionError` when the matcher reports failure.
- `expect(value).not_to(matcher)` negates the matcher with matcher-specific failure messages.
- `suite.it_only` tags an example with `focus`, limiting execution to focused tests.
- `suite.it_skip` tags an example with `skip`, producing a `case_skipped` event.

Custom matchers can be built at the call site:

```able
import able.spec{expect, matcher}

let even = matcher("expected value to be even", "expected value to be odd", fn(value: i64) -> bool {
  value % 2 == 0
})

expect(4).to(even)

let even_with_details = matcher_with_details(
  "expected value to be even",
  "expected value to be odd",
  fn(value: i64) -> bool { value % 2 == 0 },
  fn(value: i64) -> ?String { `actual ${value}` }
)

expect(6).to(even_with_details)
```

## Example Options

Use `example_options()` to configure tags, focus, or skip behaviour programmatically:

```able
import able.spec{describe, example_options}

describe("options") { suite =>
  let opts = example_options().tag("fast").focus()
  suite.it_opts("focused", opts, { _ctx => {} })
}
```

- `.tag("fast")` appends a tag.
- `.tags([...])` merges multiple tags.
- `.focus()` marks the example as focused (`focus` tag).
- `.skip()` marks the example as skipped (`skip` tag), producing a `case_skipped` event.

## Equality & Strings

| Matcher | Description |
|---------|-------------|
| `eq(expected)` | Structural equality using `==`; a failure shows both values. |
| `eq_string(expected)` | String comparison with diff-friendly details. |
| `start_with(prefix)` / `end_with(suffix)` | String prefix/suffix checks. |
| `include_substring(substring)` | Ensures substring appears somewhere in the string. |

## Truthiness & Nil

| Matcher | Description |
|---------|-------------|
| `be_truthy()` / `be_false()` | Boolean truthiness checks. |
| `be_nil()` | Matches `nil` for option-like results. |

## Collections & Arrays

| Matcher | Description |
|---------|-------------|
| `be_empty_array()` | Requires length zero. |
| `contain(value)` | Verifies any array element equals `value`. |
| `contain_all(values)` | Expects every element in `values` to appear in the subject array. |

```able
expect(numbers).to(contain(42))
expect(numbers).to(contain_all([1, 2, 3]))
```

## Numeric Ranges

| Matcher | Description |
|---------|-------------|
| `be_within(delta, target)` | f64 tolerance: accepts `target - delta <= actual <= target + delta`. |
| `be_greater_than(threshold)` / `be_less_than(threshold)` | i64 ordering helpers. |
| `be_between(lower, upper)` | Inclusive bounds check for i64 values. |

## Regex

`match_regex(pattern)` delegates to `able.text.regex.regex_is_match`, so normal
supported RE2-style metacharacters, classes, groups, anchors, and quantifiers
use the shared regex engine. Invalid patterns or intentionally unsupported
constructs return a regex error from that helper; the current matcher then
uses literal equality as its compatibility fallback. It does not add a separate
host-regex engine or reinterpret the pattern. See spec §14.2 for the regex
grammar and failure contract.

## Errors

| Matcher | Description |
|---------|-------------|
| `raise_error()` | Expects any `Error` to be thrown. |
| `raise_error_with_message(message)` | Requires an error whose message equals `message`. |

Use inside function expectations: `expect(fn() { dangerous() }).to(raise_error())`.

## Reporters Recap

- `DocReporter` emits readable lines: `Suite example … ok`.
- `ProgressReporter` shows dot/progress output; call `finish()` after run.
- CLI front-ends should pick the appropriate reporter based on `--format`.

## Extending the catalog

Custom matcher construction is supported through `matcher(...)` and
`matcher_with_details(...)`, as shown above. Any new built-in matcher belongs
in the canonical external `able.spec` source with user-test coverage; it is
not selected merely to serve a fixture or benchmark.
