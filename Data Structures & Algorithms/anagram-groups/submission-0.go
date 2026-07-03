func groupAnagrams(strs []string) [][]string {
	if len(strs) == 0 {
		return [][]string{}
	}
	if len(strs) == 1 {
		return [][]string{{strs[0]}}
	}
	result := make([][]string, 0, len(strs))
	for {
		grp := make([]string, 0, len(strs))
		for i := 1; i < len(strs); i++ {
			if i >= len(strs) {
				break
			}
			if checkAnagram(strs[0], strs[i]) {
				grp = append(grp, strs[i])
				strs[i] = strs[len(strs)-1]
				strs = strs[:len(strs)-1]
				i--
			}
		}
		grp = append(grp, strs[0])
		if len(strs) == 1 {
			result = append(result, grp)
			break
		}
		strs = strs[1:]
		result = append(result, grp)
	}
	return result
}

func checkAnagram(str1, str2 string) bool {
	if len(str1) != len(str2) {
		return false
	}
	counter := [256]uint16{}
	for i := 0; i < len(str1); i++ {
		counter[str1[i]]++
		counter[str2[i]]--
	}

	for _, val := range counter {
		if val != 0 {
			return false
		}
	}

	return true
}