package piscine

func SplitWhiteSpaces(s string) []string {
	var words []string
	start := -1

	for i, r := range s {
		if r == ' ' || r == '\t' || r == '\n' {
			if start != -1 { // end of a word
				words = append(words, s[start:i])
				start = -1
			}
		} else {
			if start == -1 { // start of a new word
				start = i
			}
		}
	}

	// If the last word reaches the end of the string
	if start != -1 {
		words = append(words, s[start:])
	}

	return words
}
