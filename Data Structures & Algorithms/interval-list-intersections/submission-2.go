import(
	"slices"
	"cmp"
)
func intervalIntersection(firstList [][]int, secondList [][]int) [][]int {
	res := [][]int {}
	combinedList := append([][]int{}, firstList...)
	combinedList = append(combinedList, secondList...)
	slices.SortFunc(combinedList, func(i, j []int) int {
        return cmp.Or(
            cmp.Compare(i[0], j[0]),
            cmp.Compare(i[1], j[1]),
        )
    })
    // fmt.Println(combinedList)
    prevStart, prevEnd := combinedList[0][0], combinedList[0][1]
    for i := 1; i < len(combinedList); i++ {
        curStart, curEnd := combinedList[i][0], combinedList[i][1]
        /* fmt.Println(prevStart, prevEnd)
        fmt.Println(curStart, curEnd)
        fmt.Println() */
        var interval []int
        i1, i2 := max(prevStart, curStart), min(prevEnd, curEnd)
        if i1 > i2 {
            prevStart = min(prevStart, curStart)
            prevEnd = max(prevEnd, curEnd)
            continue
        }
        interval = append(interval, i1)
        interval = append(interval, i2)
        prevStart = min(prevStart, curStart)
        prevEnd = max(prevEnd, curEnd)
        res = append(res, interval)
    }

	return res
}
