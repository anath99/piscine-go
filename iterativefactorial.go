package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 {
		return 0 // invalid input
	}

	// determine MaxInt depending on architecture
	maxInt := int(^uint(0) >> 1)

	result := 1
	for i := 2; i <= nb; i++ {
		// check for overflow before multiplying
		if result > maxInt/i {
			return 0 // overflow detected
		}
		result *= i
	}

	return result
}
