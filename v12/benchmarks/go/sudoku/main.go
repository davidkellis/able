// Matched Go program for v12/examples/benchmarks/sudoku. Boards are slices
// of row slices, as in the Able program (Array (Array i32)); get's bounds
// checks become Go's.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseBoard(line string) [][]int32 {
	board := [][]int32{}
	pos := 0
	for row := 0; row < 9; row++ {
		r := []int32{}
		for col := 0; col < 9; col++ {
			digit := int32(0)
			if pos < len(line) {
				b := line[pos]
				pos++
				if b != '.' {
					digit = int32(b) - 48
				}
			}
			r = append(r, digit)
		}
		board = append(board, r)
	}
	return board
}

func isValid(board [][]int32, row, col, num int32) bool {
	for i := int32(0); i < 9; i++ {
		if board[row][i] == num {
			return false
		}
		if board[i][col] == num {
			return false
		}
	}
	br := (row / 3) * 3
	bc := (col / 3) * 3
	for i := br; i < br+3; i++ {
		for j := bc; j < bc+3; j++ {
			if board[i][j] == num {
				return false
			}
		}
	}
	return true
}

func findEmpty(board [][]int32) []int32 {
	for i := int32(0); i < 9; i++ {
		for j := int32(0); j < 9; j++ {
			if board[i][j] == 0 {
				pos := []int32{}
				pos = append(pos, i)
				pos = append(pos, j)
				return pos
			}
		}
	}
	return nil
}

func solve(board [][]int32) bool {
	pos := findEmpty(board)
	if pos == nil {
		return true
	}
	row, col := pos[0], pos[1]
	for num := int32(1); num <= 9; num++ {
		if isValid(board, row, col, num) {
			board[row][col] = num
			if solve(board) {
				return true
			}
			board[row][col] = 0
		}
	}
	return false
}

func boardToString(board [][]int32) string {
	var sb strings.Builder
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			fmt.Fprintf(&sb, "%d", board[i][j])
		}
	}
	return sb.String()
}

func main() {
	file, err := os.Open("sudoku.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	file.Close()
	passes := 10
	if len(os.Args) > 1 {
		passes, _ = strconv.Atoi(os.Args[1])
	}
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for iter := 0; iter < passes; iter++ {
		for _, puzzle := range lines {
			if len(puzzle) >= 81 {
				board := parseBoard(puzzle)
				solve(board)
				fmt.Fprintln(w, boardToString(board))
			}
		}
	}
}
