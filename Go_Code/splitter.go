package main

// isWhitespace mengecek apakah karakter adalah pemisah (spasi, tab, newline).
func isWhitespace(c rune) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func isSingleChar(c rune) bool {
	switch c {
	case '=', '+', '-', '*', '/', '(', ')', ';':
		return true
	}
	return false
}

// Split memecah string input menjadi slice of string.
func Split(input string) []string {
	result := []string{}
	current := ""

	for _, c := range input {
		if isWhitespace(c) {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else if isSingleChar(c) {
			if current != "" {
				result = append(result, current)
				current = ""
			}
			result = append(result, string(c))
		} else {
			current += string(c)
		}
	}

	if current != "" {
		result = append(result, current)
	}

	return result
}
