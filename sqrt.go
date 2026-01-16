package piscine

func Sqrt(nb int) int {
	if nb <= 0 {
		return 0
	}
	if nb == 1 {
		return 1
	}
	for i := 0; i < nb; i++ {
		temp := i * i
		if temp == nb {
			return i
		}
		if temp > nb {
			return 0
		}
	}
	return 0
}
