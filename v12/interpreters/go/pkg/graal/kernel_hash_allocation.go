package graal

import "able/interpreter-go/pkg/ast"

// A fresh kernel handle consumed directly by a single-field nominal wrapper
// has not escaped as an integer. Keep its Data on that wrapper until a shared
// source field read exposes the handle. This proof uses the kernel operation
// and canonical handle annotation, never a nominal type's spelling.
func (g *gen) emitOwnedHashStructLiteral(expr *ast.StructLiteral, layout *structLayout) (valType, bool, error) {
	if len(layout.fields) != 1 || len(expr.Fields) != 1 || len(expr.FunctionalUpdateSources) != 0 {
		return valType{}, false, nil
	}
	field := layout.fields[0]
	if !kernelHashHandleFields[layout.className][field.name] {
		return valType{}, false, nil
	}
	entry := expr.Fields[0]
	if entry == nil || !layout.positional && (entry.Name == nil || entry.Name.Name != field.name) {
		return valType{}, false, nil
	}
	call, ok := literalFieldValue(entry).(*ast.FunctionCall)
	if !ok {
		return valType{}, false, nil
	}
	at := call
	qualified := false
	if rewritten, found := g.packageScalarBridge(call); found {
		call, qualified = rewritten, true
	}
	bridge, found, err := g.hashKernelBridge(call, qualified)
	if err != nil {
		return valType{}, true, err
	}
	if !found || bridge.operation != "new" && bridge.operation != "with_capacity" && bridge.operation != "clone" {
		return valType{}, false, nil
	}
	defer g.source(at)()
	typ, err := g.emitKernelOperation(func() (valType, error) {
		switch bridge.operation {
		case "new":
			g.a.lconst(0)
			g.a.invoke(0xb8, hashStorageClass, "createOwned", "(J)"+hashDataDesc, false)
		case "with_capacity":
			want := bridge.params[0]
			got, err := g.emitExpected(call.Arguments[0], want)
			if err != nil {
				return valType{}, err
			}
			if err := g.coerce(got, want, call.Arguments[0]); err != nil {
				return valType{}, err
			}
			g.a.invoke(0xb8, hashStorageClass, "createOwned", "(J)"+hashDataDesc, false)
		case "clone":
			if err := g.emitHashHandle(call.Arguments[0]); err != nil {
				return valType{}, err
			}
			g.a.invoke(0xb8, hashStorageClass, "cloneOwned", "(J"+hashDataDesc+")"+hashDataDesc, false)
		}
		g.a.newObject(layout.className)
		g.a.dup()
		g.a.invoke(0xb7, layout.className, "<init>", "()V", true)
		g.a.dupX1()
		g.a.swap()
		g.a.putfield(layout.className, hashHandleCacheField(field.name), hashDataDesc)
		return valType{kind: kindStruct, class: layout.className}, nil
	})
	return typ, true, err
}
