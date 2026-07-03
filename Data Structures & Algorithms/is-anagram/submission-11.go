func isAnagram(s string, t string) bool {
	sLength := len(s)
	tLength := len(t)

	if sLength != tLength {
		return false
	}

	counter := [26]int{}

	for i:=0; i<sLength; i++ {
		counter[s[i]-'a']++
		counter[t[i]-'a']--
	}

	for _,val := range counter {
		if val != 0 {
			return false
		}
	}

	return true
}
