package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

type controlKind uint8

const (
	controlOverflow controlKind = iota + 1
	controlIndex
	controlIO
)

type control struct {
	kind    controlKind
	message string
}

type array[T any] struct {
	elements []T
}

type position struct {
	row     int32
	column  int32
	choices int32
}

func overflowControl() *control {
	return &control{kind: controlOverflow, message: "integer overflow"}
}

func checkedAddI32(left, right int32) (int32, *control) {
	result := int64(left) + int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, overflowControl()
	}
	return int32(result), nil
}

func checkedSubI32(left, right int32) (int32, *control) {
	result := int64(left) - int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, overflowControl()
	}
	return int32(result), nil
}

func checkedMulI32(left, right int32) (int32, *control) {
	result := int64(left) * int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, overflowControl()
	}
	return int32(result), nil
}

func checkedShiftLeftI32(value, amount int32) (int32, *control) {
	if amount < 0 || amount >= 32 {
		return 0, &control{kind: controlOverflow, message: "shift out of range"}
	}
	return value << uint32(amount), nil
}

func newArray[T any]() *array[T] {
	return &array[T]{elements: []T{}}
}

func (values *array[T]) push(value T) {
	values.elements = append(values.elements, value)
}

func (values *array[T]) get(index int32) (T, *control) {
	if index >= 0 && int(index) < len(values.elements) {
		return values.elements[index], nil
	}
	var zero T
	return zero, indexFailure(index, len(values.elements))
}

func (values *array[T]) set(index int32, value T) *control {
	if index < 0 || int(index) >= len(values.elements) {
		return indexFailure(index, len(values.elements))
	}
	values.elements[index] = value
	return nil
}

//go:noinline
func indexFailure(index int32, length int) *control {
	return &control{
		kind:    controlIndex,
		message: fmt.Sprintf("index %d out of bounds for length %d", index, length),
	}
}

func parsePositiveI32(text string) (int32, *control) {
	var result int32
	for index := 0; index < len(text); index++ {
		digit := text[index]
		if digit < '0' || digit > '9' {
			return 0, nil
		}
		next, failure := checkedMulI32(result, 10)
		if failure != nil {
			return 0, failure
		}
		result, failure = checkedAddI32(next, int32(digit-'0'))
		if failure != nil {
			return 0, failure
		}
	}
	return result, nil
}

func positiveArg(args []string, index int32, fallback int32) (int32, *control) {
	if index >= 0 && int(index) < len(args) {
		value, failure := parsePositiveI32(args[index])
		if failure != nil {
			return 0, failure
		}
		if value > 0 {
			return value, nil
		}
	}
	return fallback, nil
}

func parseBoard(line string) (*array[*array[int32]], *control) {
	board := newArray[*array[int32]]()
	bytes := []byte(line)
	for row := int32(0); row < 9; {
		current := newArray[int32]()
		for column := int32(0); column < 9; {
			offset, failure := checkedMulI32(row, 9)
			if failure != nil {
				return nil, failure
			}
			offset, failure = checkedAddI32(offset, column)
			if failure != nil {
				return nil, failure
			}
			digit := int32(0)
			if int(offset) < len(bytes) && bytes[offset] != '.' {
				digit = int32(bytes[offset]) - int32('0')
			}
			current.push(digit)
			column, failure = checkedAddI32(column, 1)
			if failure != nil {
				return nil, failure
			}
		}
		board.push(current)
		var failure *control
		row, failure = checkedAddI32(row, 1)
		if failure != nil {
			return nil, failure
		}
	}
	return board, nil
}

func newMasks() *array[int32] {
	result := newArray[int32]()
	for index := 0; index < 9; index++ {
		result.push(0)
	}
	return result
}

func squareIndex(row, column int32) (int32, *control) {
	left, failure := checkedMulI32(row/3, 3)
	if failure != nil {
		return 0, failure
	}
	return checkedAddI32(left, column/3)
}

