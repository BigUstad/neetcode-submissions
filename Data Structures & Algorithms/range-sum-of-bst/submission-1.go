/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func rangeSumBST(root *TreeNode, low int, high int) int {
	sum := 0
	var rangeSumHelper func(*TreeNode)
	rangeSumHelper = func(root *TreeNode) {
		if root == nil {
			return
		}
		rangeSumHelper(root.Left)
		// Process
		// fmt.Print("  ", root.Val)
		if root.Val >= low && root.Val <= high {
			sum += root.Val
		}
		rangeSumHelper(root.Right)
	}
	rangeSumHelper(root)
	/* fmt.Println()
	fmt.Println(sum) */
	return sum
}
