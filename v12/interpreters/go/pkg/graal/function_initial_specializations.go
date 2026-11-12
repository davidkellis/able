package graal

// The early type walk can demand a specialization while discovering a local's
// type. Once collectFunctions promotes that same declaration into the initial
// function list, that list owns its emission rather than the pending queue.
func reserveInitialFunctions(functions []*fnSig) {
	initial := map[*fnSig]bool{}
	for _, function := range functions {
		if !function.generic {
			initial[function] = true
		}
	}
	pending := blanketPending[:0]
	for _, function := range blanketPending {
		if !initial[function] {
			pending = append(pending, function)
		}
	}
	blanketPending = pending
}
