package main

import "testing"

func boardFromRows(t *testing.T, rows []string) Board {
	t.Helper()

	if len(rows) != 9 {
		t.Fatalf("expected 9 rows, got %d", len(rows))
	}

	var b Board
	for r := 0; r < 9; r++ {
		if len(rows[r]) != 9 {
			t.Fatalf("row %d: expected length 9, got %d", r, len(rows[r]))
		}
		for c, ch := range rows[r] {
			switch {
			case ch >= '1' && ch <= '9':
				b[r][c] = int(ch - '0')
			case ch == '.':
				b[r][c] = 0
			default:
				t.Fatalf("row %d col %d: invalid char %q", r, c, ch)
			}
		}
	}
	return b
}

func resetSolverState() {
	solutionCount = 0
	savedSolution = Board{}
}

func isSolved(b Board) bool {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if b[r][c] == 0 {
				return false
			}
		}
	}
	return true
}

func preservesClues(puzzle Board, solved Board) bool {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if puzzle[r][c] != 0 && puzzle[r][c] != solved[r][c] {
				return false
			}
		}
	}
	return true
}

func TestIsValidBoard_DetectsDuplicateInRow(t *testing.T) {
	rows := []string{
		"55.......",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
	}
	b := boardFromRows(t, rows)

	if isValidBoard(b) {
		t.Fatalf("expected invalid board due to duplicate in row")
	}
}

func TestIsValidBoard_DetectsDuplicateInColumn(t *testing.T) {
	rows := []string{
		"7........",
		"7........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
	}
	b := boardFromRows(t, rows)

	if isValidBoard(b) {
		t.Fatalf("expected invalid board due to duplicate in column")
	}
}

func TestIsValidBoard_DetectsDuplicateInBox(t *testing.T) {
	// Duplicate in top-left 3x3 box
	rows := []string{
		"9........",
		".9.......",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
	}
	b := boardFromRows(t, rows)

	if isValidBoard(b) {
		t.Fatalf("expected invalid board due to duplicate in 3x3 box")
	}
}

func TestCanPlace_RejectsRowColBoxConflicts(t *testing.T) {
	rows := []string{
		"53.......", // row has 5 and 3
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
	}
	b := boardFromRows(t, rows)

	// Row conflict (5 already in row 0)
	if canPlace(&b, 0, 2, 5) {
		t.Fatalf("expected canPlace=false for row conflict")
	}

	// Column conflict: put a 6 in (1,2), then try placing 6 in (0,2)
	b[1][2] = 6
	if canPlace(&b, 0, 2, 6) {
		t.Fatalf("expected canPlace=false for column conflict")
	}

	// Box conflict: 3 is at (0,1), so (1,1) cannot be 3 (same 3x3 box)
	if canPlace(&b, 1, 1, 3) {
		t.Fatalf("expected canPlace=false for box conflict")
	}
}

func TestSolve_UniqueSolution(t *testing.T) {
	puzzleRows := []string{
		"..3.2.6..",
		"9..3.5..1",
		"..18.64..",
		"..81.29..",
		"7.......8",
		"..67.82..",
		"..26.95..",
		"8..2.3..9",
		"..5.1.3..",
	}

	puzzle := boardFromRows(t, puzzleRows)
	if !isValidBoard(puzzle) {
		t.Fatalf("expected puzzle to be valid")
	}

	resetSolverState()
	b := puzzle
	solve(&b)

	if solutionCount != 1 {
		t.Fatalf("expected exactly 1 solution, got %d", solutionCount)
	}

	if !isSolved(savedSolution) {
		t.Fatalf("expected savedSolution to be fully solved (no zeros)")
	}

	if !isValidBoard(savedSolution) {
		t.Fatalf("expected savedSolution to be a valid completed board")
	}

	if !preservesClues(puzzle, savedSolution) {
		t.Fatalf("expected solution to preserve original clues")
	}
}

func TestSolve_UnsolvableButValidInput(t *testing.T) {
	// Same as the known puzzle, but force (0,0) = 5.
	// This is still "valid" by local rules (no duplicates),
	// but the puzzle becomes unsolvable (0 solutions).
	puzzle := []string{
		"5.3.2.6..",
		"9..3.5..1",
		"..18.64..",
		"..81.29..",
		"7.......8",
		"..67.82..",
		"..26.95..",
		"8..2.3..9",
		"..5.1.3..",
	}

	b := boardFromRows(t, puzzle)
	if !isValidBoard(b) {
		t.Fatalf("expected board to be valid by duplicate-checking rules")
	}

	resetSolverState()
	solve(&b)

	if solutionCount != 0 {
		t.Fatalf("expected 0 solutions, got %d", solutionCount)
	}
}

func TestSolve_MultipleSolutions(t *testing.T) {
	// Empty board is valid but has many solutions; solver should detect >1 and stop early.
	puzzle := []string{
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
	}

	b := boardFromRows(t, puzzle)
	if !isValidBoard(b) {
		t.Fatalf("expected empty board to be valid")
	}

	resetSolverState()
	solve(&b)

	if solutionCount <= 1 {
		t.Fatalf("expected multiple solutions (>1), got %d", solutionCount)
	}
}
