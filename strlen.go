package piscine

func StrLen(s string) int {
	count := 0
	for range s {
		count++ // each iteration gives a single rune
	}
	return count
}
