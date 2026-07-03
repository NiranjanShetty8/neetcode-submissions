func productExceptSelf(nums []int) []int {
	if len(nums) == 0 {
		return []int{}
	}
	result := make([]int,len(nums))
	var product int = 1
	var idxOfZero int = -1

	for idx,num := range nums {
		if num == 0 {
			if idxOfZero != -1{
				return make([]int, len(nums))
			}
			idxOfZero = idx
		}
		product = product * num
	}

	if idxOfZero != -1{
		product = 1
	}

	for idx,num := range nums {
		if idxOfZero != -1{
			if num != 0 {
				product = product * num
			}
			continue
		}
		result[idx] = product/num
	}

	if idxOfZero != -1{
		result[idxOfZero] = product
	}

	return result
}
