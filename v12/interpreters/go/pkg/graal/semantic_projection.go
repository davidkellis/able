package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

var semanticProjectionClasses map[string]bool

type semanticProjectionMode uint8

const (
	projectionRaised semanticProjectionMode = iota
	projectionAssignmentMarker
	projectionAssignmentOutcome
)

// A required type supplies a checked projection, never an unchecked Object
// cast. Primitive identities distinguish widths, signedness and char carriers.
func (g *gen) projectSemanticValue(want valType, at ast.Node) error {
	return g.projectSemantic(want, at, false)
}

func (g *gen) projectSemantic(want valType, at ast.Node, assignment bool) error {
	mode := projectionRaised
	if assignment {
		mode = projectionAssignmentMarker
	}
	return g.projectSemanticMode(want, at, mode)
}

func (g *gen) projectSemanticMode(want valType, at ast.Node, mode semanticProjectionMode) error {
	for _, target := range patternAlternatives(want) {
		g.trackArray(target)
	}
	identity := typeIdentity(want) + dictionarySpecKey(want)
	if mode == projectionAssignmentMarker {
		identity += "\nassignment"
	} else if mode == projectionAssignmentOutcome {
		identity += "\nassignment_outcome"
	}
	for _, target := range patternAlternatives(want) {
		if target.kind == kindInterface && (target.class != errorClass || valueErrorImpls) {
			identity += "\n" + g.foreignAdapterScope()
			break
		}
	}
	key := sha256.Sum256([]byte(identity))
	class := fmt.Sprintf("able/prog/SemanticProject_%x", key[:12])
	if semanticProjectionClasses == nil {
		semanticProjectionClasses = map[string]bool{}
	}
	semanticProjectionClasses[class] = true
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		context := *g
		context.nominalClass = ""
		body, err := context.semanticProjector(class, want, at, mode)
		if err != nil {
			return err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	}
	result := want
	if mode == projectionAssignmentOutcome {
		result = outcomeType(kindResult, want)
	}
	desc := methodDesc([]valType{fieldValueType()}, result)
	if g.nominalClass != "" && !nativeImage {
		g.a.linkGenerated("$project", desc, g.nameNominalView("project", want, class))
		return nil
	}
	g.a.invoke(0xb8, class, "project", desc, false)
	return nil
}

type projectionAttempt struct {
	target   valType
	actuals  []valType
	widening bool
	called   bool // a value that is called through its method `apply`
	viewed   bool // values that become an Error in a view (value_error.go)
}

// projectionAttempts orders the types an open value may have. A union's own
// members come before widenings, so an i8 stays an i8 in `i64 | i8`, however
// the union is written; a widening takes the narrowest member that fits. An
// open member accepts whatever the other members do not, so it comes last and
// nothing follows it.
func projectionAttempts(want valType) []projectionAttempt {
	var exact, called, widened, open []projectionAttempt
	targets := patternAlternatives(want)
	for _, target := range targets {
		if target.kind == kindFieldValue {
			open = append(open, projectionAttempt{target: target, actuals: []valType{target}})
			continue
		}
		exact = append(exact, projectionAttempt{target: target, actuals: []valType{target}})
		if target.kind == kindFunc {
			called = append(called, projectionAttempt{target: target, actuals: []valType{target}, called: true})
		}
		if !target.numeric() {
			continue
		}
		attempt := projectionAttempt{target: target, widening: true}
		for _, primitive := range fieldPatternPrimitives() {
			if !primitive.same(target) && closestWidening(primitive, target, targets) {
				attempt.actuals = append(attempt.actuals, primitive)
			}
		}
		widened = append(widened, attempt)
	}
	if len(open) != 0 {
		return append(exact, open[0])
	}
	return append(append(exact, called...), widened...)
}

// closestWidening reports whether target is the member a primitive widens to.
func closestWidening(primitive, target valType, targets []valType) bool {
	if !numericPatternWidening(primitive, target) {
		return false
	}
	for _, other := range targets {
		if other.numeric() && !other.same(target) && numericPatternWidening(primitive, other) && closerWidening(primitive, other, target) {
			return false
		}
	}
	return true
}

