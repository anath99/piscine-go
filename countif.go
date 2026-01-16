package piscine

func CountIf(f func(string) bool, tab []string) int {
	count := 0
	size := len(tab)
	for i := 0; i < size; i++ {
		if f(tab[i]) == true {
			count++
		}
	}
	return count
}
