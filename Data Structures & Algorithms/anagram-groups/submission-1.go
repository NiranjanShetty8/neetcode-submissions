func groupAnagrams(strs []string) [][]string {
	if len(strs) == 0 {
		return [][]string{}
	}
	if len(strs) == 1 {
		return [][]string{{strs[0]}}
	}

	result := make([][]string, 0, len(strs))
	grp := make(map[string][]string)

	for i := 0; i < len(strs); i++ {
		key := getKeyValue(strs[i])
		grp[key] = append(grp[key], strs[i])
	}

	for _, val := range grp {
		result = append(result, val)
	}

	return result
}

func getKeyValue(str string) string {
	freq := [26]uint8{}
	for _, char := range str {
		freq[char-'a']++
	}

	var key strings.Builder
	for _, val := range freq {
		key.WriteString(strconv.Itoa(int(val)))
		key.WriteString(",")
	}
	return key.String()
}
