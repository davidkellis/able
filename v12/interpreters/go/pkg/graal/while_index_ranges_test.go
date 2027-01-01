package graal

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestIndexRangeLoopEligibility(t *testing.T) {
	for _, tc := range []struct {
		name, declarations, body string
		want                     bool
	}{
		{"unit-counter", "", `while index < count {values[index .& 3_i64]+=index;index+=1_i64}`, true},
		{"ordinary-step", "", `while index < count {values[index .& 1_i64]+=1_i64;index=index+1_i64}`, true},
		{"unbounded-key", "", `while index < count {values[index]+=index;index+=1_i64}`, false},
		{"readonly-capture", `read:=fn(){values};`, `while index < count {values[index]+=index;index+=1_i64}`, false},
		{"mutable-capture", `read:=fn(){values=values;values};`, `while index < count {values[index]+=index;index+=1_i64}`, false},
		{"unsigned-term", "", `while index < count {values[index]+=1_u64;index+=1_i64}`, false},
		{"large-term", "", `while index < count {values[index]+=4294967296_i64;index+=1_i64}`, false},
		{"unsigned-key", "", `while index < count {values[0_u64]+=index;index+=1_i64}`, false},
		{"callback-key", "", `while index < count {values[key()]+=index;index+=1_i64}`, false},
		{"extra-call", "", `while index < count {values[index]+=index;print(index);index+=1_i64}`, false},
		{"non-unit-step", "", `while index < count {values[index]+=index;index+=2_i64}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `fn key()->i64{0_i64};fn run(count:i64)->void{dynimport range.producer.{make};values:=make();index:=0_i64;` + tc.declarations + tc.body + `;void};fn main(){}`
			jar, err := compileSource("index_range_eligibility.able", []byte(source), true)
			if err != nil {
				t.Fatal(err)
			}
			z, err := zip.NewReader(bytes.NewReader(jar), int64(len(jar)))
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range z.File {
				if file.Name != "able/prog/Program.class" {
					continue
				}
				reader, err := file.Open()
				if err != nil {
					t.Fatal(err)
				}
				var code bytes.Buffer
				_, err = code.ReadFrom(reader)
				reader.Close()
				if err != nil {
					t.Fatal(err)
				}
				if got := bytes.Contains(code.Bytes(), []byte(indexRangesClass)) && bytes.Contains(code.Bytes(), []byte("\x00\x05probe")); got != tc.want {
					t.Fatalf("guard emitted=%v, want %v", got, tc.want)
				}
				return
			}
			t.Fatal("missing Program.class")
		})
	}
}

func TestIndexRangeCyclesAndCounterState(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	var body, want strings.Builder
	body.WriteString(`warm:=spawn {0_i64};print(warm.value()!!+0_i64);`)
	want.WriteString("0\n")
	for _, mask := range []int{0, 1, 2, 3, 5, 7, 15} {
		fmt.Fprintf(&body, `fn cycle%d(start:i64,count:i64)->void {values:=make();index:=start;while index < count {values[index .& %d_i64]+=index;index+=1_i64};for key in 0..15 {print(values[key])};print(index);print(index match {case _:i64=>true,case _=>false})};`, mask, mask)
		for _, start := range []int{-1, 0, 1, 8} {
			for _, count := range []int{0, 1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 33, 1023, 1024, 1025, 4097} {
				fmt.Fprintf(&body, "cycle%d(%d_i64,%d_i64);", mask, start, count)
				var cells [16]int
				index := start
				for ; index < count; index++ {
					cells[index&mask] += index
				}
				for _, value := range cells {
					fmt.Fprintln(&want, value)
				}
				fmt.Fprintf(&want, "%d\ntrue\n", index)
			}
		}
	}
	source := dynamicIndexProgram("range_cycles", `fn make()->Array i64{[0_i64,0_i64,0_i64,0_i64,0_i64,0_i64,0_i64,0_i64,0_i64,0_i64,0_i64,0_i64,0_i64,0_i64,0_i64,0_i64]}`, body.String())
	jar := compileJar(t, "index_range_cycles.able", source)
	for _, disabled := range []bool{false, true} {
		if got := runIndexRangeJar(t, jar, disabled); got != want.String() {
			t.Fatalf("disabled=%v cycle/counter output differs: got %d bytes, want %d", disabled, len(got), want.Len())
		}
	}
}

func TestIndexRangeLoopsPreserveCheckedBehavior(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []struct{ name, producer, body, want string }{
		{"aliases", `fn make()->Array i64{[0_i64,0_i64]}`, `values:=make();alias:=values;index:=0_i64;do {while index < 7_i64 {values[index .& 3_i64]+=index;index+=1_i64}} rescue {case e:Error=>print(e.message())};print(alias[0]);print(alias[1]);print(index)`, "index 2 out of bounds for length 2\n0\n1\n2\n"},
		{"bounded-mask", `fn make()->Array i64{[0_i64,0_i64,0_i64,0_i64]}`, `values:=make();alias:=values;index:=0_i64;while index < 9_i64 {values[3_i64 .& index]+=index;index+=1_i64};print(alias[0]);print(alias[1]);print(alias[2]);print(alias[3])`, "12\n6\n8\n10\n"},
		{"large-negative-keys", `fn make()->Array i64{[0_i64]}`, `values:=make();index:=0_i64;do {while index < 3_i64 {values[4294967296_i64]+=index;index+=1_i64}} rescue {case e:Error=>print(e.message())};index=0_i64;do {while index < 3_i64 {values[-1_i64]+=index;index+=1_i64}} rescue {case e:Error=>print(e.message())};print(values[0])`, "index 4294967296 out of bounds for length 1\nindex -1 out of bounds for length 1\n0\n"},
		{"upper-initial-bound", `fn make()->Array i64{[4611686018427387903_i64]}`, `values:=make();index:=0_i64;while index < 3_i64 {values[0]+=4294967295_i64;index+=1_i64};print(values[0])`, "4611686031312289788\n"},
		{"masked-key-error", `fn make()->Array i64{[0_i64,0_i64,0_i64,0_i64]}`, `values:=make();index:=0_i64;do {while index < 4_i64 {values[(index // (2_i64-index)) .& 3_i64]+=1_i64;index+=1_i64}} rescue {case _:Error=>print("key error")};print(values[0]);print(values[1])`, "key error\n1\n1\n"},
		{"custom-indexer", `interface Index K V {fn get(self:Self,key:K)->!V};interface IndexMut K V {fn set(self:Self,key:K,value:V)->!void};struct Box {value:i64};impl Index i64 i64 for Box {fn get(self:Self,key:i64)->!i64 {print("get");self.value}};impl IndexMut i64 i64 for Box {fn set(self:Self,key:i64,value:i64)->!void {print("set");self.value=value;return void}};fn make()->Box {Box {value:0_i64}}`, `values:=make();index:=0_i64;while index < 3_i64 {values[0]+=index;index+=1_i64};print(values.value)`, "get\nset\nget\nset\nget\nset\n3\n"},
		{"empty", `fn make()->Array i64{[]}`, `values:=make();index:=0_i64;do {while index < 7_i64 {values[index]+=index;index+=1_i64}} rescue {case e:Error=>print(e.message())};print(values[0] or {err=>"empty"})`, "index 0 out of bounds for length 0\nempty\n"},
		{"zero-trip", `fn make()->String{"unused"}`, `values:=make();index:=0_i64;while index < 0_i64 {values[index]+=index;index+=1_i64};print("zero")`, "zero\n"},
		{"range-fallback", `fn make()->Array i64{[9223372036854775806_i64]}`, `values:=make();index:=0_i64;do {while index < 4_i64 {values[0]+=index;index+=1_i64}} rescue {case _:OverflowError=>print("overflow")};print(values[0])`, "overflow\n9223372036854775807\n"},
		{"negative-counter", `fn make()->Array i64{[0_i64]}`, `values:=make();index:=-1_i64;while index < 3_i64 {values[0]+=index;index+=1_i64};print(values[0])`, "2\n"},
		{"negative-term", `fn make()->Array i64{[-4611686018427387904_i64]}`, `values:=make();index:=0_i64;while index < 3_i64 {values[0]+=-4294967296_i64;index+=1_i64};print(values[0])`, "-4611686031312289792\n"},
		{"key-error", `fn make()->Array i64{[0_i64]}`, `values:=make();alias:=values;index:=0_i64;do {while index < 4_i64 {values[index // (2_i64-index)]+=1_i64;index+=1_i64}} rescue {case _:Error=>print("key error")};print(alias[0])`, "key error\n1\n"},
		{"unsigned-term", `fn make()->Array i64{[0_i64]}`, `values:=make();index:=0_i64;while index < 1_i64 {do {values[0]+=1_u64} rescue {case _:MatchError=>print("conversion")};index+=1_i64};print(values[0])`, "conversion\n0\n"},
		// A compound write that does not fit raises in dynamic code (spec 5.3).
		{"unhandled-unsigned-term", `fn make()->Array i64{[0_i64]}`, `values:=make();index:=0_i64;do {while index < 1_i64 {values[0]+=1_u64;index+=1_i64}} rescue {case _:MatchError=>print("raised")};print(values[0])`, "raised\n0\n"},
		{"future", `fn make()->Future (Array i64){spawn {[0_i64]}}`, `values:=make().value()!!;index:=0_i64;while index < 3_i64 {values[0]+=index;index+=1_i64};print(values[0])`, "3\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := dynamicIndexProgram("range_"+tc.name, tc.producer, tc.body)
			// Dynamic package paths use identifiers, not hyphenated test names.
			source = strings.ReplaceAll(source, "range_"+tc.name, "range_"+strings.ReplaceAll(tc.name, "-", "_"))
			jar := compileJar(t, "index_range.able", source)
			for _, disabled := range []bool{false, true} {
				if out := runIndexRangeJar(t, jar, disabled); out != tc.want {
					t.Fatalf("disabled=%v: output %q, want %q", disabled, out, tc.want)
				}
			}
		})
	}
}

func runIndexRangeJar(t *testing.T, jar string, disabled bool) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	args := []string{"-Xverify:all"}
	if disabled {
		args = append(args, "-Dable.index.ranges.disabled=true")
	}
	args = append(args, "-jar", jar)
	out, err := exec.CommandContext(ctx, graalJava(t), args...).CombinedOutput()
	if err != nil {
		t.Fatalf("disabled=%v: %v; output %s", disabled, err, out)
	}
	return string(out)
}
