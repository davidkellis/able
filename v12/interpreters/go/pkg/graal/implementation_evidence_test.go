package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func constrainedImplementationPackage(t *testing.T, body string) string {
	t.Helper()
	files := map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
interface Repack for T {fn repack(self:Self)->Self}
struct Missing {}
struct Leaf T {value:T}
union Value T = Missing | Leaf T
struct Envelope T where T:Score {payload:Value T}
fn make<T:Score>(value:T)->Envelope T {Envelope {payload:Leaf {value:value}}}
fn inspect<T:Score>(box:Envelope T)->i64 {box.payload match {case Leaf {value::v}=>v.score(),case _=>0_i64}}
impl Repack for Envelope T where T:Score {fn repack(self:Self)->Self {Envelope {payload:self.payload}}}`,
		"values.able": `package values
struct Key {value:i64}`,
		"main.able": `package main
import collisions.a.{test::a}
import collisions.b.{test::b}
` + body,
	}
	for _, name := range []string{"a", "b"} {
		formula := "self.value"
		if name == "b" {
			formula = "100_i64+self.value"
		}
		files[name+".able"] = "package " + name + "\n" + `import collisions.contracts.{Score,Repack,make,inspect}
import collisions.values.{Key}
private impl Score for Key {fn score(self:Self)->i64 {` + formula + `}}
fn test()->i64 {inspect(make(Key {value:7_i64}).repack())}`
	}
	return writeReexportPackage(t, files)
}

func TestConstrainedImplementationRetainsIndependentPrivateProofs(t *testing.T) {
	for _, body := range []string{
		`fn main() {print(a());print(b());print(a());print(b())}`,
		`fn main() {print(b());print(a());print(b());print(a())}`,
	} {
		entry := constrainedImplementationPackage(t, body)
		compiled, err := compileFile(entry)
		if err != nil {
			t.Fatal(err)
		}
		jar := filepath.Join(t.TempDir(), "private_implementations.jar")
		if err := os.WriteFile(jar, compiled, 0600); err != nil {
			t.Fatal(err)
		}
		want := "7\n107\n7\n107\n"
		if body == `fn main() {print(b());print(a());print(b());print(a())}` {
			want = "107\n7\n107\n7\n"
		}
		if got := runJar(t, graalJava(t), jar); got != want {
			t.Fatalf("private implementation selection: %q, want %q", got, want)
		}
	}
}

func writeImplementationVariant(t *testing.T, entry, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(filepath.Dir(entry), name), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func runImplementationEntry(t *testing.T, entry, expected string) {
	t.Helper()
	compiled, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "implementation.jar")
	if err := os.WriteFile(jar, compiled, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != expected {
		t.Fatalf("implementation result: %q, want %q", got, expected)
	}
}

func TestConstrainedImplementationSharedFixture(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	entry, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "10_27_constrained_implementation_evidence", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "7\n107\n14\n214\n7\n107\n7\n107\n")
}

func TestConstrainedImplementationErasedViewsDefaultsAndGenerics(t *testing.T) {
	entry := constrainedImplementationPackage(t, `fn main() {}`)
	path := filepath.Join(filepath.Dir(entry), "contracts.able")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	contracts := strings.Replace(string(source),
		`interface Repack for T {fn repack(self:Self)->Self}`,
		`interface Repack for T {
 fn repack(self:Self)->Self
 fn read(self:Self)->i64
 fn twice(self:Self)->i64 {self.read()+self.read()}
 fn generic<U>(self:Self,value:U)->i64 {self.read()}
 }`, 1)
	contracts = strings.Replace(contracts,
		`impl Repack for Envelope T where T:Score {fn repack(self:Self)->Self {Envelope {payload:self.payload}}}`,
		`impl Repack for Envelope T where T:Score {
 fn repack(self:Self)->Self {Envelope {payload:self.payload}}
 fn read(self:Self)->i64 {inspect(self)}
 }`, 1)
	writeImplementationVariant(t, entry, "contracts.able", contracts)
	for _, name := range []string{"a", "b"} {
		path := filepath.Join(filepath.Dir(entry), name+".able")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeImplementationVariant(t, entry, name+".able", string(body)+`
fn expose()->Repack {make(Key {value:7_i64})}
`)
	}
	writeImplementationVariant(t, entry, "main.able", `package main
import collisions.a.{expose::a}
import collisions.b.{expose::b}
import collisions.contracts.{Score}
import collisions.values.{Key}
impl Score for Key {fn score(self:Self)->i64 {999_i64}}
fn main() {
 first:=a();second:=b()
 print(first.read());print(second.read())
 print(first.repack().twice());print(second.repack().twice())
 print(first.generic(true));print(second.generic("value"))
}`)
	runImplementationEntry(t, entry, "7\n107\n14\n214\n7\n107\n")
}

func TestConstrainedImplementationDoesNotAuthorizeFreshConsumer(t *testing.T) {
	for _, operation := range []string{
		`print(plain.repack())`,
		`view:Repack:=plain;print(view)`,
	} {
		entry := constrainedImplementationPackage(t, `import collisions.contracts.{Envelope,Leaf,Repack}
import collisions.values.{Key}
fn main() {print(a());print(b());plain:=Envelope {payload:Leaf {value:Key {value:9_i64}}};`+operation+`}`)
		path := filepath.Join(filepath.Dir(entry), "contracts.able")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeImplementationVariant(t, entry, "contracts.able", strings.Replace(string(body), `struct Envelope T where T:Score {payload:Value T}`, `struct Envelope T {payload:Value T}`, 1))
		var diagnostics strings.Builder
		if err := checkCompilerSource(entry, entry, "strict", &diagnostics); err == nil || !strings.Contains(diagnostics.String(), "epack") {
			t.Fatalf("private proof escaped through cached implementation: %s\n%s", operation, &diagnostics)
		}
		// The checker accepts the package without the operation.
		clean, err := os.ReadFile(entry)
		if err != nil {
			t.Fatal(err)
		}
		writeImplementationVariant(t, entry, "main.able", strings.Replace(string(clean), operation, "", 1))
		diagnostics.Reset()
		if err := checkCompilerSource(entry, entry, "strict", &diagnostics); err != nil {
			t.Fatalf("%v\n%s", err, &diagnostics)
		}
	}
}

func TestConstrainedImplementationSelectsCallerVisibleProofForPlainNominal(t *testing.T) {
	entry := constrainedImplementationPackage(t, `import collisions.contracts.{Envelope,Leaf,Score,Repack,inspect}
import collisions.values.{Key}
impl Score for Key {fn score(self:Self)->i64 {200_i64+self.value}}
fn main() {
 print(a());print(b())
 plain:=Envelope {payload:Leaf {value:Key {value:7_i64}}}
 print(inspect(plain.repack()))
 print(a());print(b())
}`)
	runImplementationEntry(t, entry, "7\n107\n207\n7\n107\n")
}

func TestNamedConstrainedImplementationRetainsPrivateProofs(t *testing.T) {
	entry := constrainedImplementationPackage(t, `fn main() {print(a());print(b());print(a());print(b())}`)
	path := filepath.Join(filepath.Dir(entry), "contracts.able")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeImplementationVariant(t, entry, "contracts.able", strings.Replace(string(body), `impl Repack for Envelope T`, `Named = impl Repack for Envelope T`, 1))
	for _, name := range []string{"a", "b"} {
		path := filepath.Join(filepath.Dir(entry), name+".able")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		source := strings.Replace(string(body), "{Score,Repack,make,inspect}", "{Score,Repack,Named,make,inspect}", 1)
		source = strings.Replace(source, `inspect(make(Key {value:7_i64}).repack())`, `inspect(Named.repack(make(Key {value:7_i64})))`, 1)
		writeImplementationVariant(t, entry, name+".able", source)
	}
	runImplementationEntry(t, entry, "7\n107\n7\n107\n")
}

func TestClosedImplementationSelfConstraintUsesCallerProof(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
interface Read for T {fn read(self:Self)->i64}
impl Read for i64 where Self:Score {fn read(self:Self)->i64 {self.score()}}`,
		"a.able": `package a
import collisions.contracts.{Score,Read}
private impl Score for i64 {fn score(self:Self)->i64 {self}}
fn test()->i64 {7_i64.read()}`,
		"b.able": `package b
import collisions.contracts.{Score,Read}
private impl Score for i64 {fn score(self:Self)->i64 {100_i64+self}}
fn test()->i64 {7_i64.read()}`,
		"main.able": `package main
import collisions.a.{test::a}
import collisions.b.{test::b}
fn main() {print(a());print(b());print(a());print(b())}`,
	})
	runImplementationEntry(t, entry, "7\n107\n7\n107\n")
}

