// Matched Go program for v12/examples/benchmarks/distance_field.
package main

import (
	"fmt"
	"math"
	"strconv"
)

func main() {
	x, y, total := 0.25, -0.75, 0.0
	for i := 0; i < 2000000; i++ {
		x = x*1.000000119 + 0.000031
		if x > 2.0 {
			x -= 4.0
		}
		y = y*0.999999937 - 0.0000155
		if y < -2.0 {
			y += 4.0
		}
		dx := x - y
		dy := (x + y) * 0.5
		total += math.Sqrt(dx*dx + dy*dy) // the stdlib's hypot
	}
	fmt.Println(strconv.FormatFloat(total, 'f', -1, 64))
}
