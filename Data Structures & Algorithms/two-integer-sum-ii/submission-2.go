func twoSum(numbers []int, target int) []int {
	targetMap := make(map[int]int)
	for i,num := range numbers {
		if idx,ok := targetMap[num]; ok {
			return []int{idx+1,i+1}
		}
		if 2*num != target{
			targetMap[target-num] = i
		}
	}
	return nil
}

// func twoSum(numbers []int, target int) []int {
// 	targetMap := make(map[int]int)
// 	for i:=0; i<len(numbers);i++ {
// 		if idx,ok := targetMap[numbers[i]]; ok {
// 			return []int{idx+1,i+1}
// 		}
// 		if 2*numbers[i] != target{
// 			targetMap[target-numbers[i]] = i
// 		}
// 	}
// 	return nil
// }

// {-250,-100,200,400}, 100
