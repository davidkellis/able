package graal

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMatchesInterpreter(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping interpreter parity in short mode")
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
			refOut, refErr := referenceInterpreterOutput(t, source.src)
			if reason, known := knownInterpreterDivergences[source.name]; known {
				if refErr == "" && graalOut == refOut {
					t.Fatalf("known divergence %q now matches; remove it from knownInterpreterDivergences", source.name)
				}
				t.Skipf("known Graal/interpreter divergence (PLAN.md): %s", reason)
			}
			if refErr != "" {
				t.Fatal(refErr)
			}
			if graalOut != refOut {
				t.Fatalf("Graal output %q, interpreter output %q", graalOut, refOut)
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
