package internal

func (m Model) Accuracy() float64 {
	if len(m.input) == 0 {
		return 100
	}

	correct := 0

	for i, char := range m.input {
		if i < len(m.prompt) && char == m.prompt[i] {
			correct++
		}
	}

	return float64(correct) / float64(len(m.input)) * 100
}
