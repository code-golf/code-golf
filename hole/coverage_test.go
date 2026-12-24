package hole

import (
	"slices"
	"strings"
	"testing"

	"github.com/code-golf/code-golf/config"
)

func TestBilliardsCoverage(t *testing.T) {
	runs := config.AllHoleByID["billiards"].AnswerFunc()
	if len(runs) != 1 || len(runs[0].Args) != 64 {
		t.Fatal("expected 64 tables")
	}
	for _, size := range []string{"6 4", "7 3", "8 1"} {
		if !slices.Contains(runs[0].Args, size) {
			t.Errorf("missing %s", size)
		}
	}
}

func TestMazeCoverage(t *testing.T) {
	runs := config.AllHoleByID["maze"].AnswerFunc()
	if len(runs) != 5 {
		t.Fatal("expected five mazes")
	}
	for _, r := range runs {
		// Each edge traverses a passage and a cell. S and E are not dotted.
		if n := strings.Count(r.Answer, "."); n >= 19 && n <= 47 {
			return
		}
	}
	t.Error("missing short path")
}

func TestMedalTallyCoverage(t *testing.T) {
	runs := config.AllHoleByID["medal-tally"].AnswerFunc()
	if len(runs) != 3 || len(runs[0].Args) != 223 || len(runs[1].Args) != 111 || len(runs[2].Args) != 112 {
		t.Fatal("expected the original cases and two halves")
	}
	if !slices.Equal(runs[0].Args, slices.Concat(runs[1].Args, runs[2].Args)) || runs[0].Answer != runs[1].Answer+runs[2].Answer {
		t.Error("split runs differ from the full run")
	}
}

func TestSudokuCoverage(t *testing.T) {
	for _, id := range []string{"sudoku", "sudoku-fill-in"} {
		runs := config.AllHoleByID[id].AnswerFunc()
		if len(runs) != 3 {
			t.Fatal("expected three puzzles")
		}
		sparse := false
		for _, r := range runs {
			var board [boardSize][boardSize]int
			rows := r.Args
			if len(rows) == 1 {
				rows = strings.Split(rows[0], "\n")
			}
			concentrated := true
			for i := range boardSize {
				var row []rune
				if id == "sudoku" {
					row = []rune(rows[i])
				} else {
					row = []rune(rows[2*i+1])
				}
				for j := range boardSize {
					k := j
					if id != "sudoku" {
						k = 4*j + 2
					}
					c := row[k]
					if c >= '1' && c <= '9' {
						board[i][j] = int(c - '0')
					} else if i%blockSize != 0 {
						concentrated = false
					}
				}
			}
			sparse = sparse || concentrated
			// solveSudoku backtracks after the first solution, so capture it separately.
			var n int
			copyBoard := board
			solveSudoku(&copyBoard, 0, &n)
			if n != 1 {
				t.Fatalf("%s has %d solutions", id, n)
			}
			n = 1
			if !solveSudoku(&board, 0, &n) || printSudoku(board) != r.Answer {
				t.Fatalf("%s answer mismatch", id)
			}
		}
		if !sparse {
			t.Errorf("%s missing concentrated case", id)
		}
	}
}
