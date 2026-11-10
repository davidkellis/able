package interpreter

import "able/interpreter-go/pkg/runtime"

func (i *Interpreter) findMethodInLexicalOrHostScope(info typeInfo, name, filter, packageName string) (runtime.Value, error) {
	method, err := i.findMethodCachedForPackage(info, name, filter, packageName)
	if method != nil || err != nil || packageName == "" || i.currentPackage != "" {
		return method, err
	}
	// Host-loaded programs expose their explicitly loaded public implementations
	// globally. Keep that existing scope for generic/default bodies whose Go
	// representation does not yet transport the caller's implementation proof.
	// The empty host package still excludes every package-private implementation.
	return i.findMethodCachedForPackage(info, name, filter, "")
}
