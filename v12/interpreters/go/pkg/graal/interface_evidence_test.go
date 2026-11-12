package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func parameterizedProofPackage(t *testing.T, contracts, main string) string {
	t.Helper()
	files := map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
interface Read Value:Score for Self {
 fn get(self:Self)->Value
 fn scored(self:Self)->i64 {self.get().score()}
}
struct Box Item {value:Item}
impl Read Item for Box Item where Item:Score {fn get(self:Self)->Item {self.value}}
` + contracts,
		"values.able": `package values
struct Key {value:i64}`,
		"main.able": `package main
import collisions.a.{make::a}
import collisions.b.{make::b}
` + main,
	}
	for _, name := range []string{"a", "b"} {
		formula := "self.value"
		if name == "b" {
			formula = "100_i64+self.value"
		}
		files[name+".able"] = "package " + name + "\n" + `import collisions.contracts.{Score,Read,Box}
import collisions.values.{Key}
private impl Score for Key {fn score(self:Self)->i64 {` + formula + `}}
fn make()->Read Key {Box {value:Key {value:7_i64}}}`
	}
	return writeReexportPackage(t, files)
}

func TestParameterizedInterfaceDefaultKeepsPrivateArgumentEvidence(t *testing.T) {
	for _, body := range []string{
		`fn main() {print(a().scored());print(b().scored());print(a().scored());print(b().scored())}`,
		`fn main() {print(b().scored());print(a().scored());print(b().scored());print(a().scored())}`,
	} {
		entry := parameterizedProofPackage(t, "", `import collisions.contracts.{Score}
import collisions.values.{Key}
impl Score for Key {fn score(self:Self)->i64 {999_i64}}
`+body)
		expected := "7\n107\n7\n107\n"
		if strings.HasPrefix(body, "fn main() {print(b().scored());") {
			expected = "107\n7\n107\n7\n"
		}
		runImplementationEntry(t, entry, expected)
	}
}

func TestParameterizedInterfaceResultsAndGenericSlotsKeepPrivateEvidence(t *testing.T) {
	entry := parameterizedProofPackage(t, "", `import collisions.contracts.{Score}
import collisions.values.{Key}
impl Score for Key {fn score(self:Self)->i64 {999_i64}}
fn main() {
 left:=a();right:=b()
 print(left.get().score());print(right.get().score())
 print(left.generic_score(true));print(right.generic_score("item"))
 print(left.generic_value(false).score());print(right.generic_value(3_i64).score())
 f:=left.scored;g:=right.scored;print(f());print(g())
 print(left.shadow(true));print(right.shadow("text"))
}`)
	path := filepath.Join(filepath.Dir(entry), "contracts.able")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Replace(string(source), ` fn scored(self:Self)->i64 {self.get().score()}`, ` fn scored(self:Self)->i64 {self.get().score()}
 fn generic_score<U>(self:Self,value:U)->i64 {self.get().score()}
 fn generic_value<U>(self:Self,value:U)->Value {self.get()}
 fn shadow<Value>(self:Self,value:Value)->Value {value}`, 1)
	writeImplementationVariant(t, entry, "contracts.able", body)
	runImplementationEntry(t, entry, "7\n107\n7\n107\n7\n107\n7\n107\ntrue\ntext\n")
}

func TestParameterizedInterfaceCacheDoesNotAuthorizeMissingArgumentProof(t *testing.T) {
	entry := parameterizedProofPackage(t, "", `import collisions.contracts.{Read}
import collisions.values.{Key}
struct Fresh {}
impl Read Key for Fresh {fn get(self:Self)->Key {Key {value:9_i64}}}
fn main() {_ = a();_ = b();_ = Fresh {}}`)
	path := filepath.Join(filepath.Dir(entry), "contracts.able")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeImplementationVariant(t, entry, "contracts.able", strings.Replace(string(body), ` fn scored(self:Self)->i64 {self.get().score()}`, "", 1))
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("cached interface must not supply a private argument proof: %v", err)
	}
}

func TestParameterizedInterfaceFreshCallerKeepsItsOwnArgumentProof(t *testing.T) {
	entry := parameterizedProofPackage(t, "", `import collisions.contracts.{Score,Read}
import collisions.values.{Key}
impl Score for Key {fn score(self:Self)->i64 {999_i64}}
struct Fresh {}
impl Read Key for Fresh {fn get(self:Self)->Key {Key {value:9_i64}}}
fn main() {print(a().scored());print(Fresh {}.scored());print(b().scored());print(Fresh {}.get().score())}`)
	runImplementationEntry(t, entry, "7\n999\n107\n999\n")
}

func TestParameterizedInterfaceAliasKeepsArgumentEvidence(t *testing.T) {
	entry := parameterizedProofPackage(t, "", `fn main() {print(a().get().score());print(b().get().score())}`)
	path := filepath.Join(filepath.Dir(entry), "contracts.able")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	source := strings.Replace(string(body), "impl Read Item for Box Item", "type Lens A = Read A\nimpl Lens Item for Box Item", 1)
	writeImplementationVariant(t, entry, "contracts.able", source)
	for _, name := range []string{"a", "b"} {
		path := filepath.Join(filepath.Dir(entry), name+".able")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		source := strings.Replace(string(body), "{Score,Read,Box}", "{Score,Lens,Box}", 1)
		source = strings.Replace(source, "->Read Key", "->Lens Key", 1)
		writeImplementationVariant(t, entry, name+".able", source)
	}
	runImplementationEntry(t, entry, "7\n107\n")
}

func TestParameterizedInterfaceArrayRetainsCapturedDefaultAndGenericSlots(t *testing.T) {
	entry := parameterizedProofPackage(t, "", `fn main() {
 views:=[a(),b()]
 for view in views {print(view.scored());print(view.generic_score(true))}
 }`)
	path := filepath.Join(filepath.Dir(entry), "contracts.able")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	source := strings.Replace(string(body), ` fn scored(self:Self)->i64 {self.get().score()}`, ` fn scored(self:Self)->i64 {self.get().score()}
 fn generic_score<U>(self:Self,value:U)->i64 {self.get().score()}`, 1)
	writeImplementationVariant(t, entry, "contracts.able", source)
	runImplementationEntry(t, entry, "7\n7\n107\n107\n")
}

func TestParameterizedInterfaceInheritedSlotsAndSelfReturnsKeepEvidence(t *testing.T) {
	entry := parameterizedProofPackage(t, `
interface More Element:Score for Self: Read Element {
 fn twice(self:Self)->i64 {self.scored()+self.scored()}
 fn same(self:Self)->Self {self}
 fn generic_score<U>(self:Self,item:U)->i64 {self.get().score()}
}
impl More Item for Box Item where Item:Score {}
`, `fn main() {
 left:=a();right:=b()
 print(left.same().twice());print(right.same().twice())
 print(left.generic_score(3_i64));print(right.generic_score(true))
 print(left.get().score());print(right.get().score())
 }`)
	for _, name := range []string{"a", "b"} {
		path := filepath.Join(filepath.Dir(entry), name+".able")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		source := strings.Replace(string(body), "{Score,Read,Box}", "{Score,More,Box}", 1)
		source = strings.Replace(source, "->Read Key", "->More Key", 1)
		writeImplementationVariant(t, entry, name+".able", source)
	}
	runImplementationEntry(t, entry, "14\n214\n7\n107\n7\n107\n")
}

func TestParameterizedInterfaceArgumentsSurviveGenericFunctionAndFields(t *testing.T) {
	entry := parameterizedProofPackage(t, `
fn pass<U:Score>(value:Read U)->Read U {value}
struct Holder T {value:T}
fn hold<T>(value:T)->Holder T {Holder {value:value}}
`, `import collisions.contracts.{pass,hold}
fn main() {
 left:=hold(pass(a()));right:=hold(pass(b()))
 print(left.value.scored());print(right.value.scored())
 print(left.value.get().score());print(right.value.get().score())
}`)
	runImplementationEntry(t, entry, "7\n107\n7\n107\n")
}

func TestParameterizedInterfaceSharedFixture(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	entry, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "10_27_parameterized_interface_evidence", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "14\n18\n14\n18\n14\n18\n")
}