func bitCount(bits int32) (int32, *control) {
	var count int32
	for bits != 0 {
		var failure *control
		count, failure = checkedAddI32(count, 1)
		if failure != nil {
			return 0, failure
		}
		previous, failure := checkedSubI32(bits, 1)
		if failure != nil {
			return 0, failure
		}
		bits &= previous
	}
	return count, nil
}

func findBestEmpty(
	board *array[*array[int32]],
	rows, columns, squares *array[int32],
	best *position,
) (bool, *control) {
	found := false
	bestCount := int32(10)
	for row := int32(0); row < 9; {
		current, failure := board.get(row)
		if failure != nil {
			return false, failure
		}
		for column := int32(0); column < 9; {
			value, getFailure := current.get(column)
			if getFailure != nil {
				return false, getFailure
			}
			if value == 0 {
				square, squareFailure := squareIndex(row, column)
				if squareFailure != nil {
					return false, squareFailure
				}
				rowMask, getFailure := rows.get(row)
				if getFailure != nil {
					return false, getFailure
				}
				columnMask, getFailure := columns.get(column)
				if getFailure != nil {
					return false, getFailure
				}
				squareMask, getFailure := squares.get(square)
				if getFailure != nil {
					return false, getFailure
				}
				choices := int32(511) ^ (rowMask | columnMask | squareMask)
				count, countFailure := bitCount(choices)
				if countFailure != nil {
					return false, countFailure
				}
				if count < bestCount {
					best.row = row
					best.column = column
					best.choices = choices
					bestCount = count
					found = true
				}
			}
			column, failure = checkedAddI32(column, 1)
			if failure != nil {
				return false, failure
			}
		}
		row, failure = checkedAddI32(row, 1)
		if failure != nil {
			return false, failure
		}
	}
	return found, nil
}

func solve(
	board *array[*array[int32]],
	rows, columns, squares *array[int32],
) (bool, *control) {
	best := &position{}
	found, failure := findBestEmpty(board, rows, columns, squares, best)
	if failure != nil || !found {
		return !found, failure
	}

	currentRow, failure := board.get(best.row)
	if failure != nil {
		return false, failure
	}
	square, failure := squareIndex(best.row, best.column)
	if failure != nil {
		return false, failure
	}
	digit, bit := int32(1), int32(1)
	for digit <= 9 {
		if best.choices&bit != 0 {
			if failure = currentRow.set(best.column, digit); failure != nil {
				return false, failure
			}
			rowMask, getFailure := rows.get(best.row)
			if getFailure != nil {
				return false, getFailure
			}
			columnMask, getFailure := columns.get(best.column)
			if getFailure != nil {
				return false, getFailure
			}
			squareMask, getFailure := squares.get(square)
			if getFailure != nil {
				return false, getFailure
			}
			if failure = rows.set(best.row, rowMask|bit); failure != nil {
				return false, failure
			}
			if failure = columns.set(best.column, columnMask|bit); failure != nil {
				return false, failure
			}
			if failure = squares.set(square, squareMask|bit); failure != nil {
				return false, failure
			}
			var solved bool
			solved, failure = solve(board, rows, columns, squares)
			if failure != nil || solved {
				return solved, failure
			}
			if failure = currentRow.set(best.column, 0); failure != nil {
				return false, failure
			}
			if failure = rows.set(best.row, (rowMask|bit)^bit); failure != nil {
				return false, failure
			}
			if failure = columns.set(best.column, (columnMask|bit)^bit); failure != nil {
				return false, failure
			}
			if failure = squares.set(square, (squareMask|bit)^bit); failure != nil {
				return false, failure
			}
		}
		digit, failure = checkedAddI32(digit, 1)
		if failure != nil {
			return false, failure
		}
		bit, failure = checkedShiftLeftI32(bit, 1)
		if failure != nil {
			return false, failure
		}
	}
	return false, nil
}

