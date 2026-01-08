# Go Sudoku Solver

A command-line Sudoku solver written in Go that solves standard **9×9 Sudoku puzzles** using a recursive backtracking algorithm.

The program validates input, detects invalid or unsolvable boards, and ensures that each puzzle has a **unique solution** before printing the result.

This project focuses on algorithmic problem-solving, recursion, and defensive input validation rather than user interfaces or external libraries.

---

## Features

- Solves standard 9×9 Sudoku puzzles
- Validates rows, columns, and 3×3 subgrids
- Uses recursive backtracking to explore solutions
- Detects and rejects puzzles with **no solution or multiple solutions**
- Simple, deterministic command-line interface
- No external dependencies

---

## Input Format

The program expects **exactly 9 command-line arguments**, each representing a row of the Sudoku board.

- Digits `1–9` represent filled cells
- A dot (`.`) represents an empty cell

### Example Input

```bash
go run sudoku.go \
  "..3.2.6.." \
  "9..3.5..1" \
  "..18.64.." \
  "..81.29.." \
  "7.......8" \
  "..67.82.." \
  "..26.95.." \
  "8..2.3..9" \
  "..5.1.3.."
```

### Example Output

```text
4 8 3 9 2 1 6 5 7
9 6 7 3 5 4 8 2 1
2 5 1 8 7 6 4 9 3
5 4 8 1 3 2 9 7 6
7 2 9 5 6 8 1 3 4
1 3 6 7 9 4 2 8 5
3 7 2 6 8 9 5 1 4
8 1 4 2 5 3 7 6 9
6 9 5 4 1 7 3 8 2
```

If the input is invalid, unsolvable, or has multiple solutions, the program prints:

```text
Error
```

## How It Works

- Parses and validates the input board
- Ensures no duplicate numbers exist in rows, columns, or 3×3 subgrids
- Uses recursive backtracking to try valid numbers in empty cells
- Counts solutions to ensure exactly one valid solution exists
- Prints the solved board if and only if the solution is unique

## Project Structure

- A Board type represents the 9×9 Sudoku grid
- Helper functions validate rows, columns, and 3×3 subgrids
- The core solver uses recursion with early termination if multiple solutions are found

## Tests

Run the test suite:

```bash
go test -v
```

## Collaboration

This project was developed as a pair programming exercise.

- **Oliver**: implemented the recursive backtracking solver and logic to detect and enforce solution uniqueness
- **Niko**: implemented input parsing and board validation logic

## Project Goals

This project was built to practise and demonstrate:

- Recursive algorithms
- Input validation and error handling
- Working with multidimensional data structures in Go
- Collaborative development

## Notes

- The solver is intentionally strict: puzzles with multiple solutions are rejected
- The program uses no heuristics or optimisations beyond backtracking
- This project is intended for educational purposes

## Future Improvements

- Support for alternative board sizes
- More descriptive error messages
- More test coverage (additional edge cases)

## Author

**Oliver Feore**
