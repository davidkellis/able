package graal

import "strings"

// Neutral operations say what is meant and leave the instructions to the
// target (v12/design/clr-backend.md). The JVM expands them to its own
// instructions here. For .NET the operation itself goes into the class file, as
// a call of a method of able/net/..., and pkg/clr translates it.
//
// These are the operations on values of type ?T and !T. On the JVM both are an
// Outcome, whatever T is. On .NET they are structs that hold a T.

// netTarget says that the compilation is for .NET.
var netTarget bool

const neutralPackage = "able/net/"

// outcomeClassOf is the class of a ?T or !T.
func outcomeClassOf(kind kindTag, elem valType) string {
	if !netTarget {
		return outcomeClass
	}
	name := "Option"
	if kind == kindResult {
		name = "Result"
	}
	return neutralPackage + name + "<" + neutralName(elem) + ">"
}

// neutralName is a type as the names and tables for .NET spell it: that of a
// number with its width and sign, or a class with dots for slashes.
func neutralName(typ valType) string {
	switch typ.kind {
	case kindLong:
		if typ.character {
			return "char"
		}
		return typ.integerName()
	case kindFloat:
		return "f32"
	case kindDouble:
		return "f64"
	case kindBool:
		return "bool"
	case kindVoid:
		return "void"
	case kindArray:
		if typ.elem != nil {
			noteNetType("array", typ.class, neutralName(*typ.elem))
		}
	}
	return strings.ReplaceAll(typ.class, "/", ".")
}

// testOutcome takes a ?T or !T and leaves whether it is a T.
func (a *assembler) testOutcome(typ valType) {
	if netTarget {
		a.getfield(typ.class, "ok", "Z")
		return
	}
	a.getfield(outcomeClass, "ok", "Z")
}

// successOf takes a successful ?T or !T and leaves the T.
func (g *gen) successOf(typ valType) {
	if netTarget {
		g.a.getfield(typ.class, "value", typ.elem.descriptor())
		return
	}
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(*typ.elem)
}

// failureOf takes a failed ?T or !T and leaves its nil or Error.
func (g *gen) failureOf(typ valType) valType {
	if typ.kind == kindResult {
		if netTarget {
			g.a.getfield(typ.class, "error", errorType().descriptor())
			return errorType()
		}
		g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
		g.unbox(errorType())
		return errorType()
	}
	g.a.popCat1()
	g.a.aconstNull()
	g.a.checkcast("java/lang/Object")
	return nilType()
}

// makeSuccess takes a T and leaves the ?T or !T that holds it.
func (g *gen) makeSuccess(typ valType) {
	if netTarget {
		g.a.invoke(0xb8, typ.class, "success", methodDesc([]valType{*typ.elem}, typ), false)
		return
	}
	g.packSuccess(*typ.elem)
}

// makeFailure takes an Error and leaves the !T that it makes.
func (g *gen) makeFailure(typ valType) {
	if netTarget {
		g.a.invoke(0xb8, typ.class, "failure", methodDesc([]valType{errorType()}, typ), false)
		return
	}
	g.packFailure()
}

// keepFailure jumps with a failed result to the label it returns, and goes on
// with a successful one. There the failure is one of typ: on the JVM it is that
// whatever the type of its success.
func (g *gen) keepFailure(name string, typ valType) string {
	kept := g.fresh(name)
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	if !netTarget {
		g.a.ifBranch(0x99, kept)
		return kept
	}
	success := g.fresh(name + "_success")
	g.a.ifBranch(0x9a, success)
	outcome := append([]vinfo(nil), g.a.stack...)
	g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
	g.unbox(errorType())
	g.makeFailure(typ)
	g.a.gotoLabel(kept)
	g.a.setStack(outcome)
	g.a.label(success)
	return kept
}

// makeNil leaves the nil of a ?T.
func (g *gen) makeNil(typ valType) {
	if netTarget {
		g.a.invoke(0xb8, typ.class, "nil", methodDesc(nil, typ), false)
		return
	}
	g.packNil()
}
