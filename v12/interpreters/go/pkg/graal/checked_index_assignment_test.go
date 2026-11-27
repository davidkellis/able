package graal

import "testing"

func TestCheckedIndexAssignmentSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_checked_index_assignments/main.able", "raised\n7\nkey\n13\ntrue\nindex 99 out of bounds for length 1\n13\nsetter raised\n7\n")
}

func TestCheckedIndexAssignmentResults(t *testing.T) {
	for _, test := range []struct{ name, body, want string }{
		{"native", `fn run()->void{
 values:Array i64:=[7_i64];alias:=values
 (values[0]="wrong") rescue{case _:MatchError=>print("raised")};print(alias[0])
 print(values[0]=13_i32);print(values[0] match{case _:i64=>true,case _=>false})
 (values[99]=19_i64) or{err=>print(err.message())};print(alias[0])
}`, "raised\n7\n13\ntrue\nindex 99 out of bounds for length 1\n13\n"},
		{"scalar", `fn run()->void{
 values:Array i64:=[7_i64]
 (values[0]="wrong") rescue{case _:MatchError=>print("raised")};print(values[0])
 do{values[0]="wrong"} rescue{case _:MatchError=>void};print(values[0]);print(values[0]=13_i32)
}`, "raised\n7\n7\n13\n"},
		{"prefix", `fn event(n:i64)->i64{print(n);n}
 fn add(a:i64,b:i64,c:i64)->i64{a+b+c}
 fn run()->void{values:Array i64:=[7_i64]
 print(add(event(10),(values[0]="wrong") rescue{case _:MatchError=>3_i64},event(20)))
 results:=[event(30),(values[0]="wrong") rescue{case _:MatchError=>5_i64},event(40)]
 for n in results{print(n)};print(values[0])
}`, "10\n20\n33\n30\n40\n30\n5\n40\n7\n"},
		{"context", `fn run()->void{
 arrays:Array (Array i64):=[[7_i64]];arrays[0]=[];print((arrays[0] or{err=>raise err}).length)
 callbacks:Array (i64->i64):=[fn(n:i64)->i64{n}]
 callbacks[0]=fn(n){n+1_i64};print((callbacks[0] or{err=>raise err})(7_i64))
}`, "0\n8\n"},
		{"range", `fn run()->void{values:Array u8:=[7_u8]
 print(values[0]=255);(values[0]=256) rescue{case _:MatchError=>print("range")}
 (values[0]=7_i32) rescue{case _:MatchError=>print("narrow")};print(values[0])
}`, "255\nrange\nnarrow\n255\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			if got := runJar(t, graalJava(t), compileJar(t, "checked_index.able", checkedAssignmentProgram("indexed_"+test.name, test.body))); got != test.want {
				t.Fatalf("indexed assignment: %q, want %q", got, test.want)
			}
		})
	}
}

func TestOpenIndexAssignmentResults(t *testing.T) {
	for _, test := range []struct{ name, producer, body, want string }{
		{"array", `fn make()->Array i64{[7_i64]}`, `values:=make();alias:=values
 (values[0]="wrong") rescue{case _:MatchError=>print("raised")};print(alias[0])
 print(values[0]=13_i32);print((values[0]=19) match{case _:i64=>true,case _=>false})
 (values[99]=23_i64) or{err=>print(err.message())};print(alias[0])`, "raised\n7\n13\ntrue\nindex 99 out of bounds for length 1\n19\n"},
		{"order", `fn make()->Array i64{[7_i64]}`, `values:=make()
 fn rhs()->i64{print("rhs");13_i64};fn receiver(){print("receiver");values};fn key()->i64{print("key");0_i64}
 print(100_i64+(receiver()[key()]=rhs()));print(values[0])
 (receiver()[key()]="wrong") rescue{case _:MatchError=>print("raised")};print(values[0])`, "rhs\nreceiver\nkey\n113\n13\nreceiver\nkey\nraised\n13\n"},
		{"range", `fn make()->Array u8{[7_u8]}`, `values:=make();print(values[0]=255)
 (values[0]=256) rescue{case _:MatchError=>print("range")};(values[0]=7_i32) rescue{case _:MatchError=>print("narrow")};print(values[0])
 do{values[0_i32 .<< 64_i32]=1_u8}rescue{case _:Error=>print("key raised")}`, "255\nrange\nnarrow\n255\nkey raised\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := dynamicIndexProgram("assign_"+test.name, test.producer, test.body)
			if got := runJar(t, graalJava(t), compileJar(t, "open_index_assignment.able", source)); got != test.want {
				t.Fatalf("open assignment: %q, want %q", got, test.want)
			}
		})
	}
}
