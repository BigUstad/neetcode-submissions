func replaceElements(arr []int) []int {
	ln := len(arr)
	res := make([]int, ln)
	rightMax := -1
	for i := ln - 1; i >= 0; i-- {
		res[i] = rightMax
		if arr[i] > rightMax {
			rightMax = arr[i]
		}
	}
	return res
}