func TestConstrainedSelfResultsAndBoundValuesKeepChosenEvidence(t *testing.T) {
	entry := constrainedImplementationPackage(t, `fn main() {}`)
	for _, name := range []string{"a", "b"} {
		path := filepath.Join(filepath.Dir(entry), name+".able")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		source := strings.Replace(string(body), "{Score,Repack,make,inspect}", "{Score,Repack,Envelope,Leaf,make,inspect}", 1)
		source += `
fn nominal() {Envelope {payload:Leaf {value:Key {value:7_i64}}}.repack()}
`
		writeImplementationVariant(t, entry, name+".able", source)
	}
	writeImplementationVariant(t, entry, "main.able", `package main
import collisions.a.{nominal::a}
import collisions.b.{nominal::b}
import collisions.contracts.{Score,Repack,inspect}
import collisions.values.{Key}
impl Score for Key {fn score(self:Self)->i64 {999_i64}}
fn main() {
 left:=a();right:=b();f:=left.repack;g:=right.repack
 print(inspect(f()));print(inspect(g()))
 print(inspect(left.repack()));print(inspect(right.repack()))
}`)
	runImplementationEntry(t, entry, "7\n107\n7\n107\n")
}

func TestConstrainedImplementationAcceptsAdditionalEvidence(t *testing.T) {
	for _, named := range []bool{false, true} {
		for _, reverse := range []bool{false, true} {
			entry := constrainedImplementationPackage(t, `fn main() {print(a());print(b())}`)
			path := filepath.Join(filepath.Dir(entry), "contracts.able")
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			source := string(body) + `
interface Extra for T {fn extra(self:Self)->bool}
fn enrich<T:Extra>(value:T)->T {value}
`
			if named {
				source = strings.Replace(source, `impl Repack for Envelope T`, `Named = impl Repack for Envelope T`, 1)
			}
			writeImplementationVariant(t, entry, "contracts.able", source)
			for _, name := range []string{"a", "b"} {
				path := filepath.Join(filepath.Dir(entry), name+".able")
				body, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				source := strings.Replace(string(body), "{Score,Repack,make,inspect}", "{Score,Repack,Extra,enrich,make,inspect}", 1)
				source = strings.Replace(source, "fn test()->i64", "private impl Extra for Key {fn extra(self:Self)->bool {true}}\nfn test()->i64", 1)
				plain := `print(inspect(make(Key {value:7_i64}).repack()));`
				rich := `print(inspect(make(enrich(Key {value:7_i64})).repack()));`
				if reverse {
					plain, rich = rich, plain
				}
				source = strings.Replace(source, `inspect(make(Key {value:7_i64}).repack())`, plain+rich+plain+`0_i64`, 1)
				if named {
					source = strings.Replace(source, "{Score,Repack,Extra,enrich,make,inspect}", "{Score,Repack,Named,Extra,enrich,make,inspect}", 1)
					source = strings.ReplaceAll(source, `make(Key {value:7_i64}).repack()`, `Named.repack(make(Key {value:7_i64}))`)
					source = strings.ReplaceAll(source, `make(enrich(Key {value:7_i64})).repack()`, `Named.repack(make(enrich(Key {value:7_i64})))`)
				}
				writeImplementationVariant(t, entry, name+".able", source)
			}
			runImplementationEntry(t, entry, "7\n7\n7\n0\n107\n107\n107\n0\n")
		}
	}
}

