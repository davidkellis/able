# Able

Able is an experimental programming language for writing typed programs with
pattern matching, explicit error handling, and lightweight concurrent tasks.
Programs can also define and call Able code at runtime. The v12 compiler emits
JVM bytecode for GraalVM.

## Build and run on the JVM

The Linux release is one `able` executable. It runs with an installed
GraalVM Community Edition 25 runtime that includes the `java.compiler`
module. The release includes the standard library and compiler support.

```sh
able build main.able
./target/jvm/main
able repl
```

The REPL keeps definitions between prompts. Try `n := 40`, then `n + 2`.
Use `:help` for commands and `:quit` to exit.

To build the release from this checkout, use a GraalVM Community Edition 25
JDK, Go with cgo, a C compiler, Python, and the matching `../able-stdlib`
Git checkout.

```sh
python3 -B v12/graal/build_release.py --java-home "$JAVA_HOME"
ABLE_SOURCE_ROOT_ONLY=1 ./target/release/able repl
```

The [release notes for contributors](v12/design/graalvm-single-binary-release.md)
describe the pinned dependencies and the runtime-only smoke test.

### Build the development CLI

The development CLI builds from Go source and uses the Java and C toolchain
to prepare its JVM runtime helpers. Its REPL is the one of the release, from
the standard library in use.
The Go toolchain is selected by [the Go module](v12/interpreters/go/go.mod).

From the repository root, set `JAVA_HOME` to your JDK and build the CLI.

```sh
export JAVA_HOME=/path/to/graalvm-community-25
export PATH="$JAVA_HOME/bin:$PATH"
export ABLEGRAAL_JAVAC="$JAVA_HOME/bin/javac"

(cd v12/interpreters/go && go build -o ../../../able ./cmd/able)
./able setup
```

`able setup` prepares the kernel and standard library. Its default cache
location is `~/.able`, which you can change with `ABLE_HOME`. For the
examples below, restrict module discovery
to each entry's source root so it skips the archived workspaces in this
checkout.

```sh
export ABLE_SOURCE_ROOT_ONLY=1
./able build --target jvm v12/examples/hello_world.able
./target/jvm/hello_world
# Hello, World!

./able build --bin target/jvm/shapes v12/examples/tutorial/03_structs_unions_and_match.able
./target/jvm/shapes
# Area result: 19.6349375
# Area result: 12
# ...
```

The [shapes example](v12/examples/tutorial/03_structs_unions_and_match.able)
uses a union to represent circles, rectangles, and move commands. A
`match` extracts fields to compute areas and report move commands.

`able build` targets the JVM by default. It writes a launcher and a JAR
alongside it, for example `target/jvm/hello_world` and
`target/jvm/hello_world.jar`. Build with `--bundle-runtime` to include a
trimmed Java runtime next to the launcher. Programs that compile Able
source at runtime also need the JDK and the `ablegraal` link to the CLI
that the build creates next to the launcher. The JAR of such a program carries
the Able sources of its project, its dependencies and the library, except tests:
loaded code can import these packages wherever the program runs.

### Native executables

`able build --native app.able` writes one executable file, `target/native/app`,
that needs no Java. It starts in 4 to 45 ms, where a jar takes 100 to 1100, and
uses between a half and a seventh of the memory. Long computations take up to
twice as long as in the jar, whose code the JVM optimizes as it runs.

- `--quick` builds faster, for a slower executable: use it while you try things.
  `--small` makes a smaller and slower one.
- Building takes 20 seconds to 3 minutes and 1 to 5 GB of memory. It needs
  GraalVM Community Edition 25, a C compiler and the headers of zlib.
- The file is 10 MB for a small program and 70 MB with SQLite or HTTPS; with
  `--small` 5 and 31. It needs glibc, zlib and a processor of 2015 or later
  (x86-64-v3).
- An executable cannot load code. A program that reaches `dyn`, `dynimport` or
  a value whose type is known only at run time is refused, with the place:

  ```text
  able build: app.able:3:9 uses dyn.eval, which needs the compiler at run time.
  A native executable cannot load code. Build without --native.
  ```
