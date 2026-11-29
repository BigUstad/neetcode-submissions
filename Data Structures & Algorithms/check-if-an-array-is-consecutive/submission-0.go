func isConsecutive(nums []int) bool {
	minNum := math.MaxInt
	m := make(map[int]bool)
	for _, n := range nums {
		if n < minNum {
			minNum = n
		}
		// Should not contain duplicates
		if m[n] {
			return false
		}
		m[n] = true
	}
	maxNum := minNum + len(m) - 1
	for i := minNum; i <= maxNum; i++ {
		if !m[i] {
			return false
		}
	}
	return true
}