func solveBoard(board *array[*array[int32]]) (bool, *control) {
	rows, columns, squares := newMasks(), newMasks(), newMasks()
	for row := int32(0); row < 9; {
		current, failure := board.get(row)
		if failure != nil {
			return false, failure
		}
		for column := int32(0); column < 9; {
			digit, getFailure := current.get(column)
			if getFailure != nil {
				return false, getFailure
			}
			if digit > 0 {
				amount, arithmeticFailure := checkedSubI32(digit, 1)
				if arithmeticFailure != nil {
					return false, arithmeticFailure
				}
				bit, arithmeticFailure := checkedShiftLeftI32(1, amount)
				if arithmeticFailure != nil {
					return false, arithmeticFailure
				}
				square, arithmeticFailure := squareIndex(row, column)
				if arithmeticFailure != nil {
					return false, arithmeticFailure
				}
				rowMask, getFailure := rows.get(row)
				if getFailure != nil {
					return false, getFailure
				}
				columnMask, getFailure := columns.get(column)
				if getFailure != nil {
					return false, getFailure
				}
				squareMask, getFailure := squares.get(square)
				if getFailure != nil {
					return false, getFailure
				}
				if failure = rows.set(row, rowMask|bit); failure != nil {
					return false, failure
				}
				if failure = columns.set(column, columnMask|bit); failure != nil {
					return false, failure
				}
				if failure = squares.set(square, squareMask|bit); failure != nil {
					return false, failure
				}
			}
			column, failure = checkedAddI32(column, 1)
			if failure != nil {
				return false, failure
			}
		}
		row, failure = checkedAddI32(row, 1)
		if failure != nil {
			return false, failure
		}
	}
	return solve(board, rows, columns, squares)
}

func boardString(board *array[*array[int32]]) (string, *control) {
	result := ""
	for row := int32(0); row < 9; {
		current, failure := board.get(row)
		if failure != nil {
			return "", failure
		}
		for column := int32(0); column < 9; {
			value, getFailure := current.get(column)
			if getFailure != nil {
				return "", getFailure
			}
			result += strconv.FormatInt(int64(value), 10)
			column, failure = checkedAddI32(column, 1)
			if failure != nil {
				return "", failure
			}
		}
		row, failure = checkedAddI32(row, 1)
		if failure != nil {
			return "", failure
		}
	}
	return result, nil
}

func readLines(path string) (*array[string], *control) {
	file, err := os.Open(path)
	if err != nil {
		return nil, &control{kind: controlIO, message: err.Error()}
	}
	defer file.Close()
	lines := newArray[string]()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines.push(scanner.Text())
	}
	if err = scanner.Err(); err != nil {
		return nil, &control{kind: controlIO, message: err.Error()}
	}
	return lines, nil
}

func run(args []string) *control {
	iterations, failure := positiveArg(args, 0, 10)
	if failure != nil {
		return failure
	}
	puzzleLimit, failure := positiveArg(args, 1, 10)
	if failure != nil {
		return failure
	}
	lines, failure := readLines("sudoku/sudoku.txt")
	if failure != nil {
		return failure
	}
	for iteration := int32(0); iteration < iterations; {
		for index := int32(0); index < int32(len(lines.elements)) && index < puzzleLimit; {
			line, getFailure := lines.get(index)
			if getFailure != nil {
				return getFailure
			}
			if len(line) >= 81 {
				board, parseFailure := parseBoard(line)
				if parseFailure != nil {
					return parseFailure
				}
				if _, solveFailure := solveBoard(board); solveFailure != nil {
					return solveFailure
				}
				output, renderFailure := boardString(board)
				if renderFailure != nil {
					return renderFailure
				}
				fmt.Println(output)
			}
			index, failure = checkedAddI32(index, 1)
			if failure != nil {
				return failure
			}
		}
		iteration, failure = checkedAddI32(iteration, 1)
		if failure != nil {
			return failure
		}
	}
	return nil
}

func main() {
	if failure := run(os.Args[1:]); failure != nil {
		fmt.Fprintln(os.Stderr, failure.message)
		os.Exit(1)
	}
}