- Java code in `extern java` works. When it finds classes, methods, fields or
  resources by names that are computed, the build refuses it, unless the package lists
  them in a constant of its `prelude java`, as GraalVM's
  [reachability metadata](https://www.graalvm.org/latest/reference-manual/native-image/metadata/):

  ```java
  final class Names {
    static final String NATIVE_IMAGE_METADATA = """
      {"reflection": [{"type": "java.util.TreeMap", "methods": [{"name": "<init>", "parameterTypes": []}]}]}
      """;
  }
  ```

  What such a list lacks is an error when the program uses it.

## Write a small program

This receipt calculator loops over an array of prices in cents.
The optional discount has type `?i32`. When the caller supplies `nil`,
`or { 0 }` uses a zero discount.

```sh
mkdir -p target/jvm-demo
cat > target/jvm-demo/receipt.able <<'ABLE'
fn total_cents(prices: Array i32, discount: ?i32) -> i32 {
  total := 0
  for price in prices {
    total = total + price
  }
  total - (discount or { 0 })
}

fn main() -> void {
  prices := [1250, 375, 599]
  print(`With coupon: ${total_cents(prices, 200)} cents`)
  print(`Without coupon: ${total_cents(prices, nil)} cents`)
}
ABLE

./able build target/jvm-demo/receipt.able
./target/jvm/receipt
# With coupon: 2024 cents
# Without coupon: 2224 cents
```

## Projects

A directory with a `package.yml` is a project. Every package in it that
defines a public `fn main` is a program, named after its package path.

```yaml
name: hello_world
dependencies:
  collections:
    github: davidkellis/able-collections   # or git: <url>, or path: <directory>
    version: ~>0.16.0                      # the best matching vX.Y.Z tag
```

- Sources can lie beside `package.yml` or in a `src` folder beside it, which is
  not part of package names: `store/item.able` and `src/store/item.able` are
  both `hello_world.store`. Keep each package in one of the two.
- A dependency is imported by its key: `import collections`. `dev_dependencies`
  are for tests only. A `path` may point into the project, such as `lib/money`.
- `able deps install` fetches the dependencies and records them in
  `package.lock`, which you commit: it holds nothing about your machine.
  `able run`, `check`, `build` and `test` do the same by themselves when the
  lockfile no longer satisfies `package.yml`, and say so; with `--locked` they
  fail instead. `able deps update` takes newer versions.
- `able run` runs the project's program; with several, name one:
  `able run tools.count`. A `targets:` section can name programs explicitly.
- `able build` builds every program: package `hello_world.tools.count`
  becomes `target/jvm/hello_world.tools.count`.
- `able check` checks the whole project. It also takes a package, a source
  file, or a directory, in which it checks every package. `--exports` adds a
  summary of what each package exports. A project inside that directory (a
  folder with its own `package.yml`) is left out, by `able test` too: name it
  to check or test it. A directory that belongs to no project, such as a folder
  of several, stands for the projects below it: `able check DIR` and
  `able test DIR` take each on its own and say its name.
- `able test` runs the tests of a file or directory. `--path` selects by test
  file or directory and `--name` by a part of the test's name;
  `able test --help` lists the options. The exit status is 0 when all tests
  pass, 1 when one fails, 2 when they cannot be run and 3 when the filters
  select none.

Explore more [tutorial programs](v12/examples/tutorial/) or read the
[v12 language specification](spec/full_spec_v12.md).

## Project Highlights
- **GraalVM implementation**: v12 emits JVM methods for ahead-of-time and
  runtime-defined Able code. The implementation is in progress. Full v12
  conformance and warmed execution within 2% of native Go are project goals.
  See the [roadmap](PLAN.md) and [compiler design](v12/design/graalvm-implementation-plan.md).
- **Spec-first**: `spec/full_spec_v12.md` is the active specification and must reflect behaviour before/alongside code. Older specs are reference-only.
- **Go-first runtimes**: the v12 workspace ships Go interpreters (tree-walker + bytecode VM). These must stay in semantic lockstep.
- **Canonical AST & semantics**: every runtime consumes the same AST contract captured in the spec. Divergences are bugs.
- **Uniform nominal lowering**: for AOT/compiler work, only primitive Able types get primitive-specific Go lowering. All non-primitive Able structs, unions, interfaces, and generic nominal types must lower through shared translation and semantic-encoding rules, not ad hoc per-structure compiler rules.

## Repository Layout
- `spec/` — language specs (v1–v12) and supplemental notes.
- `v12/` — active Able v12 workspace (`interpreters/go/`, `kernel/`, `parser/`, `fixtures/`, `examples/`, `design/`, `docs/`). The canonical standard library lives in [able-stdlib](https://github.com/davidkellis/able-stdlib).
- Root docs (`README.md`, `PLAN.md`, `AGENTS.md`) describe the roadmap and onboarding steps.
- The Able v10 and v11 implementations were removed on 2026-12-31; they are in the git history.

## How We Work
1. Start with `spec/full_spec_v12.md`. Update wording (and the AST contract) before or alongside code.
2. Keep AST structure identical across the v12 interpreters. Divergences are bugs.
3. Mirror tests/fixtures across the v12 interpreters so behaviour stays consistent.
4. For compiler/AOT work, do not add bespoke lowering rules for specific non-primitive structs or containers; improve the general struct/union/interface lowering machinery instead.
5. Use the root `PLAN.md` for roadmap updates and `AGENTS.md` for onboarding guidance. Version-specific notes live under `v12/`.

## Interpreter and contributor tooling

- **Run a program** with `./able run main.able` and tests with `./able test`.
  Both compile for the JVM and need GraalVM CE 25 (`ABLE_JAVA` or `JAVA_HOME`
  selects it). `--exec-mode=treewalker` or `--exec-mode=bytecode` runs a Go
  interpreter instead. The interpreters are no longer maintained and lack
  newer features such as `HashMap` iteration.
  `able run` keeps compiled programs in the user cache directory and compiles
  again only when a source file, option or the compiler changed
  (`ABLE_RUN_CACHE=off` disables this).
- **Use a local stdlib checkout** for examples that depend on unreleased
  APIs. Point Able to the matching checkout with
  `./able override add https://github.com/davidkellis/able-stdlib.git ../able-stdlib`.
- **Go interpreter tests (v12)**: `cd v12/interpreters/go && go test ./...`
- **Parser regen gotcha (Go)**: after running `tree-sitter generate/build` in `v12/parser/tree-sitter-able`, Go's cgo cache can reuse stale `parser.c` when `GOCACHE` points at `v12/interpreters/go/.gocache`. Fix by deleting `v12/interpreters/go/.gocache` or running `cd v12/interpreters/go && GOCACHE=$(pwd)/.gocache go test -a ./pkg/parser`.

Combined test suites:

```bash
# Run the v12 Go test suite + fixtures (default = v12)
./run_all_tests.sh

# Historical Go compiler/bytecode performance evidence (unmaintained, many fail)
./v12/archive/run_archived_evidence_checks.sh
```

## Disk Cleanup

From the repository root, use `just cleanup` to preview only project-local
generated caches, temporary benchmark workspaces, fixture build targets, and
local test binaries and Python bytecode/test caches. It deletes nothing. Use
`just cleanup-apply` only when you are ready to reclaim that space. `just
cleanup-archives-preview` shows the same set plus archived local profiles;
`just cleanup-archives` removes it. These recipes refuse paths containing
tracked files and leave source fixtures and the external `able-stdlib` checkout
untouched.

## Contributing
- Follow the roadmap in `PLAN.md`; update it when work progresses.
- Record architectural decisions in `v12/design/` with clear timestamps and motivation.
- Prefer incremental pull requests with mirrored tests across v12 interpreters.
- Coordinate changes across interpreters before modifying the AST or spec.

## Questions?
Start with `AGENTS.md`, then dive into `v12/README.md`, `v12/AGENTS.md`, or specific `v12/design/` notes.
