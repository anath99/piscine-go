package piscine

func Join(strs []string, sep string) string {
	if len(strs) == 1 {
		return strs[0]
	}
	result := strs[0] + sep
	for i := 1; i < len(strs)-1; i++ {
		result += strs[i] + sep
	}
	result += strs[len(strs)-1]
	return result
}
