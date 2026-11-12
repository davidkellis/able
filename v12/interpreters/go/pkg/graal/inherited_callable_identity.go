package graal

// An inherited slot can expose the already selected parent function through
// several dictionaries. Equal executable targets and semantic signatures are
// one callable, not competing overrides. This check runs after specificity.
func sameBoundCallableTarget(left, right *callableCandidate) bool {
	if left.bound == nil || right.bound == nil || left.bound.method.selfRet != right.bound.method.selfRet || len(left.params) != len(right.params) {
		return false
	}
	// The same compiled function, or the same interface default reached
	// through two impls (`impl Iterable T for Array T` and an empty
	// `impl Enumerable A for Array {}` both supply Iterable's `max`).
	sameCompiled := left.bound.sig != nil && left.bound.sig == right.bound.sig
	sameDefault := left.bound.method.sig != nil && left.bound.method.sig == right.bound.method.sig && left.bound.method.sig.DefaultImpl != nil
	if !sameCompiled && !sameDefault {
		return false
	}
	// One default reached through two impls carries each impl's dictionary on
	// the receiver; both supply the same base methods, so only the types count.
	same := func(a, b valType) bool {
		return a.same(b) && (sameDefault || dictionarySpecKey(a) == dictionarySpecKey(b))
	}
	if !same(left.ret, right.ret) {
		return false
	}
	for i, typ := range left.params {
		if !same(typ, right.params[i]) {
			return false
		}
	}
	return true
}
