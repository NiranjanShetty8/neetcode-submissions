func isAnagram(s string, t string) bool {
	// sLength := len(s)
	// tLength := len(t)

	if len(s) != len(t) {
		return false
	}

	counter := make(map[byte]uint) 

	for i:=0; i<len(s); i++ {
		counter[s[i]] = counter[s[i]] + 1
		counter[t[i]] = counter[t[i]] - 1
	}

	for key := range counter {
		if counter[key] != 0 {
			return false
		}
	}

	return true
}
