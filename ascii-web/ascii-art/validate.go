package main

import (
	"fmt"
)

func ValidateInput(input string) (rune, error) {
	for _, cha := range input {
		if cha < 32 || cha > 126 {
			return cha, fmt.Errorf("invalid character %c", cha)
		}
	}
	return 0, nil
}
