package interpreter

import "errors"

// Stack exhaustion is a fatal abort: `rescue` cannot catch it, `ensure`
// blocks do not run, and the program ends with exit status 1 after printing
// stackOverflowMessage on standard error, the same on every backend.
//
// The Go runtime's own stack overflow is an unrecoverable crash, so the
// interpreters stop earlier, at a depth limit:
//   - Calls that recurse on the Go stack (every tree-walker call, bytecode
//     calls through the generic call bridge, nested bytecode runs for rescue,
//     ensure and similar) count against maxGoCallDepth. Simple tree-walker
//     frames take ~7.5 KB of Go stack, so the limit leaves room for frames a
//     few times larger within the CLI's 1 GiB maximum stack.
//   - Bytecode calls inside one VM run live in heap frame stacks; their
//     total is checked only when a frame stack grows, which keeps the
//     common call path free of extra work.
const (
	stackOverflowMessage  = "stack overflow: recursion too deep"
	maxGoCallDepth        = 50_000
	maxBytecodeCallFrames = 250_000
)

type stackOverflowSignal struct{}

func (stackOverflowSignal) Error() string { return stackOverflowMessage }

func isStackOverflow(err error) bool {
	if err == nil {
		return false
	}
	if _, ok := err.(stackOverflowSignal); ok {
		return true
	}
	var sig stackOverflowSignal
	return errors.As(err, &sig)
}

// callDepthExceeded reports whether the Go-recursive call depth of this task
// has passed the limit.
func (s *evalState) callDepthExceeded() bool {
	return s != nil && len(s.callStack) > maxGoCallDepth
}

// checkBytecodeFrameGrowth runs when a bytecode frame stack must grow. It
// panics with stackOverflowSignal past the limit; finishRunResumable turns the
// panic back into the error.
func (vm *bytecodeVM) checkBytecodeFrameGrowth() {
	if len(vm.callFrames)+len(vm.selfFastCallFrames)+len(vm.selfFastMinimal) >= maxBytecodeCallFrames {
		panic(stackOverflowSignal{})
	}
}
