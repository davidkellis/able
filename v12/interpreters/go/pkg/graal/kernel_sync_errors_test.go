package graal

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestCanonicalSyncCustomProviderKeepsSourceMethods(t *testing.T) {
	root, stdlib, entry := resolverPackage(t)
	t.Setenv("ABLE_MODULE_PATHS", filepath.Join(stdlib, "src"))
	t.Setenv("ABLE_STDLIB_ROOT", "")
	files := map[string]string{
		"stdlib/src/core/interfaces.able": `package interfaces
interface Error {fn message(self:Self)->String;fn cause(self:Self)->?Error}`,
		"stdlib/src/concurrency.able": `package concurrency
import able.core.interfaces.{Error}
struct Reason {}
impl Error for Reason {fn message(self:Self)->String {"cause"};fn cause(self:Self)->?Error {nil}}
struct ChannelNil {message:String}
impl Error for ChannelNil {fn message(self:Self)->String {"custom:"+self.message};fn cause(self:Self)->?Error {Reason {}}}`,
		"entry/main.able": `package main
import able.concurrency.{ChannelNil}
fn main() {do {__able_channel_close(0)} rescue {case error=>{
 print(error.message());error.cause() match {case cause:Error=>print(cause.message()),case nil=>print("missing cause")}
 error.value match {case value:ChannelNil=>{print(value.message());print(value.message)},case _=>print("wrong")}
}}}`,
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	runImplementationEntry(t, entry, "close of nil channel\ncause\ncustom:close of nil channel\nclose of nil channel\n")
}

func TestCanonicalSyncRuntimeClassesAreContextIndependent(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PRUNE", "open")
	first := hashKernelJar(t, `import able.concurrency.{ChannelNil}
fn main() {}`)
	second := hashKernelJar(t, `import able.concurrency.{MutexUnlocked}
fn main() {__able_mutex_unlock(__able_mutex_new()) rescue {case _=>void}}`)
	for _, provider := range syncErrorProviders {
		class := "able/prog/Canonical" + provider.name
		if !bytes.Equal(errorClassBytes(t, first, class), errorClassBytes(t, second, class)) {
			t.Fatalf("canonical class depends on compilation context: %s", class)
		}
	}
}

func TestCanonicalSyncErrorSharedFixture(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/12_20_canonical_sync_errors/main.able", "nil\nnil channel\ntrue\nclosed\nchannel already closed\ntrue\nsend\nsend on closed channel\ntrue\nunlock\nunlock of unlocked mutex\ntrue\nsend\nsend on closed channel\ntrue\nunlock\nunlock of unlocked mutex\ntrue\nsend\n9\nnil channel\ntrue\n")
}

func TestCanonicalSyncErrorsIgnoreUserShadowsAndImportAliases(t *testing.T) {
	source := `import able.concurrency.{ChannelNil::CanonicalNil}
struct ChannelNil {message:String}
impl Error for ChannelNil {
 fn message(self:Self)->String {self.message}
 fn cause(self:Self)->?Error {nil}
}
fn main() {
 local:Error:=ChannelNil {message:"user"}
 print(local.message())
 do {__able_channel_close(0)} rescue {case err=>{
  print(err.message())
  err.value match {case _:CanonicalNil=>print("canonical"),case _:ChannelNil=>print("wrong user"),case _=>print("wrong")}
 }}
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "user\nclose of nil channel\ncanonical\n" {
		t.Fatalf("canonical declaration selection: %q", got)
	}
}

func TestCanonicalSyncErrorsAcrossDynamicLoaders(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.concurrency.{ChannelNil}
fn main() {
 pkg:=dyn.def_package("sync.errors")!
 pkg.def("import able.concurrency.{ChannelNil}\nfn fail()->i64 {__able_channel_close(0);0_i64}\nfn check()->i64 {do {__able_channel_close(0);0_i64} rescue {case error=>error.value match {case _:ChannelNil=>7_i64,case _=>-1_i64}}}")!
 dynimport sync.errors.{fail,check}
 print(check())
 do {fail()} rescue {case error=>{
  print(error.message())
  error.value match {case _:ChannelNil=>print("canonical"),case _=>print("wrong")}
  0_i64
 }}
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "7\nclose of nil channel\ncanonical\n" {
		t.Fatalf("cross-loader canonical error: %q", got)
	}
}

func TestCanonicalSyncErrorDynamicImportAfterBootstrap(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 pkg:=dyn.def_package("sync.late")!
 pkg.def("import able.concurrency.{ChannelNil}\nfn check()->i64 {do {__able_channel_close(0);0_i64} rescue {case error=>error.value match {case _:ChannelNil=>7_i64,case _=>-1_i64}}}")!
 dynimport sync.late.{check};print(check())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "late_sync_provider.able", source)); got != "7\n" {
		t.Fatalf("late canonical provider: %q", got)
	}
}

func TestCanonicalSyncPatternsAndRethrowPreserveBothViews(t *testing.T) {
	source := `import able.concurrency.{ChannelNil}
union Fault = Error | String
fn fail()->void {__able_channel_close(0)}
fn result()->!i64 {do {fail();0_i64} rescue {case error:Error=>error}}
fn main() {
 do {fail()} rescue {case concrete:ChannelNil=>print(concrete.message())}
 do {do {fail()} rescue {case _:ChannelNil=>{rethrow}}} rescue {case error:Error=>{
  print(error.message())
  error match {case concrete:ChannelNil=>print(concrete.message()),case _=>print("wrong")}
 }}
 do {fail()} rescue {case error:Fault=>error match {case wrapped:Error=>print(wrapped.message()),case _=>print("wrong")}}
 result() match {case concrete:ChannelNil=>print(concrete.message()),case _=>print("wrong")}
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "nil channel\nclose of nil channel\nnil channel\nclose of nil channel\nnil channel\n" {
		t.Fatalf("error views and patterns: %q", got)
	}
}
