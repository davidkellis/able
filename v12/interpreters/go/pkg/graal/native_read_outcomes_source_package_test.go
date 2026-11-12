package graal

import "testing"

func TestNativeReadOutcomeSourcePackageUsesRuntimeChecks(t *testing.T) {
	entry := sourcePackageEntry(t, `dynimport sourced.api.{read}
fn main(){print(read(1_i64));print(do {read(99_i64);false} rescue {case _:Error=>true})}`, map[string]string{
		"api.able": "package api\nfn read(n:i64)->i64 {values:Array i64:=[1_i64,2_i64];values[n]+1_i64}",
	})
	runImplementationEntry(t, entry, "3\ntrue\n")
}
