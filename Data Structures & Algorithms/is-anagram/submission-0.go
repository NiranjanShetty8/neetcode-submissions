func isAnagram(s string, t string) bool {
	sLength := len(s)
	tLength := len(t)

	if sLength != tLength {
		return false
	}

	counter := make(map[rune]uint) 

	for _,char := range s {
		counter[char]++
	}

	for _,char := range t {
		counter[char]--
	}

	for key := range counter {
		if counter[key] != 0 {
			return false
		}
	}

	return true
}
