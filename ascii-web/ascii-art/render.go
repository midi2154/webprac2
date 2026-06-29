package main

func RenderLine(s string, art map[rune][]string) []string {
	var result []string
	for row := 0; row < 8; row++ {
		var word string
		for _, i := range s {
			if val, ok := art[i]; ok {
				word += val[row]
			} else {
				return nil
			}

		}
		result = append(result, word)
	}
	return result
}
