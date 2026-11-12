package graal

import (
	"strings"
	"testing"
)

func TestVoidCallableValues(t *testing.T) {
	source := `fn empty(n:i64)->void{}
fn use(callback:i64->void)->void{print(callback(3_i64)==void)}
struct Holder{callback:i64->void}
fn main(){use(empty);use(fn(n:i64)->void{});holder:=Holder{callback:empty};use(holder.callback)
callbacks:Array (i64->void):=[empty];use(callbacks[0] or {err=>raise err})
task:=spawn {7_i64};cancel:()->void:=task.cancel;print(cancel()==void)}`
	if got := runJar(t, graalJava(t), compileJar(t, "void_callable_values.able", source)); got != "true\ntrue\ntrue\ntrue\ntrue\n" {
		t.Fatalf("got %q", got)
	}
}

func TestPartialVoidValueContexts(t *testing.T) {
	source := `fn effect(a:i64,b:i64)->void {print(a+b)}
struct Box{value:i64};methods Box{fn #write(n:i64)->void{print(#value+n)}}
fn use(callback:i64->void)->void{print(callback(3_i64)==void)}
fn main(){use(effect(7_i64));box:=Box{value:11_i64};use(box.write)}`
	if got := runJar(t, graalJava(t), compileJar(t, "partial_void_values.able", source)); got != "10\ntrue\n14\ntrue\n" {
		t.Fatalf("got %q", got)
	}
}

func TestVoidCallableTransfersAndCleanup(t *testing.T) {
	source := `fn main(){callback:i64->void:=fn(n:i64)->void{do{raise "boom"}ensure{print("cleanup")}}
do{callback(3_i64);print("wrong")}rescue{case err:Error=>print(err.message())}
returns:()->void:=fn()->void{return do{print("return");7_i64}};print(returns()==void)}`
	if got := runJar(t, graalJava(t), compileJar(t, "void_callable_transfers.able", source)); got != "cleanup\nboom\nreturn\ntrue\n" {
		t.Fatalf("got %q", got)
	}
}

func TestHashTraversalRejectsNonVoidCallback(t *testing.T) {
	source := `fn main(){handle:=__able_hash_map_new();__able_hash_map_for_each(handle,fn(key:i64,value:i64)->i64{key+value})}`
	if _, err := compileSource("nonvoid_hash_callback.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "void callback") {
		t.Fatalf("expected a void callback diagnostic, got %v", err)
	}
}
