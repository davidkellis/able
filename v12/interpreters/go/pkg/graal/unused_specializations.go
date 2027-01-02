package graal

import (
	"maps"
	"slices"
	"strings"
)

// Choosing among the functions of a name specializes each that might fit: in
// `fn push(stack, x) { stack.items.push(x) }` the call inside considers the
// function itself for an array, which has no `items`. A specialization that is
// not called is no part of the program, so what fails in it is no error.

// unusedFailures are the errors of specializations that nothing had called when
// they were lowered, by JVM name.
var unusedFailures map[string]error

// setAsideUnused keeps err for a specialization of a function that no emitted
// code calls so far, and reports whether it did.
func setAsideUnused(pool *constPool, sig *fnSig, err error) bool {
	if sig == nil || !sig.forCall || sig.exportedEntry || callsMethod(pool, sig.jvm) {
		return false
	}
	if unusedFailures == nil {
		unusedFailures = map[string]error{}
	}
	unusedFailures[sig.jvm] = err
	return true
}

func callsMethod(pool *constPool, name string) bool {
	if activeDeadCode != nil && activeDeadCode.elsewhere[name] {
		return true
	}
	if _, named := pool.utf8[name]; !named {
		return false
	}
	prefix := programClass + "." + name + "("
	for key := range pool.meth {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	_, text := pool.strs[name] // called by name
	return text
}

// unusedFailure is the error of one that is called after all.
func unusedFailure(pool *constPool) error {
	for _, name := range slices.Sorted(maps.Keys(unusedFailures)) {
		if callsMethod(pool, name) {
			return unusedFailures[name]
		}
	}
	return nil
}
