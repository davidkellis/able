package graal

import (
	"archive/zip"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

func jarClassNames(t *testing.T, jar string) []string {
	t.Helper()
	reader, err := zip.OpenReader(jar)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var names []string
	for _, file := range reader.File {
		if file.Name == programClass+".class" || strings.HasPrefix(file.Name, programPartPrefix) {
			names = append(names, file.Name)
		}
	}
	sort.Strings(names)
	return names
}

// A program whose constants far exceed one class's 65535-entry pool (about
// 58,000 distinct strings) runs from Program and a chain of part classes. Each
// literal is also a source site, and those stay below their own u2 limit.
func TestProgramPartsLargeConstantPool(t *testing.T) {
	const functions, labels = 1200, 48
	var src, want strings.Builder
	for f := 0; f < functions; f++ {
		fmt.Fprintf(&src, "fn labels%d() -> Array String {\n  [", f)
		for k := 0; k < labels; k++ {
			if k > 0 {
				src.WriteString(", ")
			}
			fmt.Fprintf(&src, "\"label %d.%d\"", f, k)
		}
		src.WriteString("]\n}\n")
	}
	src.WriteString("fn main() {\n  count := 0\n")
	for f := 0; f < functions; f++ {
		fmt.Fprintf(&src, "  count = count + labels%d().len()\n", f)
	}
	fmt.Fprintf(&want, "%d\n", functions*labels)
	src.WriteString("  print(count)\n")
	for _, f := range []int{0, functions / 2, functions - 1} {
		fmt.Fprintf(&src, "  for label in labels%d() { print(label) }\n", f)
		for k := 0; k < labels; k++ {
			fmt.Fprintf(&want, "label %d.%d\n", f, k)
		}
	}
	src.WriteString("}\n")
	jar := compileJar(t, "parts.able", src.String())
	classes := jarClassNames(t, jar)
	if len(classes) < 2 || classes[0] != "able/prog/Program$Part1.class" {
		t.Fatalf("expected Program and its parts, got %v", classes)
	}
	if got := runJar(t, graalJava(t), jar); got != want.String() {
		t.Fatalf("output %q, want %q", got, want.String())
	}
	again, err := compileSource("parts.able", []byte(src.String()))
	if err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(jar)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(again) {
		t.Fatal("split program output is not reproducible")
	}
}

// Small programs keep a single Program class.
func TestProgramPartsSmallProgramStaysOneClass(t *testing.T) {
	jar := compileJar(t, "small.able", "fn main() { print(`hi ${1 + 2}`) }\n")
	if classes := jarClassNames(t, jar); len(classes) != 1 || classes[0] != "able/prog/Program.class" {
		t.Fatalf("expected Program alone, got %v", classes)
	}
}

// Forcing a part per method runs every compile-and-run case with calls,
// string concatenation, lambdas, profiles and errors crossing classes.
func TestProgramPartsForcedSplitMatchesOutput(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PROGRAM_PART_METHODS", "1")
	java := graalJava(t)
	for _, test := range compileRunCases() {
		t.Run(test.name, func(t *testing.T) {
			jar := compileJar(t, test.name+".able", test.src)
			if got := runJar(t, java, jar); got != test.want {
				t.Fatalf("output %q, want %q", got, test.want)
			}
		})
	}
}

// Runtime diagnostics name source sites of frames in part classes.
func TestProgramPartsDiagnostics(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PROGRAM_PART_METHODS", "1")
	source := "fn overflow(n:i32)->i32 { n + 1 }\nfn call(n:i32)->i32 { overflow(n) }\nfn main() { print(call(2147483647)) }\n"
	jar := compileJar(t, "source.able", source)
	if classes := jarClassNames(t, jar); len(classes) < 2 {
		t.Fatalf("expected parts, got %v", classes)
	}
	got := jarFailure(t, jar)
	want := "runtime: source.able:1:27 integer overflow\nnote: source.able:2:23 called from here\nnote: source.able:3:19 called from here\n"
	if got != want {
		t.Fatalf("diagnostics %q, want %q", got, want)
	}
}

// A program with more source sites than a class can number: each part numbers
// its own, and a position past the 65535th is still right.
func TestProgramPartsManySourceSites(t *testing.T) {
	const functions, numbers = 1200, 60
	var src strings.Builder
	for f := 0; f < functions; f++ {
		fmt.Fprintf(&src, "fn f%d(n: i32) -> Array i32 { [%sn + 1] }\n", f, strings.Repeat("1, ", numbers))
	}
	src.WriteString("fn main() {\n  count := 0\n")
	for f := 0; f < functions; f++ {
		fmt.Fprintf(&src, "  count = count + f%d(1).len()\n", f)
	}
	src.WriteString("  print(count)\n  print(f1199(2147483647))\n}\n")
	jar := compileJar(t, "sites.able", src.String())
	if classes := jarClassNames(t, jar); len(classes) < 2 {
		t.Fatalf("expected parts, got %v", classes)
	}
	want := "runtime: sites.able:1200:214 integer overflow\nnote: sites.able:2404:9 called from here\n"
	if got := jarFailure(t, jar); got != want {
		t.Fatalf("output %q, want %q", got, want)
	}
}
