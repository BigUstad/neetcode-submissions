func calPoints(operations []string) int {
	var stck []int
	for _, s := range operations {
		num, err := strconv.Atoi(s)
		if err == nil {
			stck = append(stck, num)
		} else {
			switch s{
				case "+":
					sln := len(stck)
					if sln < 2 {
						continue
					}
					n1 := stck[sln-1]
					n2 := stck[sln-2]
					stck = append(stck, (n1+n2))
				case "C":
					sln := len(stck)
					if sln < 1 {
						continue
					}
					stck = stck[:sln-1]
				case "D":
					sln := len(stck)
					if sln < 1 {
						continue
					}
					n := stck[sln-1]
					stck = append(stck, (n*2))
				default:
					continue
			}
		}
        // fmt.Println(stck)
	}
	sum := 0
    // fmt.Println(stck)
	for _, n := range stck {
		sum += n
	}
	return sum
}