func (g *gen) semanticProjector(class string, want valType, at ast.Node, mode semanticProjectionMode) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, fieldValueType().vinfo())
	context := &gen{a: a, file: g.file, structs: g.structs, ifaces: g.ifaces, subst: g.subst,
		fn: g.fn, arrays: g.arrays, dynNames: g.capturedDynImports(), scratchRef: 1, scratchObj: 2, nextSlot: 3, totalSlots: 3}
	result := want
	success := context.fresh("semantic_assignment_success")
	finish := func() {
		if mode == projectionAssignmentOutcome {
			a.gotoLabel(success)
		} else {
			returnPartialValue(a, want)
		}
	}
	if mode == projectionAssignmentOutcome {
		result = outcomeType(kindResult, want)
	}
	entry := append([]vinfo(nil), a.locals...)
	total := false
	for _, attempt := range append(projectionAttempts(want), g.valueErrorAttempts(want)...) {
		target := attempt.target
		for _, actual := range attempt.actuals {
			next := context.fresh("semantic_type_next")
			if actual.kind == kindFieldValue {
				a.aload(0)
				if err := context.coerce(actual, want, at); err != nil {
					return nil, err
				}
				finish()
				a.setStack(nil)
				a.locals = append([]vinfo(nil), entry...)
				total = true
				continue
			}
			if actual.kind == kindInterface && actual.class != errorClass {
				if err := context.emitInterfacePatternValue(fieldValueType(), actual, at, next, func() { a.aload(0) }); err != nil {
					return nil, err
				}
			} else {
				a.aload(0)
				if attempt.called {
					a.iconst(len(functionShape(actual).params))
					a.invoke(0xb8, "able/prog/OpenCalls", "hasApply", "("+fieldValueType().descriptor()+"I)Z", false)
				} else if actual.kind == kindStruct || actual.kind == kindInterface {
					a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
					a.instanceof(actual.class)
				} else {
					a.getfield(fieldValueClass, "identity", "Ljava/lang/String;")
					a.ldcString(typeIdentity(actual))
					a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
				}
				a.ifBranch(0x99, next)
				a.aload(0)
				if actual.kind == kindFunc {
					if err := context.projectSemanticFunction(actual); err != nil {
						return nil, err
					}
				} else {
					a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
					context.unbox(actual)
				}
			}
			if attempt.viewed {
				if err := context.coerce(actual, target, at); err != nil {
					return nil, err
				}
			} else if !actual.same(target) {
				a.numericConvert(actual, target)
			}
			if err := context.coerce(target, want, at); err != nil {
				return nil, err
			}
			finish()
			a.setStack(nil)
			a.locals = append([]vinfo(nil), entry...)
			a.label(next)
		}
		if !attempt.widening && !attempt.called && openArrayTarget(target) {
			if err := context.emitOpenArrayAttempt(target, want, at, finish, entry); err != nil {
				return nil, err
			}
		}
	}
	if !total {
		pushMessage := func() {
			a.ldcString("open value does not match " + want.String())
			a.aload(0)
			a.aconstNull()
			a.checkcast(fieldValueClass)
			a.invoke(0xb8, fieldValueClass, "mismatch", taskMismatchDesc(), false)
		}
		if mode == projectionAssignmentMarker {
			a.newObject(assignmentMismatchClass)
			a.dup()
			pushMessage()
			a.invoke(0xb7, assignmentMismatchClass, "<init>", "(Ljava/lang/String;)V", true)
			a.athrow()
		} else if mode == projectionAssignmentOutcome {
			a.newObject("able/prog/MessageError")
			a.dup()
			a.invoke(0xb7, "able/prog/MessageError", "<init>", "()V", true)
			a.dup()
			pushMessage()
			a.putfield("able/prog/MessageError", "message", "Ljava/lang/String;")
			context.makeFailure(outcomeType(kindResult, want))
			a.areturn()
		} else {
			pushMessage()
			context.emitMatchRaise()
		}
	}
	if mode == projectionAssignmentOutcome {
		// Share packing across all accepted widths/variants, keeping the
		// required-type checks small enough for ordinary JIT inlining.
		a.setStack([]vinfo{want.vinfo()})
		a.locals = append([]vinfo(nil), entry...)
		a.label(success)
		context.makeSuccess(outcomeType(kindResult, want))
		a.areturn()
	}
	project, err := a.finish(0x0009, "project", methodDesc([]valType{fieldValueType()}, result))
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031,
		pool: pool, methods: []methodInfo{project}}).bytes(), nil
}
