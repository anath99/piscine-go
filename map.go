package piscine

func Map(f func(int) bool, a []int) []bool {
	size := len(a)
	result := make([]bool, size)
	for i := 0; i < size; i++ {
		result[i] = f(a[i])
	}
	return result
}
