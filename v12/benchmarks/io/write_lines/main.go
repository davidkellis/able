// Writes 10^7 short lines through a bufio.Writer over a file.
// usage: go run main.go <file> [iterations]
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"time"
)

func writeAll(path string, count int) {
	file, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	writer := bufio.NewWriterSize(file, 65536)
	var digits []byte
	for i := 0; i < count; i++ {
		writer.WriteString("line ")
		digits = strconv.AppendInt(digits[:0], int64(i), 10)
		writer.Write(digits)
		writer.WriteByte('\n')
	}
	if err := writer.Flush(); err != nil {
		panic(err)
	}
	file.Close()
}

func main() {
	path := "/tmp/able-bench-write.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	iterations := 5
	if len(os.Args) > 2 {
		iterations, _ = strconv.Atoi(os.Args[2])
	}
	for round := 0; round < iterations; round++ {
		start := time.Now()
		writeAll(path, 10000000)
		info, _ := os.Stat(path)
		fmt.Printf("iteration %d size %d ms %d\n", round, info.Size(), time.Since(start).Milliseconds())
	}
}
