package moduleenv

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

// stdlibConsole is where a missing standard library is talked about.
type stdlibConsole struct {
	in          io.Reader
	out         io.Writer
	interactive bool // somebody can answer a question
}

// stdlibTerminal replaces the process's own console; only tests set it.
var stdlibTerminal *stdlibConsole

func currentStdlibConsole() stdlibConsole {
	if stdlibTerminal != nil {
		return *stdlibTerminal
	}
	return stdlibConsole{in: os.Stdin, out: os.Stderr, interactive: isTerminal(os.Stdin) && isTerminal(os.Stderr)}
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, null)
}

var errStdlibDeclined = errors.New("the standard library isn't installed; `able setup` installs it")

// stdlibDeclined holds the answer no, which is asked for once per process.
var stdlibDeclined atomic.Bool

// confirmStdlibInstall asks whether the missing standard library is to be
// installed. Without a terminal it is installed unasked.
func confirmStdlibInstall(console stdlibConsole) error {
	if !console.interactive {
		return nil
	}
	if stdlibDeclined.Load() {
		return errStdlibDeclined
	}
	fmt.Fprint(console.out, "The standard library isn't installed. Install it now? [Y/n] ")
	answer, err := bufio.NewReader(console.in).ReadString('\n')
	if err != nil {
		fmt.Fprintln(console.out)
		answer = "no"
	}
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "", "y", "yes":
		return nil
	}
	stdlibDeclined.Store(true)
	return errStdlibDeclined
}

func stdlibInstallFailed(err error) error {
	return fmt.Errorf("the standard library isn't installed, and installing it failed: %w; run `able setup` when the network is available", err)
}

var releaseStdlibFallbackOnce sync.Once

// noteReleaseStdlibFallback tells a developer of the language, once per
// process, that the pinned release of the standard library is used although a
// checkout of its sources is at hand. The release is usually older than the
// compiler and kernel being developed, and its failures otherwise look like
// compiler bugs.
func noteReleaseStdlibFallback(console stdlibConsole, src string) {
	checkout := nearbyStdlibCheckout()
	if checkout == "" {
		return
	}
	releaseStdlibFallbackOnce.Do(func() {
		fmt.Fprintf(console.out,
			"able: using the release stdlib v%s at %s, which may be older than this development build expects; ABLE_STDLIB_ROOT=%s selects the checkout\n",
			DefaultStdlibVersion, src, checkout)
	})
}

// nearbyStdlibCheckout finds an able-stdlib directory beside the working
// directory or one above it.
func nearbyStdlibCheckout() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		candidate := filepath.Join(dir, "able-stdlib")
		if info, err := os.Stat(filepath.Join(candidate, "package.yml")); err == nil && !info.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// RepeatNotes makes what is said once per process be said again: a process that
// serves several compilations says it in each.
func RepeatNotes() { releaseStdlibFallbackOnce = sync.Once{} }
