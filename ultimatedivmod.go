package piscine

func UltimateDivMod(a *int, b *int) {
	if *b == 0 || b == nil {
		return
	}
	div := *a / *b
	mod := *a % *b

	*a = div
	*b = mod
}
