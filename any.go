package piscine

func Any(f func(string) bool, a []string) bool {
	size := len(a)
	for i := 0; i < size; i++ {
		if f(a[i]) == true {
			return true
		}
	}
	return false
}
