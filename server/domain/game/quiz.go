package game

import (
	"time"

	"app/domain/chat"
)

const (
	QuizRounds  = 7
	QuizTime    = 10 * time.Second
	QuizBetween = 3 * time.Second
	quizBase    = 50
)

// QuizQuestion is one multiple-choice general-knowledge question, bilingual.
type QuizQuestion struct {
	Cat     Line
	Q       Line
	Options [4]Line
	Answer  int // 0..3
}

type quizState struct {
	round int // 1..QuizRounds
	q     int // index into quizPool
	used  map[int]bool
	picks [2]int // -1 until answered
}

var quizPool []QuizQuestion

// QuizRound is the current Quiz Duel round, from 1.
func (m *Match) QuizRound() int { return m.quiz.round }

// Quiz is this round's question.
func (m *Match) Quiz() QuizQuestion { return quizPool[m.quiz.q] }

// QuizChoice is seat s's pick (0..3), or -1 if not answered yet.
func (m *Match) QuizChoice(s chat.Seat) int { return m.quiz.picks[s] }

// QuizPick records seat from's answer (0..3) during Playing. Faster right
// answers earn more points. Once both answer, the round pauses to reveal.
func (m *Match) QuizPick(from chat.Seat, opt int, now time.Time) bool {
	if m.Kind != Quiz || m.Phase != Playing || m.quiz.picks[from] != -1 || opt < 0 || opt > 3 {
		return false
	}
	m.quiz.picks[from] = opt
	if opt == quizPool[m.quiz.q].Answer {
		left := min(QuizTime, max(0, m.Until.Sub(now)))
		m.Points[from] += quizBase + int(left.Milliseconds()/100)
	}
	if m.quiz.picks[from.Other()] != -1 {
		m.Phase, m.Until = Pause, now.Add(QuizBetween)
	}

	return true
}

func (m *Match) startQuiz(now time.Time) {
	m.quiz = quizState{used: map[int]bool{}}
	m.nextQuizRound(now)
}

func (m *Match) nextQuizRound(now time.Time) {
	if m.quiz.round >= QuizRounds {
		m.finish()
		return
	}
	m.quiz.round++
	m.quiz.picks = [2]int{-1, -1}
	idx := m.pick(len(quizPool))
	for range 12 {
		if !m.quiz.used[idx] {
			break
		}
		idx = m.pick(len(quizPool))
	}
	m.quiz.used[idx] = true
	m.quiz.q = idx
	m.Phase, m.Until = Playing, now.Add(QuizTime)
}
