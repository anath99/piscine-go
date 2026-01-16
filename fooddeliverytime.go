package piscine

type food struct {
	preptime int
}

var menu = map[string]food{
	"burger":  {preptime: 15},
	"chips":   {preptime: 10},
	"nuggets": {preptime: 12},
}

func FoodDeliveryTime(order string) int {
	totalTime := 0
	current := ""

	for i := 0; i < len(order); i++ {
		char := order[i]

		if char == ',' {
			f, exists := menu[current]
			if !exists {
				return 404
			}
			totalTime += f.preptime
			current = ""
		} else {
			current += string(char)
		}
	}

	// Process last item
	if current != "" {
		f, exists := menu[current]
		if !exists {
			return 404
		}
		totalTime += f.preptime
	}

	return totalTime
}
