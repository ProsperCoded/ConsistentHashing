package main

type BST struct {
	root *BSTNode
}

type BSTNode struct {
	node  *Node
	left  *BSTNode
	right *BSTNode
}

func (bst *BST) Insert(node *Node) {
	bst.root = bst.insertNode(bst.root, node)
}

func (bst *BST) insertNode(current *BSTNode, node *Node) *BSTNode {
	if current == nil {
		return &BSTNode{node: node, left: nil, right: nil}
	}

	if node.position < current.node.position {
		current.left = bst.insertNode(current.left, node)
	} else if node.position > current.node.position {
		current.right = bst.insertNode(current.right, node)
	} else {
		if node.id == current.node.id {
			return current
		}

		// intentionally move duplicates to the left
		current.left = bst.insertNode(current.left, node)
	}

	return current
}

func (bst *BST) Find(position int) *Node {
	return bst.findNode(bst.root, position)
}
func (bst *BST) findNode(current *BSTNode, position int) *Node {
	if current == nil {
		return nil
	}

	if position == current.node.position {
		return current.node
	}

	if position < current.node.position {
		return bst.findNode(current.left, position)
	}

	return bst.findNode(current.right, position)
}

// findNearestNode finds the first node with position >= target (clockwise on the ring)
func (bst *BST) findNearestNode(position int) *Node {
	if bst.root == nil {
		return nil
	}

	var candidate *Node
	current := bst.root

	// Find the smallest node with position >= target
	for current != nil {
		if current.node.position >= position {
			// This could be our answer, but check left for something closer
			candidate = current.node
			current = current.left
		} else {
			// Current is too small, go right
			current = current.right
		}
	}

	// If we found a node >= position, return it
	if candidate != nil {
		return candidate
	}

	// Otherwise send smallest node
	return bst.findMin(bst.root)
}

// findMin returns the leftmost (minimum) node in the tree
func (bst *BST) findMin(node *BSTNode) *Node {
	if node == nil {
		return nil
	}
	for node.left != nil {
		node = node.left
	}
	return node.node
}
func (bst *BST) Delete(node Node) bool {
	next := bst.root
	var parent *BSTNode
	for next != nil {
		if node.position < next.node.position {
			parent = next
			next = next.left
		} else if node.position > next.node.position {
			parent = next
			next = next.right
		} else {
			if node.id == next.node.id {
				// detect where it's from
				if parent != nil {
					if parent.left == next {
						parent.left = nil
					} else {
						parent.right = nil
					}
				} else {
					bst.root = nil
				}
				return true
			}
			// intentionally check the left for duplicates
			next = next.left
		}
	}
	return false
}
func (bst *BST) deleteNode(current *BSTNode, node Node) *BSTNode {
	if current == nil {
		return nil
	}

	if node.position < current.node.position {
		current.left = bst.deleteNode(current.left, node)
	} else if node.position > current.node.position {
		current.right = bst.deleteNode(current.right, node)
	} else {
		if node.id == current.node.id {
		}
	}

	return current
}
