package internal

func (m Model) Wpm() float64 {
	elapsed := m.Elapsed()
	if elapsed <= 0 {
		return 0
	}

	words := float64(len(m.input)) / 5.0

	return words / elapsed.Minutes()
}
