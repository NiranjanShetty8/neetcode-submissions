func groupAnagrams(strs []string) [][]string {
	result := make([][]string, 0, len(strs))
	grp := make(map[[26]uint8][]string)

	for i := 0; i < len(strs); i++ {
		key := getKeyValue(strs[i])
		grp[key] = append(grp[key], strs[i])
	}

	for _, val := range grp {
		result = append(result, val)
	}

	return result
}

func getKeyValue(str string) [26]uint8 {
	freq := [26]uint8{}
	for _, char := range str {
		freq[char-'a']++
	}
	return freq
}