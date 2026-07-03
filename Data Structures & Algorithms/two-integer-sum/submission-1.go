func twoSum(nums []int, target int) []int {
	numsLen := len(nums)
    diffArr := make([]int, numsLen)
	numsMap := make(map[int]uint16)
	
	for i:=0; i<numsLen; i++ {
		diffArr[i] = target - nums[i]
		numsMap[nums[i]] = uint16(i+1)
	}

	for i,val := range diffArr {
		if numsMap[val] != 0 && i != int(numsMap[val])-1 {
			return []int{i,int(numsMap[val])-1}
		}
	}

	return []int{}

}
