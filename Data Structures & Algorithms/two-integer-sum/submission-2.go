func twoSum(nums []int, target int) []int {
	numsLen := len(nums)
    diffArr := make([]int, numsLen)
	numsMap := make(map[int]int)
	
	for i:=0; i<numsLen; i++ {
		diffArr[i] = target - nums[i]
		numsMap[nums[i]] = i+1
	}

	for i,val := range diffArr {
		if numsMap[val] != 0 && i != numsMap[val]-1 {
			return []int{i,numsMap[val]-1}
		}
	}

	return []int{}

}
