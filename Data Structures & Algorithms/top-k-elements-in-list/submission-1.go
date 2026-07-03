func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]uint32)
	result := make([]int,0,len(nums))
	for _,num := range nums {
		freq[num]++
	}

	for num,_ := range freq {
		result = append(result,num)
	}

	sort.Slice(result, func(x,y int) bool {
		return freq[result[x]] > freq[result[y]]
	})

	return result[:k]
}
