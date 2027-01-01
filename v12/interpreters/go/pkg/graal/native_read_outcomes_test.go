package graal

import "testing"

func TestNativeReadOutcomesAreInspectableValues(t *testing.T) {
	source := `fn describe(value:!i64)->String {value match {case number:i64=>` + "`" + `value ${number}` + "`" + `,case error:Error=>error.message()}}
 fn heap(values:Array i64,index:i64)->!i64 {values[index]}
 fn local(index:i64)->!i64 {values:Array i64:=[2,4,6,8];values[index]}
 fn propagated(index:i64)->!i64 {values:Array i64:=[2,4,6,8];values[index]!}
 fn main(){print(describe(heap([7],0)));print(describe(heap([7],9)));print(describe(local(-1)));print(describe(local(2)));print(describe(propagated(9)));print(100_i64+(heap([7],9) or {-1_i64}));print(describe(heap([7],4294967296_i64)))}`
	want := "value 7\nindex 9 out of bounds for length 1\nindex -1 out of bounds for length 4\nvalue 6\nindex 9 out of bounds for length 4\n99\nindex 4294967296 out of bounds for length 1\n"
	if got := runJar(t, graalJava(t), compileJar(t, "native_read_outcomes.able", source)); got != want {
		t.Fatalf("native index outcomes: %q, want %q", got, want)
	}
}

func TestNativeReadOutcomeCompoundStopsAtGetterError(t *testing.T) {
	source := `fn rhs()->i64 {print("rhs");3_i64}
 fn update(values:Array i64,key:i64) {values[key]+=rhs()}
 fn main(){values:Array i64:=[7];print(update(values,0_i64) or {-1_i64});print(values[0] or {-1_i64});print(update(values,99_i64) or {error=>error.message()});print(values[0] or {-1_i64})}`
	want := "rhs\n10\n10\nrhs\nindex 99 out of bounds for length 1\n10\n"
	if got := runJar(t, graalJava(t), compileJar(t, "native_compound_getter_outcome.able", source)); got != want {
		t.Fatalf("native compound getter: %q, want %q", got, want)
	}
}

func TestNativeReadOutcomesPreserveNestedPayloadsAndOperandErrors(t *testing.T) {
	source := `struct Problem {message:String}
 impl Error for Problem {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
 fn nested(index:i64)->!(!(?i64)) {values:Array (!(?i64)):=[nil,Problem {message:"payload"},8_i64];values[index]}
 fn label(value:!(!(?i64)))->String {value match {case nil=>"nil",case n:i64=>` + "`" + `number ${n}` + "`" + `,case error:Error=>error.message()}}
 fn receiver()->Array i64 {raise "receiver"}
 fn key()->i64 {raise "key"}
 fn main(){print(label(nested(0)));print(label(nested(1)));print(label(nested(2)));print(label(nested(9)));do {receiver()[0];print("bad")} rescue {case error=>print("receiver raised")};values:Array i64:=[7];do {values[key()];print("bad")} rescue {case error=>print("key raised")}}`
	want := "nil\npayload\nnumber 8\nindex 9 out of bounds for length 3\nreceiver raised\nkey raised\n"
	if got := runJar(t, graalJava(t), compileJar(t, "native_nested_read_outcomes.able", source)); got != want {
		t.Fatalf("nested index outcomes: %q, want %q", got, want)
	}
}

func TestNativeReadOutcomeWritesReturnRHSAndSetterErrors(t *testing.T) {
	source := `fn write(values:Array i64,key:i64,n:i64)->!i64 {values[key]=n}
 fn main(){values:Array i64:=[7];print(write(values,0,9));print(write(values,9,12) or {error=>error.message()});(values[99]=12_i64) or {};print(values[0] or {-1_i64})}`
	want := "9\nindex 9 out of bounds for length 1\n9\n"
	if got := runJar(t, graalJava(t), compileJar(t, "native_write_outcomes.able", source)); got != want {
		t.Fatalf("native write outcomes: %q, want %q", got, want)
	}
}
func TestNativeReadOutcomeSharedAssignmentFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/11_02_native_index_assignment_results/main.able", "8\nindex 99 out of bounds for length 1\nrhs\nreceiver\nkey\n11\nrhs\nreceiver\nkey\nindex 99 out of bounds for length 1\n11\n")
}

func TestNativeReadOutcomeAssignmentHandlerGroupingSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_assignment_handler_grouping/main.able", "41\nnil\n42\n8\n12\nindex 9 out of bounds for length 1\n8\n13\nindex 9 out of bounds for length 1\n8\n")
}
