func isAnagram(s string, t string) bool {
	sLength := len(s)
	tLength := len(t)

	if sLength != tLength {
		return false
	}

	counter := make(map[byte]uint) 

	for i:=0; i<sLength; i++ {
		counter[s[i]] = counter[s[i]] + 1
		counter[t[i]] = counter[t[i]] - 1
	}

	for _,char := range s {
		if counter[byte(char)] != 0 {
			return false
		}
	}

	// for key := range counter {
	// 	if counter[key] != 0 {
	// 		return false
	// 	}
	// }

	return true
}
