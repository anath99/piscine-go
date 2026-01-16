package piscine

import "github.com/01-edu/z01"

func PrintWordsTables(a []string) {
	if len(a) == 0 {
		z01.PrintRune('\n')
	}
	for i := 0; i < len(a); i++ {
		for _, r := range a[i] {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}
