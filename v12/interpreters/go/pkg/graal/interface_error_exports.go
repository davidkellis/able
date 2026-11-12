package graal

// Error is ambient language context, but only explicit declarations/imports
// create an exported package binding. Ambient context is not a blanket re-export.
func exportableInterface(scope *pkgScope, name string, iface *ifaceLayout) bool {
	return iface.className != errorClass || scope.errorExports[name]
}

func noteErrorExport(scope *pkgScope, name string, iface *ifaceLayout) {
	if iface.className != errorClass {
		return
	}
	if scope.errorExports == nil {
		scope.errorExports = map[string]bool{}
	}
	scope.errorExports[name] = true
}
