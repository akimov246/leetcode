package main

import "fmt"

func main() {
	fmt.Println(sumOfLeftLeaves(&TreeNode{
		Val: 3,
		Left: &TreeNode{
			Val: 9,
		},
		Right: &TreeNode{
			Val: 20,
			Left: &TreeNode{
				Val: 15,
			},
			Right: &TreeNode{
				Val: 7,
			},
		},
	}))
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func sumOfLeftLeaves(root *TreeNode) int {
	var helper func(node *TreeNode, isLeft bool) int
	helper = func(node *TreeNode, isLeft bool) int {
		if node == nil {
			return 0
		}
		if node.Left == nil && node.Right == nil && isLeft {
			return node.Val
		}
		return helper(node.Left, true) + helper(node.Right, false)
	}
	return helper(root, false)
}
