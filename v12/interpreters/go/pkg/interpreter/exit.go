package interpreter

import (
	"errors"
	"fmt"
	"os"
	"sync"
)

type exitSignal struct {
	code int
}

func (e exitSignal) Error() string {
	return fmt.Sprintf("exit %d", e.code)
}

// ExitCodeFromError returns the exit code if err is an exit signal.
func ExitCodeFromError(err error) (int, bool) {
	var sig exitSignal
	if errors.As(err, &sig) {
		return sig.code, true
	}
	return 0, false
}

// taskExitState records an os.exit called from a spawned task, which ends
// the whole program with its code (spec 15.3).
type taskExitState struct {
	mu        sync.Mutex
	requested bool
	code      int
	// fatal is the abort (stack overflow) that ended a spawned task; the
	// main task re-raises it instead of a plain exit.
	fatal error
	hook  func(code int)
}

// SetExitHook installs the action taken when a spawned task calls os.exit;
// the CLI exits the process. Without a hook the exit is reported to the
// main task at its next wait and by MainOutcome.
func (i *Interpreter) SetExitHook(hook func(code int)) {
	i.taskExit.mu.Lock()
	i.taskExit.hook = hook
	i.taskExit.mu.Unlock()
}

func (i *Interpreter) requestTaskExit(code int) {
	i.requestTaskEnd(code, nil)
}

// requestTaskAbort ends the program from a spawned task with a fatal error
// (stack overflow): its message goes to standard error and the exit status
// is 1.
func (i *Interpreter) requestTaskAbort(fatal error) {
	i.requestTaskEnd(1, fatal)
}

func (i *Interpreter) requestTaskEnd(code int, fatal error) {
	i.taskExit.mu.Lock()
	first := !i.taskExit.requested
	if first {
		i.taskExit.requested = true
		i.taskExit.code = code
		i.taskExit.fatal = fatal
	}
	hook := i.taskExit.hook
	i.taskExit.mu.Unlock()
	if hook != nil {
		if first && fatal != nil {
			fmt.Fprintln(os.Stderr, fatal.Error())
		}
		hook(code)
	}
}

// pendingTaskExit returns the exit a spawned task requested, if any, as the
// error that ends the waiting task: an exit signal or the fatal error.
func (i *Interpreter) pendingTaskExit() (error, bool) {
	i.taskExit.mu.Lock()
	defer i.taskExit.mu.Unlock()
	if i.taskExit.fatal != nil {
		return i.taskExit.fatal, i.taskExit.requested
	}
	return exitSignal{code: i.taskExit.code}, i.taskExit.requested
}
