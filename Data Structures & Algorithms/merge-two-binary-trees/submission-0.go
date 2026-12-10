/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func mergeTrees(root1 *TreeNode, root2 *TreeNode) *TreeNode {
    var helper func(*TreeNode, *TreeNode) *TreeNode
    helper = func(root1, root2 *TreeNode) *TreeNode {
        if root1 == nil && root2 == nil {
            return nil
        }
        var root1Left, root2Left, root1Right, root2Right *TreeNode
        v1, v2 := 0, 0
        if root1 != nil {
            v1 = root1.Val
            root1Left = root1.Left
            root1Right = root1.Right
        }
        if root2 != nil {
            root2Left = root2.Left
            root2Right = root2.Right
            if root1 == nil {
                root1 = root2
            }
            v2 = root2.Val
        }
        root1.Val = v1 + v2
        root1.Left = helper(root1Left, root2Left)
        root1.Right = helper(root1Right, root2Right)
        return root1
    }

    return helper(root1, root2)
}
