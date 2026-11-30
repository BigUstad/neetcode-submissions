func isDecomposable(s string) bool {
    // Let's actually decompose the string
    var sb strings.Builder
    if len(s) <= 1 {
        return false
    }
    if len(s) == 2 {
        return s[0] == s[1]
    }
    if len(s) == 3 {
        return false
    }
    any2 := false
    for _, c := range s {
        cur := sb.String()
        /* if sb.Len() > 0 {
            fmt.Println("1. ", cur[len(cur)-1], c, sb.Len())
        } */
        if sb.Len() == 0 ||
         (rune(cur[len(cur)-1]) == c && sb.Len() < 3) {
            sb.WriteRune(c)
            continue
        }
        // fmt.Println("2. ", sb.String(), sb.Len())
        if !any2 && sb.Len() == 2 {
            any2 = true
        } else if any2 && sb.Len() == 2 {
			return false
		} else if sb.Len() != 3 {
            return false
        }
        sb.Reset()
        sb.WriteRune(c)
    }
	// fmt.Println("3. ", sb.Len())
    // The looping could have ended at "continue"
	// There has got to be only 1 any2
    if !any2 && sb.Len() == 2 {
        any2 = true
    } else if any2 && sb.Len() == 2 {
		any2 = false
	} else if sb.Len() <= 1 || sb.Len() > 3 {
		return false
	}
    return any2
}
