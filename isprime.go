package piscine

func intSqrt(n int) int {
	if n < 2 {
		return n
	}
	i := 1
	for i*i <= n {
		i++
	}
	return i - 1
}

func IsPrime(nb int) bool {
	if nb <= 1 {
		return false
	}
	if nb == 2 || nb == 3 {
		return true
	}
	if nb%2 == 0 || nb%3 == 0 {
		return false
	}
	sqrtNB := intSqrt(nb)
	for i := 5; i <= sqrtNB; i += 6 {
		if nb%i == 0 || nb%(i+2) == 0 {
			return false
		}
	}
	return true
}
