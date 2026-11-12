package graal

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"able/interpreter-go/pkg/compiler"
	"able/interpreter-go/pkg/driver"
)

func TestMatchesGoCompiler(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping Go compiler parity in short mode")
	}
	java := graalJava(t)
	sources := []struct {
		name string
		src  string
	}{
		{name: "fib", src: `
fn fib(n: i64) -> i64 {
  if n <= 2 { 1 } else { fib(n - 1) + fib(n - 2) }
}
fn main() { print(fib(10)) }
`},
		{name: "text", src: `
fn main() { print("hello " + "graal") }
`},
		{name: "interp", src: textParitySource},
		{name: "union", src: unionParitySource},
		{name: "inlineunion", src: inlineUnionParitySource},
		{name: "valueunion", src: valueUnionParitySource},
		{name: "maybe", src: maybeUnionParitySource},
		{name: "choice", src: choiceUnionParitySource},
		{name: "methodwhere", src: methodWhereParitySource},
		{name: "unionwhere", src: unionWhereParitySource},
		{name: "choicemethod", src: choiceMethodParitySource},
		{name: "choiceorelse", src: choiceOrElseParitySource},
		{name: "choicemap", src: choiceMapParitySource},
		{name: "choiceandthen", src: choiceAndThenParitySource},
		{name: "choicefilter", src: choiceFilterParitySource},
		{name: "choiceunwrap", src: choiceUnwrapParitySource},
		{name: "choiceokor", src: choiceOkOrParitySource},
		{name: "choiceokorelse", src: choiceOkOrElseParitySource},
		{name: "resultok", src: resultOkParitySource},
		{name: "resultunwrap", src: resultUnwrapParitySource},
		{name: "resultunwrapor", src: resultUnwrapOrParitySource},
		{name: "resultunwraporelse", src: resultUnwrapOrElseParitySource},
		{name: "resultmap", src: resultMapParitySource},
		{name: "structmethod", src: structMethodParitySource},
		{name: "capture", src: captureParitySource},
		{name: "fn2", src: fn2ParitySource},
		{name: "positional", src: positionalParitySource},
		{name: "structupdate", src: structUpdateParitySource},
		{name: "fnval", src: fnValParitySource},
		{name: "inferred", src: inferredGenericParitySource},
		{name: "alias", src: aliasParitySource},
		{name: "structalias", src: structAliasParitySource},
		{name: "ifacealias", src: ifaceAliasParitySource},
		{name: "genericalias", src: genericAliasParitySource},
		{name: "aliaswhere", src: aliasWhereParitySource},
		{name: "unionalias", src: unionAliasParitySource},
		{name: "genericdefault", src: genericDefaultParitySource},
		{name: "blanketgenericmethod", src: blanketGenericMethodParitySource},
		{name: "implinferred", src: implInferredParitySource},
		{name: "blanketgenericifacemethod", src: blanketGenericIfaceMethodParitySource},
		{name: "genstruct", src: genericStructParitySource},
		{name: "structwhere", src: structWhereParitySource},
		{name: "structmethodwhere", src: structMethodWhereParitySource},
		{name: "blanket", src: blanketImplParitySource},
		{name: "blanketgeneric", src: blanketGenericParitySource},
		{name: "selfwhere", src: selfWhereParitySource},
		{name: "blockgeneric", src: blockGenericParitySource},
		{name: "implselfwhere", src: implSelfWhereParitySource},
		{name: "staticmethod", src: staticMethodParitySource},
		{name: "genstatic", src: genericStaticParitySource},
		{name: "unionstatic", src: unionStaticParitySource},
		{name: "shorthand", src: shorthandMethodParitySource},
		{name: "placeholder", src: placeholderParitySource},
		{name: "methodplaceholder", src: methodPlaceholderParitySource},
		{name: "methodtype", src: methodTypeParitySource},
		{name: "arrayrest", src: arrayRestParitySource},
		{name: "arrayassign", src: arrayAssignParitySource},
		{name: "arraypop", src: arrayPopParitySource},
		{name: "arraybulk", src: arrayBulkParitySource},
		{name: "arrayreserve", src: arrayReserveParitySource},
		{name: "arrayset", src: arraySetParitySource},
		// Negative kernel slots now raise; keep successful operations in parity.
		{name: "arrayslot", src: strings.Replace(arraySlotParitySource, "  data.write_slot(zero() - one(), thirty())\n", "", 1)},
		{name: "arraynew", src: arrayNewParitySource},
		{name: "arraylen", src: arrayLenParitySource},
		{name: "arraysetvalue", src: arraySetValueParitySource},
		{name: "discard", src: discardParitySource},
		{name: "literalassign", src: literalAssignParitySource},
		{name: "patternmiss", src: patternMissParitySource},
		{name: "structlitassign", src: structLiteralAssignParitySource},
		{name: "typedassign", src: typedAssignParitySource},
		{name: "narrowassign", src: narrowAssignParitySource},
		{name: "fieldnarrow", src: fieldNarrowParitySource},
		{name: "fieldmore", src: fieldMoreParitySource},
		{name: "bitwise", src: bitwiseParitySource},
		{name: "divmod", src: divmodParitySource},
		{name: "intop", src: intOpParitySource},
		{name: "pow", src: powParitySource},
		{name: "compound", src: compoundParitySource},
		{name: "stringorder", src: stringOrderParitySource},
		{name: "strlen", src: stringLenParitySource},
		{name: "cast", src: castParitySource},
		{name: "safefield", src: safeFieldParitySource},
		{name: "safecall", src: safeCallParitySource},
		{name: "matchstmt", src: matchStmtParitySource},
		{name: "safeprim", src: safePrimParitySource},
		{name: "structassign", src: structAssignParitySource},
		{name: "nestedassign", src: nestedAssignParitySource},
		{name: "singleton", src: singletonParitySource},
		{name: "defaultmethod", src: defaultMethodParitySource},
		{name: "brace", src: braceParitySource},
		{name: "spawnblock", src: spawnBlockParitySource},
		{name: "ifacebase", src: ifaceBaseParitySource},
		{name: "ifacegenbase", src: ifaceGenericBaseParitySource},
		{name: "nilunion", src: nilUnionParitySource},
		{name: "inlinevalue", src: inlineValueUnionParitySource},
		{name: "error", src: errorParitySource},
		{name: "iface", src: ifaceParitySource},
		{name: "genericiface", src: genericIfaceParitySource},
		{name: "ifacewhere", src: ifaceWhereParitySource},
		{name: "genericifacebase", src: genericIfaceBaseParitySource},
		{name: "genericmethod", src: genericMethodParitySource},
		{name: "sync", src: syncParitySource},
		{name: "await", src: awaitParitySource},
		{name: "for", src: forParitySource},
		{name: "jump", src: jumpParitySource},
		{name: "loop", src: loopParitySource},
		{name: "breakpoint", src: breakpointParitySource},
		{name: "dyn", src: dynParitySource},
	}
	if strings.Contains(dynParitySource, "dyn.") {
		t.Setenv("ABLEGRAAL", buildAblegraal(t))
	}
	for _, source := range sources {
		t.Run(source.name, func(t *testing.T) {
			if source.name == "error" {
				t.Skip("Go compiler omits the Euclidean division error message; Graal is checked against spec output in TestCompileAndRun/error")
			}
			if source.name == "patternmiss" {
				t.Skip("Go compiler raises failed statement destructuring instead of returning Error (spec 5.3); Graal is checked in TestCompileAndRun/patternmiss")
			}
			if source.name == "arrayslot" {
				t.Run("negative", func(t *testing.T) {
					jar := compileJar(t, "arrayslot_negative.able", arraySlotParitySource)
					cmd := exec.Command(java, "-jar", jar)
					var stdout, stderr bytes.Buffer
					cmd.Stdout, cmd.Stderr = &stdout, &stderr
					err := cmd.Run()
					exit, ok := err.(*exec.ExitError)
					if !ok || exit.ExitCode() != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "array index must be non-negative") {
						t.Fatalf("original negative slot source: exit %v, stdout %q, stderr %q", err, stdout.String(), stderr.String())
					}
				})
			}
			jar := compileJar(t, source.name+".able", source.src)
			graalOut := runJar(t, java, jar)
			goOut := runGoCompiler(t, source.src)
			if graalOut != goOut {
				t.Fatalf("Graal output %q, Go compiler output %q", graalOut, goOut)
			}
		})
	}
}

