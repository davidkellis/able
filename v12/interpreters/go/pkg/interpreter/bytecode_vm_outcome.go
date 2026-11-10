package interpreter

// These instructions evaluate a protected expression in a nested VM. A return
// from that expression belongs to the current function, including when that
// function was inlined into this VM rather than entered through a Go call.
func (vm *bytecodeVM) execScopedOutcome(program **bytecodeProgram, instructions *[]bytecodeInstruction, validatedIntConsts *[]bool, slotConstIntImmTable **bytecodeSlotConstIntImmediateTable, instr *bytecodeInstruction) (bool, error) {
	var err error
	switch instr.op {
	case bytecodeOpOrElse:
		var handled bool
		handled, err = vm.execOrElse(*instr)
		if handled {
			return true, err
		}
	case bytecodeOpRescue:
		err = vm.execRescue(*instr)
	case bytecodeOpEnsureEnd:
		err = vm.execEnsureEnd(*instr)
	case bytecodeOpMatch, bytecodeOpBreakpoint:
		err = vm.execNestedValue(*instr)
	}
	if err == nil {
		return false, nil
	}
	if vm.handleLoopSignal(err) {
		return true, nil
	}
	if ret, ok := err.(returnSignal); ok && vm.hasCallFrames() {
		if err := vm.finishInlineReturn(program, instructions, validatedIntConsts, slotConstIntImmTable, instr, ret.value, bytecodeSimpleTypeCheckUnknown); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, err
}
