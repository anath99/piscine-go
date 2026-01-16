package piscine

func BTreeIsBinary(root *TreeNode) bool {
	var prev string
	first := true
	isBST := true

	BTreeApplyInorder(root, func(args ...interface{}) (int, error) {
		current := args[0].(string)

		if !first && current <= prev {
			isBST = false
		}
		first = false
		prev = current
		return 0, nil
	})

	return isBST
}
