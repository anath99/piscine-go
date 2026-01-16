package piscine

func Split(s, sep string) []string {
	if sep == "" {
		return []string{s}
	}

	var result []string
	sepLen := len(sep)
	start := 0

	for {
		// Find next occurrence of sep
		idx := -1
		for i := start; i+sepLen <= len(s); i++ {
			if s[i:i+sepLen] == sep {
				idx = i
				break
			}
		}

		if idx == -1 {
			// No more separators, append the rest
			result = append(result, s[start:])
			break
		}

		// Append substring before the separator
		result = append(result, s[start:idx])
		start = idx + sepLen
	}

	return result
}
