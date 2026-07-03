func productExceptSelf(nums []int) []int {
	if len(nums) == 0 {
		return []int{}
	}

	var product = 1
	var leftProductArr = make([]int,len(nums)) 
	var rightProductArr = make([]int,len(nums)) 
	var result = make([]int,len(nums)) 

	for idx,num := range nums {
		leftProductArr[idx] = product
		product = product * num
	}

	product = 1
	for idx:=len(nums)-1;idx>=0;idx-- {
		rightProductArr[idx] = product
		product = product * nums[idx]
		result[idx] = leftProductArr[idx] * rightProductArr[idx]
	}

	return result


}
// 	if len(nums) == 0 {
// 		return []int{}
// 	}
// 	result := make([]int,len(nums))
// 	var product int = 1
// 	var idxOfZero int = -1

// 	for idx,num := range nums {
// 		if num == 0 {
// 			if idxOfZero != -1{
// 				return make([]int, len(nums))
// 			}
// 			idxOfZero = idx
// 		}
// 		product = product * num
// 	}

// 	if idxOfZero != -1{
// 		product = 1
// 	}

// 	for idx,num := range nums {
// 		if idxOfZero != -1{
// 			if num != 0 {
// 				product = product * num
// 			}
// 			continue
// 		}
// 		result[idx] = product/num
// 	}

// 	if idxOfZero != -1{
// 		result[idxOfZero] = product
// 	}

// 	return result
// }
