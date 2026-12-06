func generate(numRows int) [][]int {
    i := 1
    var res [][]int
    res = append(res, []int{1})
    if numRows == 1 {
        return res
    }
    for i < numRows {
        // fmt.Println("1. ", res)
        prevRowIdx := len(res)-1
        lastRowLast := len(res[prevRowIdx]) - 1
        cur := make([]int, len(res[prevRowIdx])+1)
        for j := 0; j <= len(res[prevRowIdx]); j++ {
            prev1, prev2 := 0, 0
            if (j-1) >= 0 {
                prev1 = res[prevRowIdx][j-1]
            }
            if j <= lastRowLast {
                prev2 = res[prevRowIdx][j]
            }
            // fmt.Println("2.", prev1, prev2)
            cur[j] = prev1 + prev2
        }
        res = append(res, cur)
        i++
    }
    return res
}
