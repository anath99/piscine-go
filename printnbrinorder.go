package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	printDigits(0, n)
}

// Print all occurrences of digit 'd' in n, then move to next digit
func printDigits(d, n int) {
	if d > 9 {
		return
	}

	// Count occurrences of d in n
	count := 0
	temp := n
	for temp > 0 {
		if temp%10 == d {
			count++
		}
		temp /= 10
	}

	// Print 'd' count times
	for i := 0; i < count; i++ {
		z01.PrintRune(rune('0' + d))
	}

	// Recurse to next digit
	printDigits(d+1, n)
}
