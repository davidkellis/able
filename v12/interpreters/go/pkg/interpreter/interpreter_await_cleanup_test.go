package interpreter

import (
	"errors"
	"math/big"
	"os"
	"reflect"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func TestAwaitProtocolErrorCleanupInBothModes(t *testing.T) {
	source, err := os.ReadFile("../../../../fixtures/exec/12_17_await_error_cleanup/main.able")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"register", "1", "1", "0", "probe", "2", "2", "0", "commit", "2", "2", "1", "commit", "2", "2", "1", "probe", "ok", "4", "4", "1"}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		for _, scheduler := range []string{"serial", "goroutine"} {
			t.Run(string(mode)+"/"+scheduler, func(t *testing.T) {
				var executor Executor = NewGoroutineExecutor(nil)
				if scheduler == "serial" {
					serial := NewSerialExecutor(nil)
					defer serial.Close()
					executor = serial
				}
				got, err := runStdlibExecSourceWithExecutor(t, string(source), mode, executor)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("run: %v; stdout=%v want=%v", err, got, want)
				}
			})
		}
	}
}

func TestAwaitCommitSuspensionRetainsWinnerAndSnapshot(t *testing.T) {
	executor := NewSerialExecutor(nil)
	defer executor.Close()
	i := NewWithExecutor(executor)
	env := i.GlobalEnvironment()
	winnerCancels, loserCancels := 0, 0
	arm := &runtime.StructInstanceValue{Fields: make(map[string]runtime.Value)}
	arm.Fields["commit"] = &runtime.NativeBoundMethodValue{Receiver: arm, Method: runtime.NativeFunctionValue{
		Name: "commit", Arity: 0,
		Impl: func(*runtime.NativeCallContext, []runtime.Value) (runtime.Value, error) {
			return nil, errSerialYield
		},
	}}
	winner := &awaitArmState{awaitable: arm, registration: i.makeAwaitRegistrationValue(func() { winnerCancels++ })}
	loser := &awaitArmState{registration: i.makeAwaitRegistrationValue(func() { loserCancels++ })}
	state := &awaitEvalState{env: env, arms: []*awaitArmState{winner, loser}, waiting: true}
	expr := &ast.AwaitExpression{}
	payload := &asyncContextPayload{}
	payload.setAwaitState(expr, state)
	_, err := i.completeAwait(payload, expr, state, winner, env)
	if !errors.Is(err, errSerialYield) || winnerCancels != 0 || loserCancels != 1 || payload.getAwaitState(expr) != state || winner.registration == nil {
		t.Fatalf("suspension lost selection: err=%v winner cancellations=%d loser cancellations=%d retained=%v", err, winnerCancels, loserCancels, payload.getAwaitState(expr) == state)
	}
	i.cleanupAwaitState(payload, expr, state, env)
}

func TestSerialFutureContextSurvivesRepeatedSuspension(t *testing.T) {
	executor := NewSerialExecutor(nil)
	defer executor.Close()
	i := NewWithExecutor(executor)
	handle := i.RunCompiledFuture(i.GlobalEnvironment(), func(env *runtime.Environment) (runtime.Value, error) {
		payload := payloadFromState(i.runtimeDataFromEnv(env))
		for count := 0; count < 32; count++ {
			if !resumeStackfulYield(payload) {
				return nil, errors.New("serial task lost its suspension context")
			}
		}
		return runtime.IntegerValue{Val: big.NewInt(32), TypeSuffix: runtime.IntegerI64}, nil
	})
	if got := intFromValue(t, i.futureValue(handle)); got != 32 {
		t.Fatalf("serial future result: got %d want 32", got)
	}
}
