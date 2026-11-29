import ("slices")
func getIndex(c rune) int {
	i := (c -'0') + 52
	if unicode.IsUpper(c) {
		i = c -'A'
	} else if unicode.IsLower(c) {
		i = (c -'a') + 26
	}
	return int(i)
}

func frequencySort(s string) string {
    if len(s) == 0 {
        return s
    }
	cm := make([]int, 63)
	// Get the frequency counts
	for _, c := range s {
		cm[getIndex(c)]++
	}
	maxCount := slices.Max(cm)
	freqBuckets := make([][]rune, maxCount+1)
	// Group by Frequency counts in buckets
	for _, c := range s {
		i := getIndex(c)
		freqBuckets[cm[i]] = append(freqBuckets[cm[i]], c)
	}
	// Assemble new string
	var sb strings.Builder
	for i := len(freqBuckets)-1; i >= 0; i-- {
		if len(freqBuckets[i]) == 0 { continue }
		// group all the "same" characters
		slices.Sort(freqBuckets[i])
		sb.Grow(len(freqBuckets[i]))
		for _, r := range freqBuckets[i] {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}