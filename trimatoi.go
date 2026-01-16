package piscine

func TrimAtoi(s string) int {
	sign := 1
	num := 0
	signSet := false

	for i := 0; i < len(s); i++ {
		ch := s[i]

		// Set sign if '-' appears before any digits
		if ch == '-' && !signSet && num == 0 {
			sign = -1
			signSet = true
		} else if ch >= '0' && ch <= '9' {
			num = num*10 + int(ch-'0')
		}
	}

	return num * sign
}
