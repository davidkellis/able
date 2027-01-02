package driver

import (
	"runtime"
	"sync"

	"able/interpreter-go/pkg/parser"
)

type parsedFile struct {
	module *fileModule
	err    error
}

// parseAhead parses the files of the named packages and of every package they
// reach, several at a time. The load that follows takes its files from the
// result in its own order, so it reports the same first error as a serial one.
func parseAhead(names []string, finder *packageFinder, kept *keptModules, dynamic bool) map[string]parsedFile {
	parsed := map[string]parsedFile{}
	workers := min(runtime.GOMAXPROCS(0), 8)
	if workers < 2 {
		return parsed
	}
	type job struct {
		path string
		loc  *packageLocation
	}
	type result struct {
		path string
		file parsedFile
	}
	var queue []job
	seen := map[string]bool{}
	var add func(names []string)
	add = func(names []string) {
		for _, name := range names {
			if seen[name] {
				continue
			}
			seen[name] = true
			loc, err := finder.find(name)
			if err != nil || loc == nil {
				continue // the serial load reports it
			}
			if mod := kept.find(name, loc); mod != nil {
				add(mod.Imports)
				if dynamic {
					add(mod.DynImports)
				}
				continue
			}
			for _, path := range loc.files {
				queue = append(queue, job{path, loc})
			}
		}
	}
	jobs, results := make(chan job), make(chan result, workers)
	var running sync.WaitGroup
	for range workers {
		mp, err := parser.NewModuleParser()
		if err != nil {
			break
		}
		running.Add(1)
		go func() {
			defer running.Done()
			defer mp.Close()
			worker := &Loader{parser: mp}
			for next := range jobs {
				module, err := worker.parseFile(next.path, next.loc)
				results <- result{next.path, parsedFile{module, err}}
			}
		}()
		workers--
	}
	if workers > 0 {
		// Not every parser could be created: leave the files to the serial load.
		close(jobs)
		running.Wait()
		return parsed
	}
	add(names)
	for pending := 0; len(queue) > 0 || pending > 0; {
		var send chan job
		var next job
		if len(queue) > 0 {
			send, next = jobs, queue[0]
		}
		select {
		case send <- next:
			queue = queue[1:]
			pending++
		case done := <-results:
			pending--
			parsed[done.path] = done.file
			if done.file.module != nil {
				add(done.file.module.imports)
				if dynamic {
					add(done.file.module.dynImports)
				}
			}
		}
	}
	close(jobs)
	running.Wait()
	return parsed
}
