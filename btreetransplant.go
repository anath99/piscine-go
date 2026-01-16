package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if node == nil {
		return root
	}

	// If node has no parent, it's the root
	if node.Parent == nil {
		if rplc != nil {
			rplc.Parent = nil
		}
		return rplc
	}

	// Update parent's left or right pointer
	if node.Parent.Left == node {
		node.Parent.Left = rplc
	} else {
		node.Parent.Right = rplc
	}

	// Update replacement's parent
	if rplc != nil {
		rplc.Parent = node.Parent
	}

	return root
}
