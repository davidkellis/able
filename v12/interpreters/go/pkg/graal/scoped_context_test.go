package graal

import (
	"encoding/json"
	"testing"
)

func TestScopedCompilerContextKeepsInputMapsIndependent(t *testing.T) {
	oldGlobals, oldDeclarations := compilingDynamicGlobals, dynamicDeclarationContext
	oldImports := incomingDynamicTypeImports
	defer func() {
		compilingDynamicGlobals, dynamicDeclarationContext, incomingDynamicTypeImports = oldGlobals, oldDeclarations, oldImports
	}()
	compilingDynamicGlobals = &dynamicGlobalContext{files: map[string]bool{"unit.able": true}, origins: map[string]string{"count": "first.able"}, prefixes: map[string]string{"first.able\x00Item": "original"}, callables: []string{"advance"}}
	dynamicDeclarationContext = &struct {
		file    string
		origins map[string]string
	}{"unit.able", map[string]string{"type:Item": "first.able"}}
	incomingDynamicTypeImports = &dynamicTypeImportContext{available: map[string]dynamicTypeImport{"api": {"api", "declarations", "imports"}}}
	snapshot := captureScopedCompilerContext()
	if snapshot == nil {
		t.Fatal("no snapshot")
	}
	compilingDynamicGlobals.prefixes["first.able\x00Item"] = "changed"
	dynamicDeclarationContext.origins["type:Item"] = "changed.able"
	incomingDynamicTypeImports.available["api"] = dynamicTypeImport{"api", "changed", ""}
	body, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var restored scopedCompilerContext
	if err := json.Unmarshal(body, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Globals.Prefixes["first.able\x00Item"] != "original" || restored.Origins["type:Item"] != "first.able" || restored.Available["api"].Declarations != "declarations" {
		t.Fatalf("snapshot aliases mutable compiler outputs: %s", body)
	}
}

func TestLateGenericMergedDefinitionKeepsLivePrivateHelpers(t *testing.T) {
	source := `fn main(){
 p:=dyn.def_package("merged.private.state")or{e=>raise e}
 p.def("interface Lens {fn read(self:Self)->i64;fn bump<U>(self:Self,tag:U,amount:i64)->i64 {999_i64}};struct Item {value:i64};count:i64:=do {print(\"setup\");10_i64};private fn advance(amount:i64)->i64 {count+=amount;count};private impl Lens for Item {fn read(self:Self)->i64 {self.value};fn bump<V>(self:Self,tag:V,amount:i64)->i64 {self.value+=advance(amount);self.value}};original:=Item {value:7_i64};fn make()->Lens {original};fn observed()->i64 {count}")or{e=>raise e}
 p.def("fn make()->Lens {original}")or{e=>raise e}
 c:=dyn.def_package("merged.private.consumer")or{e=>raise e}
 c.def("dynimport merged.private.state.{Lens,make};fn advance(amount:i64)->i64 {999_i64};fn later()->i64 {value:Lens:=make();print(value.bump(false,2_i64));value.bump(\"tag\",3_i64)}")or{e=>raise e}
 dynimport merged.private.consumer.{later};print(later())
 dynimport merged.private.state.{observed};print(observed())
 p.def("private fn advance(amount:i64)->i64 {count+=amount.wrapping_mul(2_i64);count}")or{e=>raise e}
 print(later());print(observed())
}`
	runScopedSource(t, source, "setup\n19\n34\n15\n53\n78\n25\n", false)
}

func TestLateGenericMergedDefaultKeepsOriginalLocalCalls(t *testing.T) {
	source := `fn main(){
 p:=dyn.def_package("merged.defaults.state")or{e=>raise e}
 p.def("count:i64:=do {print(\"setup\");0_i64};private fn advance()->i64 {count+=1_i64;count};interface Lens {fn read(self:Self)->i64;fn label<U>(self:Self,tag:U)->i64 {advance()+self.read()}};struct Item {value:i64};private impl Lens for Item {fn read(self:Self)->i64 {self.value}};fn make()->Lens {Item {value:7_i64}};fn observed()->i64 {count}")or{e=>raise e}
 p.def("fn make()->Lens {Item {value:50_i64}}")or{e=>raise e}
 c:=dyn.def_package("merged.defaults.consumer")or{e=>raise e}
 c.def("dynimport merged.defaults.state.{Lens,make};fn advance()->i64 {999_i64};fn later()->i64 {value:Lens:=make();print(value.label(false));value.label(\"tag\")}")or{e=>raise e}
 dynimport merged.defaults.consumer.{later};print(later())
 dynimport merged.defaults.state.{observed};print(observed())
}`
	runScopedSource(t, source, "setup\n51\n52\n2\n", false)
}

func TestLateGenericMergedDynamicHeaderKeepsOriginalScope(t *testing.T) {
	source := `fn main(){
 d:=dyn.def_package("merged.headers.defs")or{e=>raise e}
 d.def("count:i64:=0_i64;private fn advance()->i64 {count+=1_i64;count};interface Lens {fn read(self:Self)->i64;fn label<U>(self:Self,tag:U)->i64 {advance()+self.read()}};fn observed()->i64 {count}")or{e=>raise e}
 p:=dyn.def_package("merged.headers.api")or{e=>raise e}
 p.def("dynimport merged.headers.defs.{Lens};struct Item {value:i64};private impl Lens for Item {fn read(self:Self)->i64 {self.value}};fn make()->Lens {Item {value:7_i64}}")or{e=>raise e}
 p.def("fn make()->Lens {Item {value:50_i64}}")or{e=>raise e}
 c:=dyn.def_package("merged.headers.consumer")or{e=>raise e}
 c.def("dynimport merged.headers.defs.{Lens};dynimport merged.headers.api.{make};fn advance()->i64 {999_i64};fn later()->i64 {value:Lens:=make();print(value.label(false));value.label(\"new\")}")or{e=>raise e}
 dynimport merged.headers.consumer.{later};print(later());dynimport merged.headers.defs.{observed};print(observed())
}`
	runScopedSource(t, source, "51\n52\n2\n", false)
}

func TestLateGenericMergedContextSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/13_58_merged_generic_context/main.able", "setup\n19\n34\n49\n15\n53\n78\n103\n25\n")
}
