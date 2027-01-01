package graal

import "testing"

func TestLocalVersionsKeepTypedValuesAndAliases(t *testing.T) {
	source := `struct Box {value:i32};struct Stop {};impl Error for Stop {fn message(self:Self)->String {"stop"};fn cause(self:Self)->?Error {nil}}
fn change(){value:=Stop {};print(!value);value=11;print(value+2);value="now";value}
fn assigned()->i32 {x:=Stop {};x=4}
fn choose(flag:bool)->!i32 {x:=Stop {};if flag {return x};x=11;x}
fn main(){print(change());first:=Box {value:3};value:=first;print(value.value);value="text";print(value);print(first.value);n:=1_i64;n=2;print(n match {case _:i64=>"wide",case _=>"wrong"});print(assigned());element:=1;values:=[element,2];element="after";print(values[0]!);print(values[1]!);print(element);print(choose(false)!);print(choose(true) or {err=>print(err.message());-1})}`
	want := "false\n13\nnow\n3\ntext\n3\nwide\n4\n1\n2\nafter\n11\nstop\n-1\n"
	if got := runJar(t, graalJava(t), compileJar(t, "local_versions.able", source)); got != want {
		t.Fatalf("local versions: %q, want %q", got, want)
	}
}

func TestLocalVersionsSharedTruthinessFixture(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/06_11_truthiness_boolean_context/main.able", "bang_nil true\nbang_zero false\nbang_void false\nbang_err false\nand_false false\nand_nil nil\nand_zero 7\nand_err 7\nor_false 9\nor_nil 9\nor_zero 0\nor_err division by zero\nopt falsy\nopt2 truthy\nproblem truthy\nproblem2 falsy\n")
}

func TestLocalVersionsInferEachReturnEdge(t *testing.T) {
	source := `struct Stop {};impl Error for Stop {fn message(self:Self)->String {"stop"};fn cause(self:Self)->?Error {nil}}
fn choose(flag:bool){x:=Stop {};if flag {return x};x=11;x}
fn mixed(flag:bool){x:="before";if flag {return x};x=17;x}
fn in_loop(flag:bool){x:=Stop {};while flag {return x};x=23;x}
fn generic<T>(flag:bool,initial:T){x:=initial;if flag {return x};x="after";x}
fn stages(flag:i32){x:=Stop {};if flag==0 {return x};x=41;if flag==1 {return x};x="last";x}
fn make(){fn(flag:bool){x:=Stop {};if flag {return x};x=29;x}}
fn widths(flag:bool){x:=7_i64;if flag {return x};x="last";x}
fn main(){print(choose(false)!);print(choose(true) or {err=>err.message()});print(mixed(true));print(mixed(false));print(in_loop(false)!);print(in_loop(true) or {err=>err.message()});print(generic(true,31));print(generic(false,31));print(stages(0) or {err=>err.message()});print(stages(1));print(stages(2));read:=make();print(read(false)!);print(read(true) or {err=>err.message()});print(widths(true) match {case _:i64=>"i64",case _=>"wrong"})}`
	want := "11\nstop\nbefore\n17\n23\nstop\n31\nafter\nstop\n41\nlast\n29\nstop\ni64\n"
	if got := runJar(t, graalJava(t), compileJar(t, "local_return_versions.able", source)); got != want {
		t.Fatalf("return edge versions: %q, want %q", got, want)
	}
}
