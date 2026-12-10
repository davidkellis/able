// Reads a file line by line with bufio.Scanner and counts lines and bytes.
// usage: go run main.go <file>
package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

func main() {
	path := "/tmp/able-bench-lines.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	for round := 0; round < 5; round++ {
		start := time.Now()
		file, err := os.Open(path)
		if err != nil {
			panic(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 64*1024), 1<<30)
		lines, bytes := 0, 0
		for scanner.Scan() {
			lines++
			bytes += len(scanner.Bytes())
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}
		file.Close()
		fmt.Printf("iteration %d lines %d bytes %d ms %d\n", round, lines, bytes, time.Since(start).Milliseconds())
	}
}
