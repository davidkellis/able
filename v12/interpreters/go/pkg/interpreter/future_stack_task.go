package interpreter

import (
	"able/interpreter-go/pkg/runtime"
	"context"
)

// Serial tasks keep their Go call stack across nested interpreted calls. The
// existing stackful runner still hands control back to the serial scheduler.
func (i *Interpreter) scheduleFutureTask(task ProcTask, env *runtime.Environment) *runtime.FutureValue {
	if _, serial := i.executor.(*SerialExecutor); serial {
		return i.RunCompiledFuture(env, func(taskEnv *runtime.Environment) (runtime.Value, error) {
			payload := payloadFromState(i.runtimeDataFromEnv(taskEnv))
			return task(contextWithPayload(context.Background(), payload))
		})
	}
	return i.executor.RunFuture(task)
}

// A resumed native operation retries the same registered waiter. It must not
// unwind interpreted function frames owned by a stack-preserving serial task.
func resumeStackfulYield(payload *asyncContextPayload) bool {
	if payload == nil || !payload.compiled || payload.compiledYield == nil || payload.compiledResume == nil {
		return false
	}
	payload.compiledYield <- compiledYield{}
	<-payload.compiledResume
	return true
}
