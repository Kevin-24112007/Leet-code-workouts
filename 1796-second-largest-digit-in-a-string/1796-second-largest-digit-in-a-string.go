func secondHighest(s string) int {
    fir, sec := -1, -1
    for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			n := int(ch-'0')
			if fir < n {
				sec = fir
				fir = n
			} else if n < fir && n > sec {
				sec = n
			}
		}
	}
    return sec
}