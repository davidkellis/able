package graal

import "testing"

func TestCompilerTestProfileLateSourcePackage(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := testProfileEntry(t, map[string]string{
		"package.yml":   "name: profileapp\n",
		"main.able":     `package main;dynimport profileapp.api.{probe};fn main()->void {print(probe() rescue {case _:Error=>"missing"});print(probe() rescue {case _:Error=>"missing"})}`,
		"api.able":      "package api;private fn secret()->i64 {7_i64}",
		"api.test.able": "package api;fn probe()->i64 {secret()}",
	})
	java := graalJava(t)
	if got := runJar(t, java, compileTestProfile(t, entry, false)); got != "missing\nmissing\n" {
		t.Fatalf("production acquired test-only function: %q", got)
	}
	if got := runJar(t, java, compileTestProfile(t, entry, true)); got != "7\n7\n" {
		t.Fatalf("test profile was lost during source acquisition: %q", got)
	}
}

func TestCompilerTestProfileDynamicImports(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := testProfileEntry(t, map[string]string{
		"package.yml":   "name: profileapp\n",
		"main.able":     `package main;dynimport generated.{answer};fn main()->void {p:=dyn.def_package("generated") or{e=>raise e};p.def("import profileapp.api.{probe};fn answer()->i64 {probe()}") or{e=>raise e};print(answer())}`,
		"api.able":      "package api;private fn secret()->i64 {7_i64}",
		"api.spec.able": "package api;fn probe()->i64 {secret()}",
	})
	if got := runJar(t, graalJava(t), compileTestProfile(t, entry, true)); got != "7\n" {
		t.Fatalf("runtime definition lost its profile: %q", got)
	}
}

func TestCompilerTestProfileRetainsGenericPrivateHelpers(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := testProfileEntry(t, map[string]string{"main.able": `private fn secret()->i64 {17_i64};fn main()->void {v:=dyn.eval("7_i64") or{e=>raise e};print(v.inspect())}`, "api.test.able": `fn inspect<T>(value:T)->i64 {secret()}`})
	if got := runJar(t, graalJava(t), compileTestProfile(t, entry, true)); got != "17\n" {
		t.Fatalf("retained test helper: %q", got)
	}
}

func TestCompilerTestProfileScopedHelperKeepsRuntimeImports(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := testProfileEntry(t, map[string]string{
		"package.yml":       "name: profileapp\n",
		"main.able":         `package main;fn main()->void {v:=dyn.eval("7_i64") or{e=>raise e};print(v.inspect())}`,
		"helpers.test.able": `package main;dynimport generated.{answer};fn inspect<T>(value:T)->i64 {p:=dyn.def_package("generated") or{e=>raise e};p.def("import profileapp.api.{probe};fn answer()->i64 {probe()}") or{e=>raise e};result:i64:=answer();result}`,
		"api.able":          "package api;private fn secret()->i64 {7_i64}",
		"api.spec.able":     "package api;fn probe()->i64 {secret()}",
	})
	if got := runJar(t, graalJava(t), compileTestProfile(t, entry, true)); got != "7\n" {
		t.Fatalf("scoped helper lost its test profile: %q", got)
	}
}
