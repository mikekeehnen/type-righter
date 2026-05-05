package internal

import "time"

func (m Model) Elapsed() time.Duration {
	if !m.started {
		return 0
	}

	if m.finished {
		return m.finishedAt.Sub(m.startedAt)
	}

	return time.Since(m.startedAt)
}
