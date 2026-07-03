func groupAnagrams(strs []string) [][]string {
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
	freq := [26]int{}
	for _, char := range str {
		freq[char-'a']++
	}

	var key strings.Builder
	for _, val := range freq {
		key.WriteString(strconv.Itoa(val))
		key.WriteByte(',')
	}
	return key.String()
}
