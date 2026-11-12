package graal

// Method functions use the same producer-owned request boundary as ordinary
// generic/overloaded functions. Ambient or merely imported methods are not new
// declarations owned by this dynamic package.
func dynamicMethodExport(scope *pkgScope, name string) bool {
	if scope == nil || scope.types.globals == nil {
		return false
	}
	for _, method := range scope.types.globals.methodNames[name] {
		if method.site == scope.types.globals && !method.static && !method.fn.IsPrivate {
			return true
		}
	}
	return false
}

func dynamicGenericMethodExport(scope *pkgScope, name string) bool {
	if !dynamicMethodExport(scope, name) {
		return false
	}
	for _, method := range scope.types.globals.methodNames[name] {
		if method.site == scope.types.globals && !method.fn.IsPrivate && len(method.fn.GenericParams) != 0 {
			return true
		}
	}
	return false
}
