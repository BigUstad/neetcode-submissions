func countElements(arr []int) int {
    m := make(map[int]bool)
    count := 0
    for _, n := range arr {
        m[n] = true
    }
    for _, n := range arr {
        if m[n+1] {
            count++
        }
    }
    return count
}
