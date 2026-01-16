package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	n := len(a)
	if n < 2 {
		return true
	}

	direction := 0 // 0 = unknown, 1 = ascending, -1 = descending

	for i := 0; i < n-1; i++ {
		cmp := f(a[i], a[i+1])

		if cmp == 0 {
			continue
		}
		if direction == 0 {
			if cmp < 0 {
				direction = 1 // ascending
			} else {
				direction = -1 // descending
			}
		} else {
			if (direction == 1 && cmp > 0) || (direction == -1 && cmp < 0) {
				return false
			}
		}
	}

	return true
}
