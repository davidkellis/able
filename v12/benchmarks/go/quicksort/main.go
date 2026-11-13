// Matched Go program for v12/examples/benchmarks/quicksort.
package main

import (
	"bufio"
	"fmt"
	"os"
)

func parseNumbers(data []byte) []int32 {
	nums := make([]int32, 0, len(data)/2+1)
	value, negative, inNumber := int32(0), false, false
	for _, b := range data {
		switch {
		case b == '-':
			negative, inNumber = true, true
		case b >= '0' && b <= '9':
			value = value*10 + int32(b-'0')
			inNumber = true
		default:
			if inNumber {
				if negative {
					value = -value
				}
				nums = append(nums, value)
				value, negative, inNumber = 0, false, false
			}
		}
	}
	if inNumber {
		if negative {
			value = -value
		}
		nums = append(nums, value)
	}
	return nums
}

func quicksort(arr []int32, lo, hi int) {
	if lo >= hi {
		return
	}
	pivot := arr[(lo+hi)/2]
	i, j := lo, hi
	for i <= j {
		for arr[i] < pivot {
			i++
		}
		for arr[j] > pivot {
			j--
		}
		if i <= j {
			arr[i], arr[j] = arr[j], arr[i]
			i++
			j--
		}
	}
	if lo < j {
		quicksort(arr, lo, j)
	}
	if i < hi {
		quicksort(arr, i, hi)
	}
}

func main() {
	path := "numbers.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	nums := parseNumbers(data)
	quicksort(nums, 0, len(nums)-1)
	w := bufio.NewWriter(os.Stdout)
	for i := 0; i < 10; i++ {
		fmt.Fprintln(w, nums[i])
	}
	for i := len(nums) - 10; i < len(nums); i++ {
		fmt.Fprintln(w, nums[i])
	}
	w.Flush()
}
