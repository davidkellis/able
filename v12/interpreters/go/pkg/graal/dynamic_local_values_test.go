package graal

import "testing"

func TestDynamicLocalValuesPreserveSnapshots(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("locals.snapshots")!
 p.def("fn read()->String {\"old\"}")!
 dynimport locals.snapshots.{read}
 original:=read();alias:=original
 print(original=="old");print(alias != "changed")
 p.def("fn read()->bool {false}")!
 changed:=read();print(changed==false);print(!changed)
 print(original=="old");print(alias==original)
 p.def("fn read()->u8 {13_u8}")!
 small:=read();print(small match {case _:u8=>true,case _=>false})
 print(small+2);print((small+2) match {case _:u8=>true,case _=>false})
 small+=2_u8;print(small)
 wide:i64:=small;print(wide)
 p.def("fn read()->f32 {1.5_f32}")!
 fraction:=read();print(fraction+0.5_f32)
 print(fraction match {case _:f32=>true,case _=>false})
 p.def("fn read()->void {}")!
 unit:=read();print(unit==void);print(!unit)
 p.def("fn read()->nil {nil}")!
 absent:=read();print(absent==nil);print(!absent)
}`
	want := "true\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\n15\ntrue\n15\n15\n2.0\ntrue\ntrue\nfalse\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_local_snapshots.able", source)); got != want {
		t.Fatalf("stored dynamic values: %q", got)
	}
}

func TestDynamicLocalCapturesObserveRebinding(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("locals.captures")!
 p.def("fn read()->String {\"old\"}")!
 dynimport locals.captures.{read}
 value:=read();copy:=value
 same:=fn()->bool {value=="old"}
 replace:=fn()->void {value=read()}
 print(same());value="new";print(same());print(copy=="old")
 p.def("fn read()->String {\"old\"}")!;replace();print(same())
 do {value="nested"};print(same());print(value)
 p.def("fn read()->i64 {17_i64}")!;replace();print(value);print(value+2_i64)
 count:=0_i32
 while count < 2 {value=read();count+=1}
 print(value==17_i64);print(copy=="old")
}`
	want := "true\nfalse\ntrue\ntrue\nfalse\nnested\n17\n19\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_local_captures.able", source)); got != want {
		t.Fatalf("dynamic captured values: %q", got)
	}
}

func TestDynamicValueOperatorsUsePrimitiveRules(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("locals.operators")!
 p.def("fn left()->i8 {-7_i8};fn right()->u16 {3_u16}")!
 dynimport locals.operators.{left,right}
 a:=left();b:=right()
 print(a+b);print(a-b);print(a*b);print(a/b)
 print(a//b);print(a%b);pair:=a/%b;view:DivMod i32:=pair;print(view.quotient);print(view.remainder)
 print(-a);print(.~b);print(b .<< 2_i32);print(b .>> 1_i32)
 print(b .& 1_u16);print(b .| 4_u16);print(b .^ 1_u16)
 print(b^2_u16)
 p.def("fn left()->String {\"first\"};fn right()->String {\"second\"}")!
 text:=left();other:=right();print(text+other);print("before:"+text)
 p.def("fn left()->u128 {340282366920938463463374607431768211455_u128};fn right()->u128 {1_u128}")!
 big:=left();one:=right();print(big-one);print(big .>> 127_u32)
}`
	want := "-4\n-10\n-21\n-2.3333333333333335\n-3\n2\n-3\n2\n7\n65532\n12\n1\n1\n7\n2\n9\nfirstsecond\nbefore:first\n340282366920938463463374607431768211454\n1\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_value_operators.able", source)); got != want {
		t.Fatalf("dynamic primitive operators: %q", got)
	}
}

func TestDynamicLocalFutureStorageKeepsHandle(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("locals.futures")!
 p.def("import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->Future i64 {spawn {gate.receive();7_i64}};fn release()->void {gate.send(1)}")!
 dynimport locals.futures.{make,release}
 task:=make();print("stored")
 handle:Future i64:=task
 release();print(task.value()!!==7_i64);print(task.value()!!+2_i64)
 print(handle.status() match {case Resolved=>true,case _=>false});print(task.value()!!==7_i64)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_local_future.able", source)); got != "stored\ntrue\n9\ntrue\ntrue\n" {
		t.Fatalf("stored future handle: %q", got)
	}
}

func TestDynamicLocalFailuresAndRepair(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("locals.failures")!
 p.def("fn read()->u8 {255_u8}")!
 dynimport locals.failures.{read}
 value:=read()
 do {print(value+1)} rescue {case _:Error=>print("overflow")}
 p.def("fn read()->String {\"wrong\"}")!
 value=read()
 do {print(value+1_i64)} rescue {case _:Error=>print("incompatible")}
 p.def("private fn read()->String {\"hidden\"}")!
 do {value=read()} rescue {case _:Error=>print("private unavailable")}
 p.def("fn read()->i64 {19_i64}")!;value=read();print(value+1_i64)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_local_failures.able", source)); got != "overflow\nincompatible\nprivate unavailable\n20\n" {
		t.Fatalf("dynamic failure/repair: %q", got)
	}
}

func TestDynamicLocalArgumentsAndOpenReturns(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("locals.arguments")!
 p.def("fn number()->u8 {13_u8};fn word()->String {\"text\"};fn flag()->bool {false};fn fraction()->f32 {1.5_f32};fn letter()->char {'π'};fn absent()->nil {nil};fn empty()->void {};fn echo(n:u16)->u16 {n};fn wide(n:i128)->i128 {n};fn real(n:f64)->f64 {n};fn text(s:String)->String {s};fn bool_value(b:bool)->bool {b};fn char_value(c:char)->char {c};fn nil_value(n:nil)->bool {n==nil};fn unit_value(u:void)->bool {u==void}")!
 dynimport locals.arguments.{number,word,flag,fraction,letter,absent,empty,echo,wide,real,text,bool_value,char_value,nil_value,unit_value}
 n:=number();s:=word();b:=flag();f:=fraction();c:=letter();a:=absent();u:=empty()
 print(echo(n));print(wide(n));print(real(f));print(text(s));print(bool_value(b))
 print(char_value(c));print(nil_value(a));print(unit_value(u))
 p.def("fn echo(c:char)->char {c}")!
 do {print(echo(n))} rescue {case _:Error=>print("parameter mismatch")}
 p.def("fn echo(n:i64)->i64 {n+1_i64}")!;print(echo(n))
 p.def("fn through(){dynimport locals.arguments.{word};value:=word();value}")!
 dynimport locals.arguments.{through}
 print(through());print(!through())
 p.def("fn word()->bool {false}")!;print(through());print(!through())
}`
	want := "13\n13\n1.5\ntext\nfalse\nπ\ntrue\ntrue\nparameter mismatch\n14\ntext\nfalse\nfalse\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_local_arguments.able", source)); got != want {
		t.Fatalf("dynamic value arguments and returns: %q", got)
	}
}

