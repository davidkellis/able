package interpreter

import (
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// externBlockingDirective marks a Go extern body that may block for a long
// time (socket accept/read, sleeps, process waits). A line holding only this
// comment opts the extern into scheduler cooperation: under the serial
// executor the calling task is parked while the host code runs, so other
// tasks keep running (spec §12.2.4 "Blocking operations", §16.4). Other
// externs run inline, because handing the scheduler over costs a goroutine
// switch per call.
const externBlockingDirective = "//able:blocking"

func externBodyIsBlocking(def *ast.ExternFunctionBody) bool {
	if def == nil || !strings.Contains(def.Body, externBlockingDirective) {
		return false
	}
	for _, line := range strings.Split(def.Body, "\n") {
		if strings.TrimSpace(line) == externBlockingDirective {
			return true
		}
	}
	return false
}

// callBlockingHost runs a blocking host call so that only the calling task
// waits for it.
func (i *Interpreter) callBlockingHost(callCtx *runtime.NativeCallContext, call func() (runtime.Value, error)) (runtime.Value, error) {
	var payload *asyncContextPayload
	if callCtx != nil {
		payload = payloadFromState(callCtx.State)
	}
	serial, ok := i.executor.(*SerialExecutor)
	if !ok {
		// Goroutine tasks block only themselves; mark the task blocked so
		// future_flush does not wait for external work.
		var handle *runtime.FutureValue
		if payload != nil {
			handle = payload.handle
		}
		i.markBlocked(handle)
		defer i.markUnblocked(handle)
		return call()
	}
	return serial.runReleased(payload, call)
}

// runReleased runs call while the serial scheduler keeps running other tasks.
func (e *SerialExecutor) runReleased(payload *asyncContextPayload, call func() (runtime.Value, error)) (runtime.Value, error) {
	if payload == nil {
		return e.runOutsideTasks(call)
	}
	if payload.compiled && payload.compiledYield != nil && payload.compiledResume != nil && payload.resume != nil {
		return e.runParked(payload, call)
	}
	return call()
}

// runParked hands the scheduler back while a stackful task's host call runs
// on the task's own goroutine, then requeues the task and waits for its turn.
func (e *SerialExecutor) runParked(payload *asyncContextPayload, call func() (runtime.Value, error)) (runtime.Value, error) {
	payload.hostBlocked.Store(true)
	payload.setAwaitBlocked(true)
	payload.compiledYield <- compiledYield{}
	result, err := call()
	payload.hostBlocked.Store(false)
	payload.resume()
	<-payload.compiledResume
	return result, err
}

// runOutsideTasks lets the serial worker run queued tasks while code outside
// any task (main, top-level evaluation) waits on the host.
func (e *SerialExecutor) runOutsideTasks(call func() (runtime.Value, error)) (runtime.Value, error) {
	e.lendWorker()
	defer e.reclaimWorker()
	return call()
}
