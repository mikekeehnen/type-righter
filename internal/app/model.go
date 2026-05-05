package internal

import (
	"time"
)

type Model struct {
	prompt   []rune
	input    []rune
	started  bool
	finished bool

	startedAt  time.Time
	finishedAt time.Time

	width int
	height int
}
