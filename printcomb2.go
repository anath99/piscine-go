package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for i := 0; i <= 99; i++ {
		for j := i + 1; j <= 99; j++ {
			// print first number
			z01.PrintRune(rune('0' + i/10))
			z01.PrintRune(rune('0' + i%10))

			// space
			z01.PrintRune(' ')

			// print second number
			z01.PrintRune(rune('0' + j/10))
			z01.PrintRune(rune('0' + j%10))

			// comma and space unless last combination
			if !(i == 98 && j == 99) {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}
