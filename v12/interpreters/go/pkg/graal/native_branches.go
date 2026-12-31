package graal

import "fmt"

const (
	nativeImageClass = "able/prog/NativeImage"
	nativeTasksClass = "able/prog/NativeTasks"
)

// rarely is ifBranch for a branch that is almost never taken: an error or a
// miss. The JVM counts branches; the image builder has to be told, or a loop
// that may miss counts as running about twice and not as worth optimizing.
//
// The builder's own directive stands right before the branch, not in a method
// of the runtime: the builder fails on a hint that reaches it as a mere value,
// and its bytecode parser turns only this form into a property of the branch.
func (a *assembler) rarely(op byte, label string) {
	probability := 0.0001
	if !nativeImage {
		a.ifBranch(op, label)
		return
	}
	at := len(a.code)
	switch op {
	case 0x9a: // ifne
	case 0x99: // ifeq
		probability = 1 - probability
	default: // the directive takes a boolean
		taken, known := fmt.Sprintf("hint_taken_%d", at), fmt.Sprintf("hint_known_%d", at)
		below := append([]vinfo(nil), a.stack[:len(a.stack)-1]...)
		a.ifBranch(op, taken)
		a.iconst(0)
		a.branch(0xa7, known)
		a.setStack(below)
		a.label(taken)
		a.iconst(1)
		a.label(known)
		op = 0x9a
	}
	plain, done := fmt.Sprintf("hint_plain_%d", at), fmt.Sprintf("hint_done_%d", at)
	a.getstatic(nativeImageClass, "HINTS", "Z")
	a.ifBranch(0x99, plain)
	before := append([]vinfo(nil), a.stack...)
	a.probability(probability)
	a.invoke(0xb8, "jdk/graal/compiler/api/directives/GraalDirectives", "injectBranchProbability", "(DZ)Z", false)
	a.ifBranch(op, label)
	a.branch(0xa7, done)
	a.setStack(before)
	a.label(plain)
	a.ifBranch(op, label)
	a.label(done)
}

// probability pushes the constant below the boolean on the stack.
func (a *assembler) probability(value float64) {
	number := vinfo{kind: vtDouble}
	flag := a.pop(vtInt)
	a.push(flag)
	a.floatConst(value, number)
	a.stack = append(a.stack[:len(a.stack)-2], number, flag)
	a.push(number)
	a.u8(0x5d) // dup2_x1: the constant once more, below the boolean
	a.pop(vtDouble)
	a.u8(0x58) // pop2
}
