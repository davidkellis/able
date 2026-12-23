package graal

func aliasesOf(fn *fnSig) map[string]*pkgScope {
	if fn == nil || fn.home == nil {
		return nil
	}
	return fn.home.aliases
}

// aliases names the packages visible to the walked function. A package's own
// functions are walked while it is collected, before they record their home.
func (w *specState) aliases() map[string]*pkgScope {
	if (w.fn == nil || w.fn.home == nil) && activeGlobals != nil && activeGlobals.home != nil {
		return activeGlobals.home.aliases
	}
	return aliasesOf(w.fn)
}
