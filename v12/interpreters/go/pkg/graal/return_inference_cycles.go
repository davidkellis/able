package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type pendingFunctionReturn struct{ function *fnSig }

func (p *pendingFunctionReturn) Error() string {
	return fmt.Sprintf("recursive return inference for %s needs an annotation", p.function.name)
}

type returnSignature struct {
	ret            valType
	desc           string
	inferReturn    bool
	inferredAbrupt bool
}

// A component's provisional results never survive an unsuccessful inference.
// Callees discovered during a pass participate in the same transaction.
type returnInference struct {
	original    map[*fnSig]returnSignature
	order       []*fnSig
	frames      map[*fnSig]*gen
	guesses     map[*fnSig]valType
	assumptions map[*fnSig]valType
	seeding     bool
	asked       int // requests answered with a guess (lambdaAnswers)
	// While one function is seeded: whether some result has a type of its own,
	// and the typed operands that recursive results are combined with.
	typedSeed bool
	partners  []valType
}

func (s *returnInference) remember(fn *fnSig) {
	if _, found := s.original[fn]; !found {
		s.original[fn] = returnSignature{fn.ret, fn.desc, fn.inferReturn, fn.inferredAbrupt}
		s.order = append(s.order, fn)
	}
}

func (s *returnInference) restore() {
	for fn, before := range s.original {
		fn.ret, fn.desc, fn.inferReturn, fn.inferredAbrupt = before.ret, before.desc, before.inferReturn, before.inferredAbrupt
	}
}

func sameReturnType(a, b valType) bool {
	return a.same(b) && dictionarySpecKey(a) == dictionarySpecKey(b)
}

func (g *gen) solveFunctionReturns(fn *fnSig) (valType, error) {
	s := &returnInference{original: map[*fnSig]returnSignature{}, frames: map[*fnSig]*gen{}, guesses: map[*fnSig]valType{}}
	g.returnInference = s
	defer func() { g.returnInference = nil }()
	for pass := 0; pass < 16; pass++ {
		s.assumptions = map[*fnSig]valType{}
		ret, err := g.inferFunctionReturn(fn)
		if err != nil {
			s.restore()
			return valType{}, err
		}
		stable := true
		for target, assumed := range s.assumptions {
			stable = stable && sameReturnType(assumed, target.ret)
			s.guesses[target] = target.ret
		}
		if stable {
			return ret, nil
		}
		s.restore()
	}
	s.restore()
	return valType{}, g.fail(fn.fn, "recursive return inference for %s does not stabilize; add a return annotation", fn.name)
}

func (g *gen) recursiveReturn(fn *fnSig) (valType, error) {
	s := g.returnInference
	s.asked++
	if _, found := s.guesses[fn]; !found && !s.seeding {
		if err := g.seedRecursiveReturns(); err != nil {
			return valType{}, err
		}
	}
	if guess, found := s.guesses[fn]; found {
		s.assumptions[fn] = guess
		fn.ret = guess
		return guess, nil
	}
	if !s.seeding {
		if result, known := g.checkedRecursiveResult(fn); known {
			s.guesses[fn], s.assumptions[fn], fn.ret = result, result, result
			return result, nil
		}
	}
	return valType{}, &pendingFunctionReturn{function: fn}
}

func (g *gen) seedRecursiveReturns() error {
	s := g.returnInference
	s.seeding = true
	defer func() { s.seeding = false }()
	// A base case may belong to another active member of a mutual recursion.
	for {
		progress := false
		for _, fn := range append([]*fnSig(nil), s.order...) {
			frame := s.frames[fn]
			if _, known := s.guesses[fn]; known || frame == nil {
				continue
			}
			seed, found, err := frame.functionReturnSeed(fn)
			if err != nil {
				return err
			}
			if found {
				s.guesses[fn] = seed
				progress = true
			}
		}
		if !progress {
			s.seedRecursingReturns()
			return nil
		}
	}
}

// seedRecursingReturns guesses void for the active functions without a seed
// whose every result is a call to another such function: every path recurses
// into the cycle (§7.1.1). The fixpoint in solveFunctionReturns confirms it.
func (s *returnInference) seedRecursingReturns() {
	open := map[string]*fnSig{}
	for _, fn := range s.order {
		if _, known := s.guesses[fn]; !known && s.frames[fn] != nil && fn.fn != nil && fn.fn.ID != nil {
			open[fn.fn.ID.Name] = fn
		}
	}
	// A method member is called as `x.name(...)` or `#name(...)`.
	calls := func(call *ast.FunctionCall) bool {
		switch callee := call.Callee.(type) {
		case *ast.Identifier:
			return callee != nil && open[callee.Name] != nil
		case *ast.MemberAccessExpression:
			member, ok := callee.Member.(*ast.Identifier)
			return ok && member != nil && open[member.Name] != nil
		case *ast.ImplicitMemberExpression:
			return callee != nil && callee.Member != nil && open[callee.Member.Name] != nil
		}
		return false
	}
	for changed := true; changed; {
		changed = false
		for name, fn := range open {
			if !ast.EveryResultCallMatches(fn.fn, calls) {
				delete(open, name)
				changed = true
			}
		}
	}
	for _, fn := range open {
		s.guesses[fn] = valType{kind: kindVoid}
	}
}