func TestClosedSelfConstraintRetainsCapturedPrivateProof(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
interface Read for T {fn read(self:Self)->i64}
fn keep<T:Score>(value:T)->T {value}
impl Read for i64 where Self:Score {fn read(self:Self)->i64 {self.score()}}`,
		"a.able": `package a
import collisions.contracts.{Score,keep}
private impl Score for i64 {fn score(self:Self)->i64 {self}}
fn expose() {keep(7_i64)}`,
		"b.able": `package b
import collisions.contracts.{Score,keep}
private impl Score for i64 {fn score(self:Self)->i64 {100_i64+self}}
fn expose() {keep(7_i64)}`,
		"main.able": `package main
import collisions.a.{expose::a}
import collisions.b.{expose::b}
import collisions.contracts.{Score,Read}
impl Score for i64 {fn score(self:Self)->i64 {999_i64}}
fn main() {print(a().read());print(b().read());print(9_i64.read());print(a().read());print(b().read())}`,
	})
	runImplementationEntry(t, entry, "7\n107\n999\n7\n107\n")
	path := filepath.Join(filepath.Dir(entry), "main.able")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	consumer := strings.Replace(string(body), `impl Score for i64 {fn score(self:Self)->i64 {999_i64}}`, "", 1)
	writeImplementationVariant(t, entry, "main.able", consumer)
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "method read") {
		t.Fatalf("fresh literal must not borrow a cached private Self proof: %v", err)
	}
}
