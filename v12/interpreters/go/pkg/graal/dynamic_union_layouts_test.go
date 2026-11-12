package graal

import (
	"bytes"
	"testing"
)

func TestDynamicGlobalsRetainUnionGenerations(t *testing.T) {
	cases := []struct{ name, source, want string }{
		{"tags", `
 p:=dyn.def_package("uniongraph.tags")!
 p.def("union Choice = i64 | String;number:Choice:=7_i64;text:Choice:=\"old\";fn old()->i64 {number match {case n:i64=>n,case _=>-1_i64}}")!
 p.def("union Choice = String | i64")!
 p.def("fn read()->void {print(number match {case n:i64=>n,case _=>-1_i64});print(text match {case s:String=>s,case _=>\"wrong\"})};fn current()->Choice {\"current\"}")!
 dynimport uniongraph.tags.{old,read,current}
 print(old());read();print(current())
 p.def("number=11_i64;text=\"changed\"")!
 print(old());read()
`, "7\n7\nold\ncurrent\n11\n11\nchanged\n"},
		{"generic", `
 p:=dyn.def_package("uniongraph.generic")!
 p.def("union Choice T = T | String;number:Choice i64:=13_i64;flag:Choice bool:=false;word:Choice i64:=\"old\"")!
 p.def("union Choice T = bool | T")!
 p.def("fn read()->void {print(number match {case n:i64=>n,case _=>-1_i64});print(flag match {case b:bool=>b,case _=>true});print(word match {case s:String=>s,case _=>\"wrong\"})};fn current()->Choice i64 {17_i64}")!
 dynimport uniongraph.generic.{read,current}
 read();print(current())
 p.def("number=19_i64;word=\"changed\"")!
 read()
`, "13\nfalse\nold\n17\n19\nfalse\nchanged\n"},
		{"nested", `
 p:=dyn.def_package("uniongraph.nested")!
 p.def("struct Box T {value:T};union Choice = Box i64 | String;box:=Box {value:23_i64};item:Choice:=box;items:=[item];task:=spawn {item}")!
 p.def("struct Box T {changed:T};union Choice = bool | String")!
 p.def("fn read()->void {a:=items[0] or {err=>raise err};b:=task.value() or {err=>raise err};print(item match {case {value::n}=>n,case _=>-1_i64});print(a match {case {value::n}=>n,case _=>-1_i64});print(b match {case {value::n}=>n,case _=>-1_i64})};fn update()->i64 {box.value=29_i64}")!
 dynimport uniongraph.nested.{read,update}
 read();print(update());read()
`, "23\n23\n23\n29\n29\n29\n29\n"},
		{"recursive", `
 p:=dyn.def_package("uniongraph.recursive")!
 p.def("union List = nil | Node;struct Node {value:i64,next:List};tail:=Node {value:31_i64,next:nil};head:=Node {value:3_i64,next:tail};item:List:=head")!
 p.def("union List = String | bool;struct Node {value:String}")!
 p.def("fn read()->i64 {item match {case {value::a,next::rest}=>a+(rest match {case {value::b}=>b,case _=>0_i64}),case _=>0_i64}};fn update()->i64 {tail.value=37_i64}")!
 dynimport uniongraph.recursive.{read,update}
 print(read());print(update());print(read())
`, "34\n37\n40\n"},
		{"outcomes", `
 p:=dyn.def_package("uniongraph.outcomes")!
 p.def("union Choice = i64 | String;maybe:?Choice:=41_i64;result:!Choice:=43_i64;callback:=fn()->Choice {47_i64}")!
 p.def("union Choice = bool | String")!
 p.def("fn read()->void {a:=maybe or {err=>raise err};b:=result or {err=>raise err};c:=callback();print(a match {case n:i64=>n,case _=>-1_i64});print(b match {case n:i64=>n,case _=>-1_i64});print(c match {case n:i64=>n,case _=>-1_i64})}")!
 dynimport uniongraph.outcomes.{read}
 read()
`, "41\n43\n47\n"},
		{"rollback", `
 p:=dyn.def_package("uniongraph.rollback")!
 p.def("union Choice = i64 | String;item:Choice:=53_i64")!
 p.def("union Choice = bool | String;bad:i64:=1_i64//0_i64") match {case _:Error=>print("failed"),case _=>print("wrong")}
 p.def("fn read()->i64 {item match {case n:i64=>n,case _=>-1_i64}};fn current()->Choice {59_i64}")!
 dynimport uniongraph.rollback.{read,current}
 print(read());print(current())
`, "failed\n53\n59\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			if got := runJar(t, graalJava(t), compileJar(t, "retired_union_"+tc.name+".able", "fn main(){"+tc.source+"}")); got != tc.want {
				t.Fatalf("retired union: got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDynamicSourceUnionKeepsOriginalCarrierWithoutGlobals(t *testing.T) {
	entry := sourcePackageEntry(t, `fn main() {
 p:=dyn.package("sourced.types")!
 dynimport sourced.types.{make,read}
 item:=make()
 p.def("fn bump(value:Choice (Box i64))->i64 {value match {case box:Box i64=>{box.value+=1_i64;box.value},case _=>-1_i64}}")!
 dynimport sourced.types.{bump}
 print(bump(item));print(read(item))
}`, map[string]string{"types.able": "package types\nstruct Box T {value:T}\nunion Choice T = T | String\nfn make()->Choice (Box i64) {Box {value:61_i64}}\nfn read(value:Choice (Box i64))->i64 {value match {case box:Box i64=>box.value,case _=>-1_i64}}"})
	runImplementationEntry(t, entry, "62\n62\n")
}

func TestDynamicUnionSnapshotRestoresRecursiveVariantGraph(t *testing.T) {
	resetCompileState()
	previous := compilingDynamicGlobals
	defer func() { compilingDynamicGlobals = previous }()
	compilingDynamicGlobals = &dynamicGlobalContext{nominals: map[string]dynamicNominalLayout{}}
	node := &structLayout{declaration: "old.able", name: "Node", className: "able/prog/S_old_Node"}
	list := &unionLayout{source: "old.able", name: "List", className: "able/prog/U_old_List"}
	allStructs[node.className] = node
	registerUnion(list.name, list)
	node.fields = []structField{{name: "value", typ: longType()}, {name: "next", typ: unionType(list)}}
	list.variants = []valType{nilType(), {kind: kindStruct, class: node.className}}
	original, err := emitUnionClass(list)
	if err != nil {
		t.Fatal(err)
	}
	wire := describeDynamicGlobalType(unionType(list))
	globals := map[string]dynamicGlobal{"root": {Type: wire}}
	state, err := decodeDynamicDeclarations(encodeDynamicDeclarations(dynamicDeclarationState{globals: globals, nominals: saveDynamicNominals(globals)}))
	if err != nil || len(state.nominals) != 2 {
		t.Fatalf("recursive graph roundtrip: %v, %v", state.nominals, err)
	}
	resetCompileState()
	compilingDynamicGlobals.nominals = state.nominals
	scope := &pkgScope{structs: map[string]*structLayout{}, ifaces: map[string]*ifaceLayout{}}
	if _, err := wire.restore(scope); err != nil {
		t.Fatal(err)
	}
	if got := patternAlternatives(allStructs[node.className].fields[1].typ); len(got) != 2 {
		t.Fatalf("recursive field lost alternatives: %#v", got)
	}
	restored, err := emitUnionClass(allUnions[list.className])
	if err != nil || !bytes.Equal(original, restored) {
		t.Fatalf("restored class image changed: %v", err)
	}
	if records := saveDynamicNominals(nil); len(records) != 0 {
		t.Fatalf("unreachable union graph retained: %v", records)
	}
}

func TestDynamicUnionSnapshotRejectsIncompatibleStorage(t *testing.T) {
	previous := compilingDynamicGlobals
	defer func() { compilingDynamicGlobals = previous }()
	for _, name := range []string{"kind", "origin", "arity", "duplicate", "void"} {
		t.Run(name, func(t *testing.T) {
			resetCompileState()
			layout := &unionLayout{source: "old.able", name: "Choice", className: "able/prog/U_old_Choice", variants: []valType{longType(), stringType()}}
			registerUnion(layout.name, layout)
			wire := describeDynamicGlobalType(unionType(layout))
			record := describeDynamicUnion(layout)
			switch name {
			case "kind":
				record.Union = false
			case "origin":
				record.Origin = "replacement.able"
			case "arity":
				record.Parameters = []string{"T"}
			case "duplicate":
				record.Variants[1] = record.Variants[0]
			case "void":
				record.Variants[1] = describeDynamicGlobalType(valType{kind: kindVoid})
			}
			resetCompileState()
			compilingDynamicGlobals = &dynamicGlobalContext{nominals: map[string]dynamicNominalLayout{wire.Class: record}}
			scope := &pkgScope{structs: map[string]*structLayout{}, ifaces: map[string]*ifaceLayout{}}
			if _, err := wire.restore(scope); err == nil {
				t.Fatal("incompatible archived layout was accepted")
			}
			if allUnions[wire.Class] != nil {
				t.Fatal("failed restoration published a partial union layout")
			}
		})
	}
}
