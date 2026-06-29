package main

import (
	"fmt"
	"os"
	"strings"
)

func LoadBanner(s string) (map[rune][]string, error) {
	file := make(map[rune][]string)

	data, err := os.ReadFile(s)
	if err != nil {
		return nil, fmt.Errorf("error reading file")
	}
	f := string(data)

	if f == "" {
		return file, fmt.Errorf("empty file")
	}
	d := strings.Split(f, "\n")

	if len(d) != 856 {
		return file, fmt.Errorf("incomplet banner file")
	}

	for cha := ' '; cha <= '~'; cha++ {
		start := (int(cha-32) * 9)
		file[cha] = d[start+1 : start+9]
	}
	return file, nil
}
