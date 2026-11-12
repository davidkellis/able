package graal

import (
	"strings"
	"testing"
)

func TestDynamicGlobalsRetainNominalGenerations(t *testing.T) {
	cases := []struct{ name, source, want string }{
		{"fields", `
  p:=dyn.def_package("retired.fields")!
  p.def("struct Box {value:i64};item:=Box {value:7_i64};alias:=item;fn old()->i64 {item.value}")!
  dynimport retired.fields.{old}
  print(old())
  p.def("struct Box {value:String};fn current()->String {Box {value:\"new\"}.value}")!
  p.def("fn read()->i64 {item.value};fn write(n:i64)->i64 {alias.value=n;item.value}")!
  dynimport retired.fields.{read,write,current}
  print(read());print(current());print(write(19_i64));print(old());print(read())
  p.def("struct Box {value:bool};fn current()->bool {Box {value:true}.value}")!
  p.def("fn read()->i64 {alias.value}")!
  print(read());print(current())
`, "7\n7\nnew\n19\n19\n19\n19\ntrue\n"},
		{"generic_nested", `
  p:=dyn.def_package("retired.nested")!
  p.def("struct Box T {value:T};struct Outer {box:Box i64};item:=Outer {box:Box {value:11_i64}};items:=[item.box];callback:=fn()->Box i64 {item.box}")!
  p.def("struct Box T {changed:T};struct Outer {changed:String}")!
  p.def("fn read()->i64 {a:=items[0] or {err=>raise err};b:=callback();item.box.value+a.value+b.value};fn write()->i64 {item.box.value=13_i64}")!
  dynimport retired.nested.{read,write}
  print(read());print(write());print(read())
`, "33\n13\n39\n"},
		{"recursive", `
  p:=dyn.def_package("retired.recursive")!
  p.def("struct Node {value:i64,next:?Node};tail:=Node {value:17_i64,next:nil};head:=Node {value:3_i64,next:tail}")!
  p.def("struct Node {value:String}")!
  p.def("fn read()->i64 {next:=head.next or {err=>raise err};head.value+next.value};fn update()->i64 {tail.value=23_i64}")!
  dynimport retired.recursive.{read,update}
  print(read());print(update());print(read())
`, "20\n23\n26\n"},
		{"positional", `
  p:=dyn.def_package("retired.positional")!
  p.def("struct Pair {i64,String};pair:=Pair {7_i64,\"old\"}")!
  p.def("struct Pair {bool}")!
  p.def("fn show()->void {print(pair.0);print(pair.1)};fn update()->i64 {pair.0=29_i64}")!
  dynimport retired.positional.{show,update}
  show();print(update());show()
`, "7\nold\n29\n29\nold\n"},
		{"task", `
  p:=dyn.def_package("retired.task")!
  p.def("struct Box {value:i64};item:=Box {value:31_i64};task:=spawn {item}")!
  p.def("struct Box {value:String}")!
  p.def("fn read()->i64 {(task.value() or {err=>raise err}).value};fn write()->i64 {item.value=37_i64}")!
  dynimport retired.task.{read,write}
  print(read());print(write());print(read())
`, "31\n37\n37\n"},
		{"rollback", `
  p:=dyn.def_package("retired.rollback")!
  p.def("struct Box {value:i64};item:=Box {value:41_i64};fn old()->i64 {item.value}")!
  p.def("struct Box {value:String};bad:i64:=1_i64//0_i64") match {case _:Error=>print("failed"),case _=>print("wrong")}
  p.def("fn read()->i64 {item.value};fn current()->i64 {Box {value:43_i64}.value}")!
  dynimport retired.rollback.{old,read,current}
  print(old());print(read());print(current())
`, "failed\n41\n41\n43\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			if got := runJar(t, graalJava(t), compileJar(t, "retired_"+tc.name+".able", "fn main() {"+tc.source+"}")); got != tc.want {
				t.Fatalf("retired nominal: got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDynamicSourceGlobalsRetainNominalGenerations(t *testing.T) {
	entry := sourcePackageEntry(t, `fn main() {
  p:=dyn.package("sourced.types")!
  p.def("struct Box {value:String}")!
  p.def("fn read()->i64 {item.value}")!
  dynimport sourced.types.{read}
  print(read())
}`, map[string]string{"types.able": "package types\nstruct Box {value:i64}\nitem:=Box {value:53_i64}"})
	runImplementationEntry(t, entry, "53\n")
}

func TestDynamicSourceGenericGlobalKeepsOriginalCarrier(t *testing.T) {
	entry := sourcePackageEntry(t, `fn main() {
  p:=dyn.package("sourced.types")!
  p.def("fn read()->i64 {item.value};fn take(value:Box i64)->i64 {value.value};fn call()->i64 {take(item)}")!
  dynimport sourced.types.{read,call}
  print(read());print(call())
}`, map[string]string{"types.able": "package types\nstruct Box T {value:T}\nitem:=Box {value:59_i64}"})
	runImplementationEntry(t, entry, "59\n59\n")
}

func TestDynamicSourceCallableKeepsNominalCarrierWithoutGlobals(t *testing.T) {
	entry := sourcePackageEntry(t, `fn main() {
  p:=dyn.package("sourced.types")!
  dynimport sourced.types.{make,read}
  item:=make()
  p.def("fn bump(value:Box i64)->i64 {value.value+=1_i64;value.value}")!
  dynimport sourced.types.{bump}
  print(bump(item));print(read(item))
}`, map[string]string{"types.able": "package types\nstruct Box T {value:T}\nfn make()->Box i64 {Box {value:61_i64}}\nfn read(value:Box i64)->i64 {value.value}"})
	runImplementationEntry(t, entry, "62\n62\n")
}

func TestDynamicNominalSnapshotKeepsOnlyReachableGraphs(t *testing.T) {
	resetCompileState()
	previous := compilingDynamicGlobals
	defer func() { compilingDynamicGlobals = previous }()
	compilingDynamicGlobals = &dynamicGlobalContext{nominals: map[string]dynamicNominalLayout{}}
	first := &structLayout{name: "First", className: "able/prog/S_first", declaration: "first.able"}
	second := &structLayout{name: "Second", className: "able/prog/S_second", declaration: "second.able"}
	unused := &structLayout{name: "Unused", className: "able/prog/S_unused", declaration: "unused.able"}
	allStructs[first.className], allStructs[second.className], allStructs[unused.className] = first, second, unused
	first.fields = []structField{{name: "next", typ: valType{kind: kindStruct, class: second.className}}}
	second.fields = []structField{{name: "next", typ: valType{kind: kindStruct, class: first.className}}}
	wire := describeDynamicGlobalType(valType{kind: kindStruct, class: first.className})
	globals := map[string]dynamicGlobal{"root": {Type: wire}}
	records := saveDynamicNominals(globals)
	if len(records) != 2 {
		t.Fatalf("reachable graph: %v", records)
	}
	state, err := decodeDynamicDeclarations(encodeDynamicDeclarations(dynamicDeclarationState{globals: globals, nominals: records}))
	if err != nil || len(state.nominals) != 2 {
		t.Fatalf("graph roundtrip: %v, %v", state.nominals, err)
	}
	resetCompileState()
	compilingDynamicGlobals.nominals = state.nominals
	scope := &pkgScope{structs: map[string]*structLayout{}, ifaces: map[string]*ifaceLayout{}}
	if _, err := wire.restore(scope); err != nil || len(allStructs) != 2 {
		t.Fatalf("recursive restoration: %v, %v", allStructs, err)
	}
	if records := saveDynamicNominals(nil); len(records) != 0 {
		t.Fatalf("unreachable declarations retained: %v", records)
	}
	bad := wire
	bad.Origin = "different.able"
	if _, err := bad.restore(scope); err == nil {
		t.Fatal("wrong declaration generation was accepted")
	}
}

func TestDynamicNominalSnapshotRejectsMalformedRecords(t *testing.T) {
	for _, record := range []string{"N\t!\te30", "N\tYQ\t!", "N\tYQ\tew", "N\tYQ\te30\nN\tYQ\te30", "P\t!\t", "P\tYQ\t!", "P\tYQ\t\nP\tYQ\t"} {
		if _, err := decodeDynamicDeclarations([]byte(dynamicDeclarationsHeader + "\n" + record + "\n")); err == nil {
			t.Fatalf("malformed record accepted: %q", record)
		}
	}
	if _, err := decodeDynamicDeclarations([]byte("ABLE-JVM-DECLARATIONS-2\n")); err != nil {
		t.Fatalf("preceding envelope rejected: %v", err)
	}
	var out strings.Builder
	encodeDynamicNominals(&out, map[string]dynamicNominalLayout{"z": {Name: "Z"}, "a": {Name: "A"}})
	if !strings.HasPrefix(out.String(), "N\tYQ\t") {
		t.Fatal("nominal metadata ordering is unstable")
	}
}

func TestDynamicNominalPrefixesRetainOnlyCurrentDeclarations(t *testing.T) {
	previous := compilingDynamicGlobals
	defer func() { compilingDynamicGlobals = previous }()
	compilingDynamicGlobals = &dynamicGlobalContext{prefixes: map[string]string{
		"source.able\x00Box": "", "replaced.able\x00Box": "retired", "source.able\x00Other": "other",
	}}
	state := dynamicDeclarationState{declarations: []dynamicDeclaration{{"type:Box", "source.able", "struct Box"}}}
	state.prefixes = saveDynamicPrefixes(state)
	if len(state.prefixes) != 1 {
		t.Fatalf("retired/unused prefix retained: %v", state.prefixes)
	}
	decoded, err := decodeDynamicDeclarations(encodeDynamicDeclarations(state))
	if prefix, found := decoded.prefixes["source.able\x00Box"]; err != nil || !found || prefix != "" {
		t.Fatalf("empty original prefix lost: %v, %v", decoded.prefixes, err)
	}
}
