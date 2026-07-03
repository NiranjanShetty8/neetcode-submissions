func isPalindrome(s string) bool {
	// s = strings.ToLower(s)
	actual := make([]byte,len(s))  
	reversed := make([]byte,0,len(s)) 
	var ptr int = len(s)
	for i:=len(s)-1;i>=0;i--{
		r := rune(s[i])
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			val := s[i]
			if unicode.IsUpper(r){
				val = s[i]+32
			}
			ptr--
			actual[ptr] = val
			reversed = append(reversed,val) 
		}		
	}
	actual = actual[ptr:]
	return string(actual) == string(reversed)
}

