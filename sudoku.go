package main

import (
	"fmt"
	"os"
	"strconv"
)

type Board [9][9]int

var solutionCount int
var savedSolution Board

func main() {
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}

	var board Board

	for i := 1; i <= 9; i++ {
		row := os.Args[i]

		if len(row) != 9 {
			fmt.Println("Error")
			return
		}

		for j, ch := range row {
			if ch >= '1' && ch <= '9' {
				num, _ := strconv.Atoi(string(ch))
				board[i-1][j] = num
			} else if ch == '.' {
				board[i-1][j] = 0
			} else {
				fmt.Println("Error")
				return
			}
		}
	}

	if !isValidBoard(board) {
		fmt.Println("Error")
		return
	}

	solutionCount = 0
	solve(&board)

	if solutionCount == 1 {
		printBoard(savedSolution)
	} else {
		fmt.Println("Error")
	}
}

func noDuplicates(nums [9]int) bool {
	seen := make(map[int]bool)

	for _, v := range nums {
		if v == 0 {
			continue
		}
		if seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

func isValidBoard(board Board) bool {
	for r := 0; r < 9; r++ {
		var row [9]int
		for c := 0; c < 9; c++ {
			row[c] = board[r][c]
		}
		if !noDuplicates(row) {
			return false
		}
	}

	for c := 0; c < 9; c++ {
		var col [9]int
		for r := 0; r < 9; r++ {
			col[r] = board[r][c]
		}
		if !noDuplicates(col) {
			return false
		}
	}

	for br := 0; br < 9; br += 3 {
		for bc := 0; bc < 9; bc += 3 {
			var box [9]int
			idx := 0

			for r := 0; r < 3; r++ {
				for c := 0; c < 3; c++ {
					box[idx] = board[br+r][bc+c]
					idx++
				}
			}

			if !noDuplicates(box) {
				return false
			}
		}
	}

	return true
}

func canPlace(board *Board, row, col, val int) bool {
	for c := 0; c < 9; c++ {
		if (*board)[row][c] == val {
			return false
		}
	}

	for r := 0; r < 9; r++ {
		if (*board)[r][col] == val {
			return false
		}
	}

	startRow := (row / 3) * 3
	startCol := (col / 3) * 3

	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if (*board)[startRow+r][startCol+c] == val {
				return false
			}
		}
	}

	return true
}

func findEmpty(board *Board) (int, int, bool) {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if (*board)[r][c] == 0 {
				return r, c, true
			}
		}
	}
	return 0, 0, false
}

func solve(board *Board) {
	if solutionCount > 1 {
		return
	}

	row, col, found := findEmpty(board)
	if !found {
		solutionCount++
		if solutionCount == 1 {
			savedSolution = *board
		}
		return
	}

	for val := 1; val <= 9; val++ {
		if canPlace(board, row, col, val) {
			(*board)[row][col] = val
			solve(board)
			(*board)[row][col] = 0
		}

		if solutionCount > 1 {
			return
		}
	}
}

func printBoard(b Board) {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			fmt.Print(b[r][c])
			if c < 8 {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
