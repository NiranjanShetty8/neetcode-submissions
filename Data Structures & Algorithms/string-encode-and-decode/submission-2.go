type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var encodedStr strings.Builder
	for _,str := range strs{
		encodedStr.WriteString(str)
		encodedStr.WriteRune('é')
	}
	return encodedStr.String()
}

func (s *Solution) Decode(encoded string) []string {
	result := []string{}
	var str strings.Builder
	for _,r := range encoded {
		if r == 'é' {
			result = append(result, str.String())
			str.Reset()
			continue
		}
		str.WriteRune(r)
	}
	return result
}
