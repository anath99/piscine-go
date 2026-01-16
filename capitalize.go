package piscine

func Capitalize(s string) string {
	result := []byte(s)
	inWord := false

	for i := 0; i < len(result); i++ {
		c := result[i]

		// Check if alphanumeric (0-9, A-Z, a-z)
		isAlnum := (c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9')

		if isAlnum {
			if !inWord {
				// Capitalize first letter if it's a-z
				if c >= 'a' && c <= 'z' {
					result[i] = c - ('a' - 'A')
				}
				inWord = true
			} else {
				// Lowercase rest if it's A-Z
				if c >= 'A' && c <= 'Z' {
					result[i] = c + ('a' - 'A')
				}
			}
		} else {
			inWord = false
		}
	}

	return string(result)
}
