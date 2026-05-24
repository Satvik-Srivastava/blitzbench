package visualizer

import (
	"fmt"
	"strings"
)

type Series struct {
	Data []float64
	Size int
}

func (s *Series) Add(v float64) {
	s.Data = append(s.Data, v)

	if len(s.Data) > s.Size {
		s.Data = s.Data[1:]
	}
}

func render(data []float64) string {
	if len(data) == 0 {
		return ""
	}

	max := 0.0
	for _, v := range data {
		if v > max {
			max = v
		}
	}

	if max == 0 {
		max = 1
	}

	chars := []string{"▁","▂","▃","▄","▅","▆","▇","█"}

	var sb strings.Builder

	for _, v := range data {
		idx := int((v / max) * float64(len(chars)-1))
		sb.WriteString(chars[idx])
	}

	return sb.String()
}

func (s *Series) Render(label string) {
	fmt.Printf("%s: %s\n", label, render(s.Data))
}