func buildAblegraal(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ablegraal")
	cmd := exec.Command("go", "build", "-o", path, "../../cmd/ablegraal")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build ablegraal: %v\n%s", err, output)
	}
	return path
}

func runGoCompiler(t *testing.T, source string) string {
	t.Helper()
	moduleRoot, err := filepath.Abs(filepath.Join(".", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	workDir := filepath.Join(moduleRoot, "tmp", "ablegraal-parity-"+t.Name())
	if err := os.RemoveAll(workDir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(workDir) })
	entryPath := filepath.Join(workDir, "app.able")
	if err := os.WriteFile(entryPath, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	var search []driver.SearchPath
	if strings.Contains(source, "able.kernel") || strings.Contains(source, "able.concurrency") {
		search = append(search, driver.SearchPath{
			Path: filepath.Join(moduleRoot, "..", "..", "kernel", "src"),
			Kind: driver.RootStdlib,
		})
	}
	if strings.Contains(source, "able.concurrency") {
		search = append(search, driver.SearchPath{
			Path: filepath.Join(moduleRoot, "..", "..", "..", "..", "able-stdlib", "src"),
			Kind: driver.RootStdlib,
		})
	}
	loader, err := driver.NewLoader(search)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { loader.Close() })
	program, err := loader.Load(entryPath)
	if err != nil {
		t.Fatal(err)
	}
	comp := compiler.New(compiler.Options{
		PackageName: "main",
		EmitMain:    true,
		EntryPath:   entryPath,
	})
	result, err := comp.Compile(program)
	if err != nil {
		t.Fatal(err)
	}
	outputDir := filepath.Join(workDir, "out")
	if err := result.Write(outputDir); err != nil {
		t.Fatal(err)
	}
	binPath := filepath.Join(workDir, "compiled-bin")
	if runtime.GOOS == "windows" {
		binPath += ".exe"
	}
	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Dir = outputDir
	cache := os.Getenv("GOCACHE")
	if cache == "" {
		cache = filepath.Join(moduleRoot, ".gocache")
	}
	build.Env = append(os.Environ(), "GOCACHE="+cache)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, output)
	}
	run := exec.Command(binPath)
	var stdout, stderr bytes.Buffer
	run.Stdout = &stdout
	run.Stderr = &stderr
	if err := run.Run(); err != nil {
		t.Fatalf("compiled program failed: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	return stdout.String()
}
