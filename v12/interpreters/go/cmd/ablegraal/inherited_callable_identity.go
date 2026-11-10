package main

// An inherited slot can expose the already selected parent function through
// several dictionaries. Equal executable targets and semantic signatures are
// one callable, not competing overrides. This check runs after specificity.
func sameBoundCallableTarget(left, right *callableCandidate) bool {
	if left.bound == nil || right.bound == nil || left.bound.sig == nil || left.bound.sig != right.bound.sig || left.bound.method.selfRet != right.bound.method.selfRet || len(left.params) != len(right.params) {
		return false
	}
	same := func(a, b valType) bool { return a.same(b) && dictionarySpecKey(a) == dictionarySpecKey(b) }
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
