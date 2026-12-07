func getRow(rowIndex int) []int {
    row := make([]int, rowIndex+1)
	// Initialize row with 'rowIndex+1' elements & set it to 1
	for i, _ := range row {
		row[i] = 1
	}
	// Iterate in a for loop
	// Iterate from index 1 to i
	// row[j] += row[j-1]
	// Leaving index 0 alone as it is always 1
	for i := 1; i < rowIndex; i++ {
		for j := i; j > 0; j-- {
			row[j] += row[j-1]
		}
	}
	// To keep the time complexity O(n)
	// Execute formula (n, k) = C(n, k - 1) * (n - k + 1) / k
	// row[last] * (rowIndex - i + 1) / i
	return row
}