package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

const futureStatusClass = "able/prog/FutureStatus"

var futureStatusNames = []string{"Pending", "Resolved", "Cancelled", "Failed"}

// canonicalFutureStatusName reports whether a declaration names one of the
// status types §12.2.3 fixes: able.concurrency declares the types that
// `status()` returns, not types of its own.
func canonicalFutureStatusName(module, name string) bool {
	return module == "able.concurrency" && (name == "FutureStatus" || slices.Contains(futureStatusNames, name))
}

func futureStatusSingleton(name string) bool {
	return name != "Failed" && slices.Contains(futureStatusNames, name)
}

// These are the canonical §12 runtime types. Source names may shadow them;
// the returned status retains the canonical nominal identity regardless.
func ensureFutureStatusTypes(structs map[string]*structLayout) {
	errorType := valType{kind: kindStruct, class: futureErrorClass}
	if allStructs[futureErrorClass] == nil {
		layout := &structLayout{name: "FutureError", className: futureErrorClass,
			implementsError: true, fields: []structField{{name: "details", typ: stringType()}}}
		allStructs[futureErrorClass] = layout
		if source := structs["FutureError"]; source != nil && source.className != futureErrorClass {
			pendingStructs = append(pendingStructs, layout)
		}
	}
	variants := make([]valType, len(futureStatusNames))
	for i, name := range futureStatusNames {
		class := "able/prog/FutureStatus_" + name
		layout := allStructs[class]
		if layout == nil {
			layout = &structLayout{name: name, className: class, singleton: i != 3}
			if i == 3 {
				layout.fields = []structField{{name: "error", typ: errorType}}
			}
			allStructs[class] = layout
			pendingStructs = append(pendingStructs, layout)
		}
		if structs[name] == nil {
			structs[name] = layout
		}
		variants[i] = valType{kind: kindStruct, class: class}
	}
	if allUnions[futureStatusClass] == nil {
		allUnions[futureStatusClass] = &unionLayout{name: "FutureStatus", className: futureStatusClass, variants: variants}
	}
	if compileUnions["FutureStatus"] == nil {
		compileUnions["FutureStatus"] = allUnions[futureStatusClass]
	}
}

func futureStatusType() valType { return unionType(allUnions[futureStatusClass]) }

func (g *gen) emitFutureStatus(at ast.Node) (valType, error) {
	g.a.astore(g.scratchObj, "java/lang/Object")
	prefix := append([]vinfo(nil), g.a.stack...)
	g.a.aload(g.scratchObj)
	g.a.checkcast(futureClass)
	g.a.invoke(0xb8, futuresClass, "status", "(L"+futureClass+";)I", false)
	g.a.istore(g.scratchInt)
	union := futureStatusType()
	done := g.fresh("future_status_done")
	for i, variant := range allUnions[futureStatusClass].variants {
		next := g.fresh("future_status_next")
		if i != 3 {
			g.a.iload(g.scratchInt)
			g.a.iconst(i)
			g.a.ifIcmp(0xa0, next)
		}
		g.emitSingleton(variant)
		if i == 3 {
			g.a.dup()
			g.a.newObject(futureErrorClass)
			g.a.dup()
			g.a.invoke(0xb7, futureErrorClass, "<init>", "()V", true)
			g.a.dup()
			g.a.aload(g.scratchObj)
			g.a.checkcast(futureClass)
			g.a.invoke(0xb8, futuresClass, "failureMessage", "(L"+futureClass+";)Ljava/lang/String;", false)
			g.a.putfield(futureErrorClass, "details", "Ljava/lang/String;")
			g.a.dup()
			g.a.aload(g.scratchObj)
			g.a.checkcast(futureClass)
			g.a.invoke(0xb8, futuresClass, "pendingReport", "(L"+futureClass+";)Ljava/lang/Object;", false)
			g.a.putfield(futureErrorClass, futureErrorPendingField, "Ljava/lang/Object;")
			g.a.putfield(variant.class, "error", "L"+futureErrorClass+";")
		}
		if err := g.wrapUnion(union, i, variant); err != nil {
			return valType{}, err
		}
		if i != 3 {
			g.a.gotoLabel(done)
			g.a.setStack(append([]vinfo(nil), prefix...))
			g.a.label(next)
		}
	}
	g.a.label(done)
	return union, nil
}
