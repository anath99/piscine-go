package piscine

func StrRev(s string) string {
	// Convert the string to a slice of runes to handle Unicode
	runes := []rune(s)
	n := len(runes)

	// Reverse the slice of runes
	for i := 0; i < n/2; i++ {
		runes[i], runes[n-1-i] = runes[n-1-i], runes[i]
	}

	// Convert the reversed rune slice back to string
	return string(runes)
}
