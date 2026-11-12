package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNominalBoundsConstructorsUseCallerImplementationsAndDeclarationNames(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Crate T where T:Score {value:T}
type Parcel T = Crate T
type Restricted T:Score = Crate T
methods Crate T where T:Score {
 fn of(value:T)->Crate T {Crate {value:value}}
 fn copy(self:Self)->Crate T {self}
}`,
		"main.able": `package main
import collisions.contracts.{Score::LibraryScore,Crate,Parcel,Restricted}
interface Score for T {fn unrelated(self:Self)->bool}
struct Key {value:i64}
impl LibraryScore for Key {fn score(self:Self)->i64 {self.value}}
type Wrapped = Crate Key

fn main() {
 direct:Crate Key:=Crate {value:Key {value:7_i64}}
 built:Wrapped:=Crate.of(Key {value:9_i64})
 parcel:=Parcel.of(Key {value:11_i64})
 restricted:=Restricted.of(Key {value:13_i64})
 print(direct.copy().value.value);print(built.copy().value.value)
 print(parcel.copy().value.value);print(restricted.copy().value.value)
}`,
	})
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "nominal_scope.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "7\n9\n11\n13\n" {
		t.Fatalf("nominal caller bounds: %q", got)
	}
}

func TestNominalBoundsRejectMissingImplementation(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Crate T where T:Score {value:T}`,
		"main.able": `package main
import collisions.contracts.{Crate}
struct Key {value:i64}
fn main() {value:Crate Key:=Crate {value:Key {value:7_i64}}}`,
	})
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("missing nominal bound: %v", err)
	}
}

func TestNominalCachedLayoutDoesNotExportPrivateBoundEvidence(t *testing.T) {
	for _, construction := range []string{
		"fresh:=Crate {value:Key {value:9_i64}}",
		"fresh:SecretCrate:=Crate {value:Key {value:9_i64}}",
		"existing=Crate {value:Key {value:9_i64}}",
	} {
		t.Run(construction, func(t *testing.T) {
			entry := writeReexportPackage(t, map[string]string{
				"contracts.able": `package contracts
interface Score for T {fn score(self:Self)->i64}
struct Crate T where T:Score {value:T}`,
				"values.able": `package values
struct Key {value:i64}`,
				"secret.able": `package secret
import collisions.contracts.{Score,Crate}
import collisions.values.{Key}
private impl Score for Key {fn score(self:Self)->i64 {self.value}}
type SecretCrate=Crate Key
fn make()->Crate Key {Crate {value:Key {value:7_i64}}}`,
				"main.able": `package main
import collisions.contracts.{Crate}
import collisions.values.{Key}
import collisions.secret.{make,SecretCrate}
fn main() {existing:=make();` + construction + `}`,
			})
			if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "does not implement") {
				t.Fatalf("private nominal bound leaked: %v", err)
			}
		})
	}
}

func TestNominalBoundsResolveDependentInterfaceArguments(t *testing.T) {
	for _, item := range []struct {
		argument string
		valid    bool
	}{{"7_i64", true}, {"true", false}} {
		t.Run(item.argument, func(t *testing.T) {
			entry := writeReexportPackage(t, map[string]string{
				"contracts.able": `package contracts
interface Relates R for T {fn relates(self:Self,other:R)->bool}
struct Pair A B where A:Relates B {left:A,right:B}`,
				"main.able": `package main
import collisions.contracts.{Relates::LibraryRelates,Pair}
struct Relates {}
struct Key {value:i64}
impl LibraryRelates i64 for Key {fn relates(self:Self,other:i64)->bool {self.value==other}}
fn main() {pair:=Pair {left:Key {value:7_i64},right:` + item.argument + `};print(pair.left.value)}`,
			})
			body, err := compileFile(entry)
			if !item.valid {
				if err == nil || !strings.Contains(err.Error(), "does not implement") {
					t.Fatalf("mismatched dependent argument: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			jar := filepath.Join(t.TempDir(), "dependent_bound.jar")
			if err := os.WriteFile(jar, body, 0600); err != nil {
				t.Fatal(err)
			}
			if got := runJar(t, graalJava(t), jar); got != "7\n" {
				t.Fatalf("dependent nominal bound: %q", got)
			}
		})
	}
}
