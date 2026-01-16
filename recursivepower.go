package piscine

func RecursivePower(nb int, power int) int {
	if power < 0 {
		return 0
	}
	if power == 0 {
		return 1
	}
	if power == 1 {
		return nb
	}
	if nb > 10000 {
		return 0
	}
	if power > 100 {
		return 0
	}
	return nb * RecursivePower(nb, power-1)
}
