/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Children []*Node
 * }
 */

func cloneTree(root *Node) *Node {
    if root == nil {
        return nil
    }
	// Build Parent map with BFS
    parentMap := make(map[*Node]*Node)
    cloneMap := make(map[*Node]*Node)
    var newRoot *Node
    var q []*Node
    head := 0
    parentMap[root] = nil
    q = append(q, root)
    for head < len(q) {
        cur := q[head]
        head++
        copyCur := &Node{
            Val: cur.Val,
            Children: nil,
        }
        cloneMap[cur] = copyCur
        if newRoot == nil {
            newRoot = copyCur
        }
        parent, e := parentMap[cur]
        if e && parent != nil {
            cloneParent, _ := cloneMap[parent]
            cloneParent.Children = append(cloneParent.Children, copyCur)
        }
        if len(cur.Children) > 0 {
            for _, c := range cur.Children {
                parentMap[c] = cur
            }
            q = append(q, cur.Children...)
        }
        // fmt.Println(head, q)
    }
    return newRoot
}
