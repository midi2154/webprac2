package main

import (
	"strings"
)

func GenerateArt(s string, banner map[rune][]string) string {
	if s == "" {
		return ""
	}

	lines := SplitInput(s)
	var result []string

	for i, line := range lines {
		if line == "" && i != len(lines)-1 {
			result = append(result, "")
			continue
		}

		render := RenderLine(line, banner)
		if render == nil {
			return ""
		}
		result = append(result, render...)
	}
	return strings.Join(result, "\n")
}
