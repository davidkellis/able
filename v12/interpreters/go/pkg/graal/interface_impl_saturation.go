package graal

import (
	"fmt"
	"os"
	"strings"
)

// Saturated implementation requests.
//
// ensureInterfaceImpls probes every implementation template for a receiver,
// and lowering asks again for the same receiver many times (every member
// call, view and specialization does). Almost every probe is a target that
// does not bind, so the repeated passes find nothing new.
//
// The evidence a pass reads changes only when a template is added or one is
// applied (a new materialization or selection). implementationGeneration
// counts those changes. A pass that made no change at generation g, without
// meeting a recursion guard that rejects for the moment only, is recorded as
// saturated; asking again at generation g returns at once.
//
// ABLE_GRAAL_IMPL_MEMO=off always runs the passes; =verify runs them on a hit
// too and panics if one would have changed anything.

var implementationGeneration uint64

// implementationTransients counts rejections that hold only while some
// resolution is in progress (recursion guards, deferred base impls).
var implementationTransients uint64

var saturatedImplementations map[string]uint64

func implementationMemoMode() string {
	return strings.ToLower(strings.TrimSpace(os.Getenv("ABLE_GRAAL_IMPL_MEMO")))
}

var implementationMemo = implementationMemoMode()

func resetImplementationSaturation() {
	saturatedImplementations = map[string]uint64{}
}

// implementationSaturated reports whether a pass for key may be skipped.
func implementationSaturated(key string) bool {
	if implementationMemo == "off" || implementationMemo == "verify" {
		return false
	}
	generation, ok := saturatedImplementations[key]
	return ok && generation == implementationGeneration
}

// implementationPassStart returns the state a pass compares when it ends.
func implementationPassStart() (uint64, uint64) {
	return implementationGeneration, implementationTransients
}

// noteImplementationPass records a pass that changed nothing.
func noteImplementationPass(key string, generation, transients uint64) {
	if generation != implementationGeneration || transients != implementationTransients || len(aliasResolving) != 0 {
		return
	}
	if implementationMemo == "verify" {
		if previous, ok := saturatedImplementations[key]; ok && previous == generation {
			return // verified: the repeated pass changed nothing
		}
	}
	if saturatedImplementations == nil {
		resetImplementationSaturation()
	}
	saturatedImplementations[key] = generation
}

// verifyImplementationPass panics when a pass that the memo would have
// skipped changed implementation evidence.
func verifyImplementationPass(key string, generation uint64, err error) {
	if implementationMemo != "verify" {
		return
	}
	if previous, ok := saturatedImplementations[key]; ok && previous == generation && (err != nil || implementationGeneration != generation) {
		panic(fmt.Sprintf("ablegraal: saturated implementation request %q changed on a repeated pass (err=%v)", key, err))
	}
}
