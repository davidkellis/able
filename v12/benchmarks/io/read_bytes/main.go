// Reads a whole file with os.ReadFile 9 times; prints the median MiB/s.
// usage: main <file>   (setup.sh makes a 256 MiB input)
package main

import (
	"fmt"
	"os"
	"sort"
	"time"
)

func main() {
	path := "/tmp/able-bench-bytes.bin"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	var rates []float64
	for i := 0; i < 9; i++ {
		start := time.Now()
		data, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		rates = append(rates, float64(len(data))/1048576.0/time.Since(start).Seconds())
	}
	sort.Float64s(rates)
	fmt.Printf("read_bytes median %d MiB/s best %d MiB/s\n", int(rates[4]), int(rates[8]))
}
