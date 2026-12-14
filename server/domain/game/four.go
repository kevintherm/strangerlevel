package game

import (
	"time"

	"app/domain/chat"
)

const (
	FourCols  = 7
	FourRows  = 6
	FourTime  = 20 * time.Second
	FourPause = 1800 * time.Millisecond
)

type fourState struct {
	board [FourRows][FourCols]int // 0 empty, 1 seat 0, 2 seat 1
	turn  chat.Seat
	moves int
	last  int   // last column dropped, -1 before the first move
	win   []int // cell indices (r*7 + c) of the winning line
}

// FourTurn is whose move it is in Four in a Row.
func (m *Match) FourTurn() chat.Seat { return m.four.turn }

// FourMoves is how many discs have been dropped so far.
func (m *Match) FourMoves() int { return m.four.moves }

// FourLast is the column of the most recent drop, or -1.
func (m *Match) FourLast() int { return m.four.last }

// FourWin is the cell indices of the winning line during the end pause.
func (m *Match) FourWin() []int { return m.four.win }

// FourBoard encodes the 6×7 board from seat to's point of view: '0' empty,
// '1' mine, '2' theirs, top row first.
func (m *Match) FourBoard(to chat.Seat) string {
	mine := int(to) + 1
	out := make([]byte, 0, FourRows*FourCols)
	for r := range FourRows {
		for c := range FourCols {
			switch v := m.four.board[r][c]; {
			case v == 0:
				out = append(out, '0')
			case v == mine:
				out = append(out, '1')
			default:
				out = append(out, '2')
			}
		}
	}

	return string(out)
}

// Drop places from's disc in column col (0..6). Four in a row wins; a full
// board ties.
func (m *Match) Drop(from chat.Seat, col int, now time.Time) bool {
	if m.Kind != Four || m.Phase != Playing || from != m.four.turn || col < 0 || col >= FourCols {
		return false
	}
	row := -1
	for r := FourRows - 1; r >= 0; r-- {
		if m.four.board[r][col] == 0 {
			row = r
			break
		}
	}
	if row == -1 {
		return false
	}

	mark := int(from) + 1
	m.four.board[row][col] = mark
	m.four.moves++
	m.four.last = col

	if win := m.fourWon(row, col, mark); len(win) >= 4 {
		m.four.win = win
		m.Winner = int(from)
		m.Phase, m.Until = Pause, now.Add(FourPause)
		return true
	}
	if m.four.moves >= FourRows*FourCols {
		m.Winner = Tie
		m.Phase, m.Until = Pause, now.Add(FourPause)
		return true
	}
	m.four.turn = from.Other()
	m.Until = now.Add(FourTime)

	return true
}

func (m *Match) startFour(now time.Time) {
	m.four = fourState{turn: m.first, last: -1}
	m.Phase, m.Until = Playing, now.Add(FourTime)
}

func (m *Match) fourTimeout() {
	m.Winner = int(m.four.turn.Other())
	m.finish()
}

func (m *Match) fourWon(row, col, mark int) []int {
	dirs := [4][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}
	for _, d := range dirs {
		line := []int{row*FourCols + col}
		for _, sign := range [2]int{1, -1} {
			for step := 1; step < 4; step++ {
				r, c := row+d[0]*sign*step, col+d[1]*sign*step
				if r < 0 || r >= FourRows || c < 0 || c >= FourCols || m.four.board[r][c] != mark {
					break
				}
				line = append(line, r*FourCols+c)
			}
		}
		if len(line) >= 4 {
			return line
		}
	}

	return nil
}
