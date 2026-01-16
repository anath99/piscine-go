package piscine

func RecursiveFactorial(nb int) int {
	if nb < 0 {
		return 0 // invalid input
	}
	if nb > 10000 {
		return 0
	}
	if nb == 0 {
		return 1
	}
	if nb == 1 {
		return 1
	}

	// determine MaxInt depending on architecture
	maxInt := int(^uint(0) >> 1)
	temp := RecursiveFactorial(nb - 1)
	if nb != 0 && temp > maxInt/nb {
		return 0
	}
	return nb * temp
}
