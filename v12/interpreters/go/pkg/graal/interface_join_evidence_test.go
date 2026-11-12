package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func commonInterfaceProofEntry(t *testing.T, body string, bounded bool) string {
	t.Helper()
	contracts := `package contracts
interface Score for T {fn score(self:Self)->i64}
interface Extra for T {fn extra(self:Self)->bool}
interface Read Value:Score for Self {
 fn get(self:Self)->Value
 fn scored(self:Self)->i64 {self.get().score()}
}
struct Box Item {value:Item}
impl Read Item for Box Item where Item:Score {fn get(self:Self)->Item {self.value}}
fn scored<T:Score>(value:T)->T {value}
fn extra<T:Extra>(value:T)->T {value}
fn lens<T:Score>(value:T)->Read T {Box {value:value}}`
	if bounded {
		contracts = strings.ReplaceAll(contracts, "Value:Score", "Value:Score+Extra")
		contracts = strings.ReplaceAll(contracts, "where Item:Score", "where Item:Score+Extra")
		contracts = strings.ReplaceAll(contracts, "fn lens<T:Score>", "fn lens<T:Score+Extra>")
		contracts = strings.Replace(contracts, ` fn scored(self:Self)->i64 {self.get().score()}`, ` fn scored(self:Self)->i64 {self.get().score()}
 fn packet(self:Self)->Packet Value {Packet {value:self.get()}}
 fn generic_packet<U>(self:Self,item:U)->Packet Value {Packet {value:self.get()}}
 fn extra_value(self:Self)->bool {self.get().extra()}`, 1)
		contracts += `
struct Packet T where T:Extra {value:T}
fn read<T:Score+Extra>(value:T)->i64 {value.score()}
`
	}
	return writeReexportPackage(t, map[string]string{
		"contracts.able": contracts,
		"values.able": `package values
struct Key {value:i64}`,
		"a.able": `package a
import collisions.contracts.{Score,Extra,scored,extra,lens}
import collisions.values.{Key}
private impl Score for Key {fn score(self:Self)->i64 {self.value}}
private impl Extra for Key {fn extra(self:Self)->bool {true}}
fn key() {scored(Key {value:7_i64})}
fn view() {lens(extra(key()))}`,
		"b.able": `package b
import collisions.contracts.{Extra,extra,lens}
import collisions.a.{key}
import collisions.values.{Key}
private impl Extra for Key {fn extra(self:Self)->bool {false}}
fn view() {lens(extra(key()))}`,
		"main.able": `package main
import collisions.a.{view::a}
import collisions.b.{view::b}
` + body,
	})
}

func TestJoinedInterfacesKeepCommonPrivateArgumentProof(t *testing.T) {
	for _, views := range []string{"a(),b()", "a(),b(),a()", "b(),a(),b()"} {
		t.Run(views, func(t *testing.T) {
			entry := commonInterfaceProofEntry(t, `fn main() {views:=[`+views+`];for view in views {print(view.get().score())}}`, false)
			runImplementationEntry(t, entry, strings.Repeat("7\n", strings.Count(views, ",")+1))
		})
	}
}

func TestJoinedInterfacesKeepInheritedOpaqueObligations(t *testing.T) {
	entry := commonInterfaceProofEntry(t, `import collisions.contracts.{Flag}
import collisions.values.{Key}
impl Flag for Key {fn flag(self:Self)->bool {true}}
fn main() {views:=[a(),b()];for view in views {print(view.get().flag())}}`, true)
	dir := filepath.Dir(entry)
	path := filepath.Join(dir, "contracts.able")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Replace(string(source), "interface Extra for T {", "interface Flag for T {fn flag(self:Self)->bool}\ninterface Extra for T : Flag {", 1)
	writeImplementationVariant(t, entry, "contracts.able", body)
	for _, name := range []string{"a.able", "b.able"} {
		source, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		body := strings.Replace(string(source), "fn extra(self:Self)->bool {", "fn flag(self:Self)->bool {false};fn extra(self:Self)->bool {", 1)
		writeImplementationVariant(t, entry, name, body)
	}
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "flag needs runtime dispatch") {
		t.Fatalf("a join lost its inherited obligation and chose the consumer: %v", err)
	}
}

func TestJoinedInterfacesRetainOpaqueObligationsForNominalResults(t *testing.T) {
	entry := commonInterfaceProofEntry(t, `import collisions.contracts.{read}
fn main() {
 views:=[a(),b()]
 for view in views {
  print(view.packet().value.score())
  print(view.generic_packet(true).value.score())
  print(read(view.get()))
  print(view.extra_value())
 }
}`, true)
	runImplementationEntry(t, entry, "7\n7\n7\ntrue\n7\n7\n7\nfalse\n")
}

func TestJoinedInterfacesDoNotChooseConsumerProofForHiddenObligation(t *testing.T) {
	entry := commonInterfaceProofEntry(t, `import collisions.contracts.{Extra}
import collisions.values.{Key}
impl Extra for Key {fn extra(self:Self)->bool {true}}
fn main() {views:=[a(),b()];for view in views {print(view.get().extra())}}`, true)
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "extra") {
		t.Fatalf("unselected captured Extra must not become the consumer's implementation: %v", err)
	}
}

func TestJoinedInterfaceBranchAndBoundMethodsKeepCommonProof(t *testing.T) {
	entry := commonInterfaceProofEntry(t, `fn main() {
 first:=if true {a()} else {b()}
 second:=if false {a()} else {b()}
 left:=first.get;right:=second.get
 print(left().score());print(right().score())
}`, false)
	runImplementationEntry(t, entry, "7\n7\n")
}

func TestJoinedInterfacesRejectNarrowingAnOpaqueProof(t *testing.T) {
	entry := commonInterfaceProofEntry(t, `import collisions.contracts.{Score,Extra,Read}
import collisions.values.{Key}
impl Score for Key {fn score(self:Self)->i64 {999_i64}}
impl Extra for Key {fn extra(self:Self)->bool {true}}
fn main() {
 views:=[a(),b()]
 for view in views { narrowed:Read Key:=view;print(narrowed.get().extra()) }
}`, true)
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "joined captured proof") {
		t.Fatalf("a consumer annotation narrowed an unknown captured proof: %v", err)
	}
}

func TestJoinedInterfacesProjectOnlyRequestedMetadata(t *testing.T) {
	entry := commonInterfaceProofEntry(t, `fn main() {views:=[a(),b()];for view in views {print(view.scored())}}`, false)
	// An unused method has a bounded nominal result; constructing its ABI must
	// not require either concrete Extra implementation after the argument join.
	path := filepath.Join(filepath.Dir(entry), "contracts.able")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Replace(string(source), ` fn scored(self:Self)->i64 {self.get().score()}`, ` fn scored(self:Self)->i64 {self.get().score()}
 fn packet(self:Self)->Packet Value {Packet {value:self.get()}}`, 1)
	body = strings.ReplaceAll(body, "Value:Score", "Value:Score+Extra")
	body = strings.ReplaceAll(body, "where Item:Score", "where Item:Score+Extra")
	body = strings.ReplaceAll(body, "fn lens<T:Score>", "fn lens<T:Score+Extra>")
	body += "\nstruct Packet T where T:Extra {value:T}\n"
	writeImplementationVariant(t, entry, "contracts.able", body)
	runImplementationEntry(t, entry, "7\n7\n")
}
