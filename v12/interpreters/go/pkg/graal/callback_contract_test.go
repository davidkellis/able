package graal

import (
	"strings"
	"testing"
)

func TestCallbackInputContractUsesImportedDeclarations(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"helpers.able": `package helpers
type Mapper A B = fn(A) -> B
fn invoke<T,R>(value:T,cb:Mapper T R)->R{cb(value)}
fn relay(value:i64,cb){invoke(value,cb)}`,
		"main.able": `import collisions.helpers.{invoke,relay}
fn main(){print(invoke(71_i64,fn(v){v+2_i64}));print(relay(77_i64,fn(v){v+2_i64}))}`,
	})
	runImplementationEntry(t, entry, "73\n79\n")
}

func TestCallbackInputContractPreservesMonoSignatures(t *testing.T) {
	for _, source := range []string{
		`fn small(cb:fn(i32)->i64)->i64{cb(1_i32)};fn large(cb:fn(i64)->i64)->i64{cb(1_i64)};fn main(){f:=fn(v){83_i64};small(f);large(f)}`,
		`fn string_result(cb:fn(i64)->?String){cb(1_i64)};fn bool_result(cb:fn(i64)->?bool){cb(1_i64)};fn main(){f:=fn(v){nil};string_result(f);bool_result(f)}`,
		`type Small = fn(i32)->i64;type Large = fn(i64)->i64;fn small(cb:Small){cb(1_i32)};fn large(cb:Large){cb(1_i64)};fn main(){f=fn(v){89_i64};small(f);large(f)}`,
	} {
		_, err := compileSource("conflicting_callback_contexts.able", []byte(source))
		message := ""
		if err != nil {
			message = strings.ToLower(err.Error())
		}
		if !strings.Contains(message, "callable") || (!strings.Contains(message, "mismatch") && !strings.Contains(message, "conflicting")) {
			t.Fatalf("incompatible monomorphic callable contexts: %v", err)
		}
	}
}

func TestCallbackInputContractPreservesExplicitWidth(t *testing.T) {
	for _, source := range []string{
		`fn invoke(value:i64,cb){cb(value)};fn main(){print(invoke(1_i64,fn(v:i32){v}))}`,
		`fn invoke(value:i64,cb:fn(i32)->i32){cb(value)};fn main(){print(invoke(1_i64,fn(v){v}))}`,
		`fn invoke<R>(value:i64,cb:fn(i32)->R)->R{cb(value)};fn main(){print(invoke(1_i64,fn(v){v}))}`,
	} {
		if _, err := compileSource("invalid_callback_width.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("callback width contract was weakened: %v", err)
		}
	}
}

func TestCallbackInputContextRetainsMethodConstraints(t *testing.T) {
	source := `interface Mark {fn mark(self:Self)->i64}
struct Box T {value:T}
methods Box T where T:Mark {fn apply(self:Self,cb){cb(self.value)}}
fn main(){print(Box{value:true}.apply(fn(v){v}))}`
	if _, err := compileSource("missing_callback_method_proof.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("callback context bypassed the method constraint: %v", err)
	}
}
