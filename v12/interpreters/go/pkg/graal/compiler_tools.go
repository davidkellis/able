package graal

import (
	"bytes"
	"errors"
	"os/exec"
	"sync"
)

// runningTools are the javac and C compiler processes of this process.
var runningTools struct {
	sync.Mutex
	stopped   bool
	processes map[*exec.Cmd]bool
}

// runTool is command.Run for a process that must not outlive this one.
func runTool(command *exec.Cmd) error {
	runningTools.Lock()
	if runningTools.stopped {
		runningTools.Unlock()
		return errors.New("the compiler is ending")
	}
	if err := command.Start(); err != nil {
		runningTools.Unlock()
		return err
	}
	if runningTools.processes == nil {
		runningTools.processes = map[*exec.Cmd]bool{}
	}
	runningTools.processes[command] = true
	runningTools.Unlock()
	err := command.Wait()
	runningTools.Lock()
	delete(runningTools.processes, command)
	runningTools.Unlock()
	return err
}

// toolOutput is command.CombinedOutput by way of runTool.
func toolOutput(command *exec.Cmd) ([]byte, error) {
	var output bytes.Buffer
	command.Stdout, command.Stderr = &output, &output
	err := runTool(command)
	return output.Bytes(), err
}

// stopTools ends the running tools and refuses new ones.
func stopTools() {
	runningTools.Lock()
	defer runningTools.Unlock()
	runningTools.stopped = true
	for command := range runningTools.processes {
		_ = command.Process.Kill()
	}
}
