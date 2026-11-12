package graal

import "testing"

func TestSpawnAndLambdaRetainPackageAndGenericContexts(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"api.able": `package api
fn identity<T>(value:T)->T {value}`,
		"main.able": `package main
import collisions.api
fn make<T>(value:T)->(fn()->T) {fn()->T {api.identity(value)}}
fn deferred<T>(value:T) {task:=spawn {api.identity(value)};task.value()}
fn main() {
 first:=spawn {api.identity(7)};print(first.value())
 f:=fn(){api.identity("inferred")};print(f())
 print(make("explicit")());print(deferred(11))
}`,
	})
	runImplementationEntry(t, entry, "7\ninferred\nexplicit\n11\n")
}
