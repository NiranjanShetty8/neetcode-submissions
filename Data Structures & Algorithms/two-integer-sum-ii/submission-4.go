func twoSum(numbers []int, target int) []int {
	for i,j:=0,len(numbers)-1; i<j; {
			// No need to check equal values as the array is sorted & one solution exists.
			if numbers[i] + numbers[j] == target {
				return []int{i+1,j+1}
			}
			if numbers[i] + numbers[j] < target {
				i++
			} else {
				j--
			}

	}
	return nil
}

// func twoSum(numbers []int, target int) []int {
// 	for i:=0; i<len(numbers); i++ {
// 		for j := len(numbers)-1;j>i;j--{
// 			// No need to check equal values as the array is sorted & one solution exists.
// 			if numbers[i] + numbers[j] == target {
// 				return []int{i+1,j+1}
// 			}
// 			if numbers[i] + numbers[j] < target {
// 				break
// 			}
// 		}
// 	}
// 	return nil
// }

// {10,11,22,35} = 44
// func twoSum(numbers []int, target int) []int {
// 	targetMap := make(map[int]int)
// 	for i,num := range numbers {
// 		if idx,ok := targetMap[num]; ok {
// 			return []int{idx+1,i+1}
// 		}
// 		if 2*num != target{
// 			targetMap[target-num] = i
// 		}
// 	}
// 	return nil
// }

// {1,6,7,8} 15 
// {1,2,3,4} 7
// {-250,-100,100,200,400}, 100
