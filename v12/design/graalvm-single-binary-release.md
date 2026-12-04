# Single-executable JVM release

The Linux release installs one platform-specific `able` executable. The
supported starting runtime is GraalVM Community Edition 25 with the
`java.compiler` API module. A runtime image made without `jdk.compiler`
contains no `javac` executable and can still use the included compiler.
Existing Go interpreter modes remain available through explicit
`--exec-mode` flags. A plain Go source build keeps its development defaults.

## Build the release

Use a GraalVM CE 25 JDK with `javac`, Go with cgo, a C compiler, Python 3,
Git, and a canonical stdlib checkout. Fetch the pinned stdlib revision in
that checkout before building.

```sh
git clone --branch graal-compiler https://github.com/davidkellis/able-stdlib.git ../able-stdlib
python3 -B v12/graal/build_release.py --java-home "$JAVA_HOME"
```

The default output is `target/release/able`. Use `--output` to choose
another location. The default stdlib checkout is `../able-stdlib` and the
pinned revision is `1c028bdbea040a102c37c555ac4e2762cc623be8`.
`--stdlib` and `--stdlib-ref` allow a different canonical checkout and
revision for development releases. The builder archives the selected stdlib
commit and the kernel at this checkout's `HEAD`. It does not incorporate
uncommitted stdlib or kernel changes, and warns when `v12/kernel` has some.
The Go and Java compiler sources are built from the checkout as it is.

Rebuilding from the same inputs produces a byte-identical executable. The
builder writes its archives with fixed entry order, timestamps, and
permissions, and replaces the temporary build directory recorded in the REPL
JAR with a fixed path. An unchanged rebuild therefore reuses its install
folder under `ABLE_HOME/release`.

The builder verifies the SHA-256 of Eclipse Compiler for Java 3.44.0.
Use `--ecj` to supply a local copy for an offline build. The release
retains the unmodified ECJ JAR, its license and notices, and a source
reference in `SOURCE-NOTICES.txt`. The bundled stdlib includes its source
and license. [ECJ release and source](https://central.sonatype.com/artifact/org.eclipse.jdt/ecj/3.44.0)

## Runtime and compiler ownership

The builder compiles Java and native runtime helpers with the development
toolchain, then builds the REPL with the resulting release compiler.
An overlay feeds the assets into Go's embedded filesystem. A first use
installs the bundled kernel, stdlib, REPL, and ECJ JAR into a cache keyed by
the bundle digest under `ABLE_HOME/release`. Atomic publication prevents a
second invocation from reading a partially extracted release. The installed
tree is readable by all users, so several users can share one `ABLE_HOME`.

The REPL JAR resolves its source context to the installed source tree.
Bundled nominal declarations carry identity derived from their bundle-relative
source path and file contents. This lets a precompiled REPL and a later
compilation recognize the same kernel and stdlib declarations across different
install locations. User sources retain filename-based provenance.

The launcher starts the installed JVM and points dynamic compilation to an
`able` executable. An explicit `ABLEGRAAL` wins. Otherwise the launcher uses
the `able` that built the program if that path still exists, then the first
`able` on `PATH` if it reports the same release identity (bundle and runtime
digest). With neither, dynamic compilation fails with a message naming the
missing compiler. The launcher does not check the identity of an `able` that
was replaced in place at the recorded path, since that would start a process
on every launch. Routing, evaluation, package loading, and specialization use
the same compiler with its internal JVM compilation command. Generated classes
and metadata still pass through temporary JARs. The REPL itself uses no shell
launcher.

Able emits JVM instructions directly. The released compiler calls the
installed JVM with ECJ to translate inline Java and its adapters. ECJ emits
Java 21 class files against the installed runtime's API. Normal release
builds launch with the installed Java. `able build` and `able repl` warn
when that Java is not GraalVM CE. They read `IMPLEMENTOR` from the Java
home's `release` file, or the `java.vendor` the JVM reports when a runtime
image omits it. The optional `--bundle-runtime` build
uses `jlink` to create its own Java image.

## Runtime-only smoke test

Prepare a reduced runtime from the build JDK and pass its launcher to the
smoke test.

```sh
"$JAVA_HOME/bin/jlink" --add-modules java.base,java.compiler --output /path/to/runtime
python3 -B v12/graal/check_release.py target/release/able /path/to/runtime/bin/java
```

The test starts with an empty `ABLE_HOME` and exposes only the runtime
directory on `PATH`. It builds and launches a plain program, a program with a
stdlib import, a user Java extern, and a program calling `dyn.eval`. It then
drives `able repl` through a terminal to check that bindings, redefinitions,
and imports persist across prompts. That run passed on Linux x86-64 using
a runtime image from GraalVM Community Edition 25.

The merge verification rebuilt the release from a fresh clone of the
published stdlib branch. The packaged compiler passed 585 of 589 shared
exec fixtures with zero failures. Four fixtures exercise interpreter
runtime checks for programs rejected by the static checker:
`07_07_overload_resolution_runtime`, `09_05_method_set_generics_where`,
`11_01_return_statement_type_enforcement`, and
`14_06_hash_kernel_invalid_key`. Both Go interpreters passed their strict
exec fixtures and cross-interpreter parity checks. The Go typechecker
and the focused repository wrapper also passed.

The default repository test wrapper checks active v12 correctness.
Use `./run_all_tests.sh --legacy-performance-evidence` to also audit the
archived Go compiler and bytecode performance records.
