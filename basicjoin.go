package piscine

func BasicJoin(elems []string) string {
	if len(elems) == 1 {
		return elems[0]
	}
	result := elems[0]
	for i := 1; i < len(elems); i++ {
		result += elems[i]
	}
	return result
}