func TestDynamicLocalCompoundIntoStaticStorage(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("locals.compound")!
 p.def("fn number()->i64 {3_i64};fn small()->i8 {2_i8};fn unsigned()->u8 {5_u8};fn wide()->u64 {5_u64};fn word()->String {\"y\"}")!
 dynimport locals.compound.{number,small,unsigned,wide,word}
 value:=number();total:i64:=10_i64
 total+=value;print(total);total-=value;print(total)
 total*=value;print(total);total%=value;print(total)
 text:=word();prefix:String:="x";prefix+=text;print(prefix)
 tiny:=small();fraction:f32:=1.5_f32;fraction+=tiny;print(fraction)
 fraction/=tiny;print(fraction)
 amount:=unsigned();byte:u8:=250_u8;byte+=amount;print(byte)
 do {byte+=amount} rescue {case _:Error=>print("overflow")}
 total+=amount;print(total);large:=wide()
 do {total+=large} rescue {case _:Error=>print("promotion mismatch")}
}`
	want := "13\n10\n30\n0\nxy\n3.5\n1.75\n255\noverflow\n5\npromotion mismatch\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_local_static_compound.able", source)); got != want {
		t.Fatalf("dynamic compound result conversion: %q", got)
	}
}

func TestDynamicOperatorsKeepNominalCallableContexts(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `calls:=0_i32
interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
struct Box {value:i32}
impl Add ((i32)->i32) i32 for Box {fn add(self:Self,rhs:(i32)->i32)->i32 {rhs(self.value)}}
struct Cell {value:i32}
impl Add ((i32)->i32) Cell for Cell {fn add(self:Self,rhs:(i32)->i32)->Cell {Cell {value:rhs(self.value)}}}
struct NumberBox {value:i64}
impl Add i64 NumberBox for NumberBox {fn add(self:Self,rhs:i64)->NumberBox {calls+=1;NumberBox {value:self.value+rhs}}}
fn keep(value:(i32)->i32)->(i32)->i32 {value}
fn main() {
 print(Box {value:4}+keep({x=>x+7}))
 cell:=Cell {value:3};cell+=keep({x=>x+2});print(cell.value)
 p:=dyn.def_package("locals.nominal_context")!
 p.def("fn number()->i64 {3_i64}")!
 dynimport locals.nominal_context.{number}
 box:=NumberBox {value:4_i64};box+=number();print(box.value)
 value:=number();print((box+value).value)
 p.def("fn number()->String {\"wrong\"}")!;bad:=number()
 do {print((box+bad).value)} rescue {case _:Error=>print("parameter mismatch")}
 print(calls)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_nominal_context.able", source)); got != "11\n5\n7\n10\nparameter mismatch\n2\n" {
		t.Fatalf("nominal operator contexts: %q", got)
	}
}
