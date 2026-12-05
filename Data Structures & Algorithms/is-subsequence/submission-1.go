import ("slices")
func isSubsequence(s string, t string) bool {
	// 1. Build a 2D array store of size m x 26. Entry store[j][c] holds the smallest index >= j where character c appears in t.
	n, m := len(s), len(t)
    if m == 0 {
        return n == 0
    }
	store := make([][]int, m)
	// 2. Fill store from right to left.
	//	  Initialize store[m-1] with m + 1 for all characters except t[m-1].
	store[m-1] = make([]int, 26)
	for j := 0; j < 26; j++ {
		store[m-1][j] = m + 1
	}
	store[m-1][t[m-1]-'a'] = m - 1
	// DP prep continues.
	// For each position j from m-2 to 0, copy store[j+1] and update the entry for t[j].
	// At this point. In row j we have indices >= j where the character c appears.
	// If it doesn't appear the value for character c will m + 1
	for j := m-2; j >= 0; j-- {
		store[j] = slices.Clone(store[j+1])
		store[j][t[j]-'a'] = j
	}
    // fmt.Println(store)
	// 3. To check if s is a subsequence
	// i, j = 0, 0.
	// For each character in s (this is the subsequence I'm searching)
	// look up its next position from store[j] and jump to it.
	// If the character lookup yields m+1, you can return false.
    i, j := 0, 0
	for i < n && j < m {
		j = store[j][s[i]-'a'] + 1
		if j > m {
			return false
		}
		i++
        // fmt.Println(i, j)
	}
	return i == n
}
