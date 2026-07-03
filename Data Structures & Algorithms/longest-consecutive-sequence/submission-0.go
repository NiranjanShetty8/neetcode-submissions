func longestConsecutive(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	numMap := make(map[int]struct{})
	for _,num := range nums {
		numMap[num] = struct{}{}
	}
	longestConsec := 1
	for k,_ := range numMap {
		if _,ok := numMap[k-1]; ok {
			continue
		}
		long := 1
		for {
			if _,ok := numMap[k+long]; ok {
				long++
				continue
			}
			if long > longestConsec {
				longestConsec = long
			}
			break
		}
	}
	return longestConsec
}
