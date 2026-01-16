package piscine

import "github.com/01-edu/z01"

func PrintComb() {
	first := true
	for i := 0; i <= 9; i++ {
		for j := i + 1; j <= 9; j++ {
			for k := j + 1; k <= 9; k++ {
				if !first {
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}
				z01.PrintRune(rune('0' + i))
				z01.PrintRune(rune('0' + j))
				z01.PrintRune(rune('0' + k))

				first = false
			}
		}
	}
	z01.PrintRune('\n')
}
