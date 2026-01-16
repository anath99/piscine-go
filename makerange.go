package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	size := max - min
	result := make([]int, size)
	for i := min; i < max; i++ {
		result[i-min] = i
	}
	return result
}
