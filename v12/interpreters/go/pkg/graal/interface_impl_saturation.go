package graal

import (
	"fmt"
	"os"
	"slices"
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
// materialized. implementationGeneration counts those changes. (That a further
// receiver selects a dictionary that exists already is evidence about that
// receiver only, and whoever needs it runs the receiver's own pass.) A pass that made no change at generation g, without
// meeting a recursion guard that rejects for the moment only, is recorded as
// saturated; asking again at generation g returns at once.
//
// ABLE_GRAAL_IMPL_MEMO=off always runs the passes; =verify runs them on a hit
// too and panics if one would have changed anything.

var implementationGeneration uint64

// knownSelections counts the selections of dictionaries that existed.
var knownSelections uint64

// implementationTransients counts rejections that hold only while some
// resolution is in progress (recursion guards, deferred base impls).
var implementationTransients uint64

type implementationSaturation struct {
	generation    uint64
	needsContract bool
}

var saturatedImplementations map[string]implementationSaturation

func implementationMemoMode() string {
	return strings.ToLower(strings.TrimSpace(os.Getenv("ABLE_GRAAL_IMPL_MEMO")))
}

var implementationMemo = implementationMemoMode()

func resetImplementationSaturation() {
	saturatedImplementations = map[string]implementationSaturation{}
	resetImplementationGuards()
	resetImplementationCandidates()
	genericImplClasses = nil
	bridgedGenericImpls = map[genericImplKey]genericImplProgress{}
}

// A receiver-only pass also covers concrete interface requests unless an
// implementation needed the interface arguments to finish binding. Requests
// with a contract never establish saturation for the receiver alone.
func implementationSaturated(key, receiverKey string) bool {
	if prior, ok := saturatedImplementations[key]; ok && prior.generation == implementationGeneration {
		return true
	}
	if key == receiverKey {
		return false
	}
	prior, ok := saturatedImplementations[receiverKey]
	return ok && prior.generation == implementationGeneration && !prior.needsContract
}

// implementationPassStart returns the state a pass compares when it ends.
func implementationPassStart() (uint64, uint64) {
	return implementationGeneration, implementationTransients
}

// noteImplementationPass records a pass that changed nothing.
func noteImplementationPass(key string, generation, transients uint64, needsContract bool) {
	if generation != implementationGeneration || transients != implementationTransients || len(aliasResolving) != 0 {
		return
	}
	if implementationMemo == "verify" {
		if previous, ok := saturatedImplementations[key]; ok && previous.generation == generation {
			return // verified: the repeated pass changed nothing
		}
	}
	if saturatedImplementations == nil {
		saturatedImplementations = map[string]implementationSaturation{}
	}
	saturatedImplementations[key] = implementationSaturation{generation: generation, needsContract: needsContract}
}

// verifyImplementationPass panics when a pass that the memo would have
// skipped changed implementation evidence.
func verifyImplementationPass(key string, generation, selections uint64, hit bool, err error) {
	if implementationMemo != "verify" {
		return
	}
	if hit && (err != nil || implementationGeneration != generation || knownSelections != selections) {
		panic(fmt.Sprintf("ablegraal: saturated implementation request %q changed on a repeated pass (err=%v)", key, err))
	}
}

// Bridged generic implementation slots.
//
// missingGenericImpls runs after every new materialization and rebuilt the
// forwarder signature of every (carrier, generic impl, specialization)
// combination, only to find most of them already bridged. Specialization
// lists only grow, so each carrier's generic impl records how many of its
// owner's (and constructor context's) specializations are already bridged.
// ABLE_GRAAL_IMPL_MEMO governs this memo too.

type genericImplKey struct {
	layout *structLayout
	index  int
}

type genericImplProgress struct {
	key          genericImplKey
	ownerLength  int // specializations of the owner in this pass
	owner, extra int // bridged owner and constructor context entries
}

var bridgedGenericImpls map[genericImplKey]genericImplProgress

// genericImplClasses are the classes of the layouts with generic methods, sorted.
var genericImplClasses []string

func (layout *structLayout) addGenericImpls(impls ...genericImpl) {
	layout.genericImpls = append(layout.genericImpls, impls...)
	if len(layout.genericImpls) == 0 {
		return
	}
	if at, found := slices.BinarySearch(genericImplClasses, layout.className); !found {
		genericImplClasses = slices.Insert(genericImplClasses, at, layout.className)
	}
}

// genericImplLayouts are those of allImplementationLayouts with generic methods.
func genericImplLayouts(structs map[string]*structLayout) []*structLayout {
	copies := map[string]*structLayout{}
	for _, layout := range structs {
		if layout.ambient {
			copies[layout.className] = layout
		}
	}
	layouts := make([]*structLayout, 0, len(genericImplClasses))
	for _, class := range genericImplClasses {
		layout := copies[class]
		if layout == nil {
			layout = allStructs[class]
		}
		if layout == nil {
			layout = nativeImplLayout(class)
		}
		if layout != nil {
			layouts = append(layouts, layout)
		}
	}
	return layouts
}

func nativeImplLayout(class string) *structLayout {
	return primitiveImplLayouts[strings.TrimPrefix(class, "able/native/")]
}

func genericImplProgressFor(layout *structLayout, index, ownerLength int) *genericImplProgress {
	key := genericImplKey{layout: layout, index: index}
	progress := bridgedGenericImpls[key]
	if implementationMemo == "off" {
		progress = genericImplProgress{}
	}
	progress.key, progress.ownerLength = key, ownerLength
	return &progress
}

// bridged reports whether the specialization at position of this pass's
// list (owner entries first, then constructor context entries) was bridged.
func (p *genericImplProgress) bridged(position int) bool {
	if position < p.ownerLength {
		return position < p.owner
	}
	return position-p.ownerLength < p.extra
}

// complete reports that nothing was added since the last pass.
func (p *genericImplProgress) complete(extra int) bool {
	return implementationMemo != "verify" && p.owner == p.ownerLength && p.extra == extra
}

// finish records a completed pass over length entries.
func (p *genericImplProgress) finish(length int) {
	if bridgedGenericImpls == nil {
		bridgedGenericImpls = map[genericImplKey]genericImplProgress{}
	}
	bridgedGenericImpls[p.key] = genericImplProgress{owner: p.ownerLength, extra: length - p.ownerLength}
}
