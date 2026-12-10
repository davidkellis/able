package interpreter

import (
	"errors"
	"fmt"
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
	hook      func(code int)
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
	i.taskExit.mu.Lock()
	if !i.taskExit.requested {
		i.taskExit.requested = true
		i.taskExit.code = code
	}
	hook := i.taskExit.hook
	i.taskExit.mu.Unlock()
	if hook != nil {
		hook(code)
	}
}

// pendingTaskExit returns the exit a spawned task requested, if any.
func (i *Interpreter) pendingTaskExit() (exitSignal, bool) {
	i.taskExit.mu.Lock()
	defer i.taskExit.mu.Unlock()
	return exitSignal{code: i.taskExit.code}, i.taskExit.requested
}
