package graal

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"able/interpreter-go/pkg/parser"
)

// ServeFlag, as the only argument of ablegraal, makes it compile for one
// running program until its standard input closes. The program's runtime
// starts it at the first definition (dynruntime/CompilerServer.java), so later
// ones do without the start of a process and without parsing the kernel and
// the library again.
//
// A request is its length and then, each with its own length, the working
// directory, the number of arguments, the arguments, and NAME=value pairs: the
// complete environment. The answer is answerMark, the exit status, the length
// of the output and the output, which has what the one-shot command writes to
// standard output and error. Numbers are 32 bits, high byte first.
//
// Every request runs as in a new process: forgetCompilation resets the
// compiler. The process keeps parsed modules (by the hash of their source) and
// toolchainState.
const ServeFlag = "-serve"

// answerMark cannot begin what a dying process writes to standard error.
const answerMark = "\x00ABL"

// notStarted is the status of a request for which no one-shot process could
// have been started.
const notStarted = -1

const (
	keptModuleSource = 8 << 20   // bytes; the kernel and the library have 2.5 MB
	restingHeap      = 256 << 20 // bytes; more is given back when no request follows soon
	largestHeap      = 768 << 20 // bytes; more is given back at once
	restAfter        = time.Second
	largestRequest   = 64 << 20
)

type compileRequest struct {
	directory   string
	arguments   []string
	environment []string
}

// Serve answers requests from in on out until in ends.
func Serve(in io.Reader, out io.Writer) int {
	// The terminal sends these to the program and its children. The program
	// decides what they mean; this process ends with it.
	signal.Notify(make(chan os.Signal, 1), os.Interrupt, syscall.SIGHUP)
	if _, err := compilerHash(); err != nil { // before the file can be replaced
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	parser.KeepModules(keptModuleSource)
	keepsLibraries = true
	var busy atomic.Bool
	requests := make(chan compileRequest)
	ended := make(chan error, 1)
	go func() {
		for {
			request, err := readCompileRequest(in)
			if err != nil {
				ended <- err
				if busy.Load() { // nobody waits for the answer
					stopTools()
					os.Exit(1)
				}
				return
			}
			busy.Store(true)
			requests <- request
		}
	}()
	rest := time.NewTimer(restAfter)
	rest.Stop()
	for {
		select {
		case <-rest.C:
			releaseCompilerMemory(restingHeap)
		case err := <-ended:
			if errors.Is(err, io.EOF) {
				return 0
			}
			fmt.Fprintln(os.Stderr, "ablegraal: compile request:", err)
			return 1
		case request := <-requests:
			rest.Stop()
			status, output := request.run()
			busy.Store(false)
			answer := []byte(answerMark)
			answer = binary.BigEndian.AppendUint32(answer, uint32(status))
			answer = binary.BigEndian.AppendUint32(answer, uint32(len(output)))
			if _, err := out.Write(append(answer, output...)); err != nil {
				return 1
			}
			releaseUnit()
			forgetCompilation()
			releaseCompilerMemory(largestHeap)
			rest.Reset(restAfter)
		}
	}
}

// releaseCompilerMemory bounds what the process holds between requests.
func releaseCompilerMemory(limit uint64) {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	if memory.HeapInuse+memory.HeapIdle-memory.HeapReleased > limit {
		debug.FreeOSMemory()
	}
}

func readCompileRequest(in io.Reader) (compileRequest, error) {
	var request compileRequest
	var size [4]byte
	if _, err := io.ReadFull(in, size[:]); err != nil {
		return request, err // io.EOF between requests
	}
	length := binary.BigEndian.Uint32(size[:])
	if length > largestRequest {
		return request, fmt.Errorf("%d bytes", length)
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(in, body); err != nil {
		return request, io.EOF // the program ended while it wrote
	}
	bad := false
	number := func() int {
		if len(body) < 4 {
			bad, body = true, nil
			return 0
		}
		value := binary.BigEndian.Uint32(body)
		body = body[4:]
		return int(value)
	}
	text := func() string {
		length := number()
		if length > len(body) {
			bad, body = true, nil
			return ""
		}
		value := string(body[:length])
		body = body[length:]
		return value
	}
	request.directory = text()
	for count := number(); count > 0 && !bad; count-- {
		request.arguments = append(request.arguments, text())
	}
	for len(body) > 0 {
		request.environment = append(request.environment, text())
	}
	if bad {
		return request, errors.New("malformed")
	}
	return request, nil
}

// run does what the one-shot command does with the same arguments, directory
// and environment.
func (r compileRequest) run() (int, []byte) {
	if err := os.Chdir(r.directory); err != nil {
		return notStarted, []byte(err.Error() + "\n")
	}
	if !slices.Equal(os.Environ(), r.environment) {
		os.Clearenv()
		for _, pair := range r.environment {
			if name, value, found := strings.Cut(pair, "="); found {
				_ = os.Setenv(name, value)
			}
		}
	}
	forgetCompilation()
	return captureOutput(func() int { return Run(r.arguments) })
}

// captureOutput collects what run writes to standard output and error. When
// run panics, the output so far precedes the trace, as in a one-shot process.
func captureOutput(run func() int) (int, []byte) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return 1, []byte(err.Error() + "\n")
	}
	var output bytes.Buffer
	copied := make(chan struct{})
	go func() {
		_, _ = io.Copy(&output, reader)
		close(copied)
	}()
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = writer, writer
	finished := false
	defer func() {
		os.Stdout, os.Stderr = stdout, stderr
		writer.Close()
		<-copied
		reader.Close()
		if !finished {
			_, _ = stderr.Write(output.Bytes())
		}
	}()
	status := run()
	finished = true
	writer.Close()
	<-copied
	return status, output.Bytes()
}
