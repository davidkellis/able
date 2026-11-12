package graal

import "testing"

func TestDynamicImportedCallableContracts(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"ref_value_forward", `fn forward(f:Value)->Value{f}`, concreteIdentity, `saved:=forward(identity);print(saved(7_i64));print(saved(false))`, "8\nfalse\n"},
		{"ref_live_argument", "", dynamicIdentity, `saved:=identity;print(saved(do{p.def("fn identity<T>(v:T)->i64{31_i64}")or{e=>raise e};7_i64}))`, "31\n"},
		{"ref_error_payload", "", `struct Issue{code:i64};impl Error for Issue{fn message(self:Self)->String{"issue"};fn cause(self:Self)->?Error{nil}};issue:=Issue{code:41_i64};fn identity<T>(v:T)->Error{issue};fn code(e:Error)->i64{e match{case Issue{code}=>code,case _=>0_i64}}`, `dynimport generic.samples.ref_error_payload.{code};saved:=identity;print(saved(7_i64)or{e=>code(e)})`, "41\n"},
	})
}
