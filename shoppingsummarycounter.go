package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)
	word := ""

	for i := 0; i < len(str); i++ {
		ch := str[i]

		if ch == ' ' || ch == '\n' || ch == '\t' {
			if word != "" { // CRITICAL FIX: prevents "" key
				result[word]++
				word = ""
			}
		} else {
			word += string(ch)
		}
	}

	// handle last word
	if word != "" {
		result[word]++
	}

	return result
}
