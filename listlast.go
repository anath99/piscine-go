package piscine

func ListLast(l *List) interface{} {
	if l.Head == nil {
		return nil
	}
	n := l.Head
	for n != nil {
		if n.Next == nil {
			break
		}
		n = n.Next
	}
	return n.Data
}
