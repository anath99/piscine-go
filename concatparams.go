package piscine

func ConcatParams(args []string) string {
	result := ""
	for idx, r := range args {
		if idx == 0 {
			result = result + r
		} else {
			result = result + "\n" + r
		}
	}
	return result
}
