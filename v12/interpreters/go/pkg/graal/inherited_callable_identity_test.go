package graal

import (
	"strings"
	"testing"
)

func TestInheritedConcreteMemberReusesSelectedParentTarget(t *testing.T) {
	for _, definitions := range []string{
		`impl Parent for Box{fn read(self:Self)->i32{self.value}};impl Child for Box{}`,
		`impl Child for Box{};impl Parent for Box{fn read(self:Self)->i32{self.value}}`,
	} {
		source := `interface Parent{fn read(self:Self)->i32;fn label(self:Self)->i32{self.read()+1}}
 interface Child for Self:Parent{}
 struct Box{value:i32}
 ` + definitions + `
 fn main()->void{box:=Box{value:7};print(box.read());print(box.label());read:=box.read;box.value=9;print(read());child:Child:=box;print(child.read())}`
		runScopedSource(t, source, "7\n8\n9\n9\n", false)
	}
}
func TestArrayForReusesInheritedProtocolTarget(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/08_01_bytecode_if_indexing/main.able", "9\n3\n8\nsum\n")
}
func TestIndependentInterfaceMethodsRemainAmbiguous(t *testing.T) {
	source := `interface First{fn read(self:Self)->i32};interface Second{fn read(self:Self)->i32};struct Box{value:i32};impl First for Box{fn read(self:Self)->i32{self.value}};impl Second for Box{fn read(self:Self)->i32{self.value}};fn main()->void{print(Box{value:7}.read())}`
	if _, err := compileSource("independent_methods.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("independent methods must remain ambiguous: %v", err)
	}
}
