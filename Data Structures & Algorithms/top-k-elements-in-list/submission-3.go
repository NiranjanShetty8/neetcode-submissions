import (
	"slices"
	"cmp"
)

func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]uint32)
	result := make([]int,0,len(nums))
	for _,num := range nums {
		freq[num]++
	}

	for num,_ := range freq {
		result = append(result,num)
	}

	slices.SortFunc(result, func(x,y int) int {
		return cmp.Compare(freq[y], freq[x])
	})

	return result[:k]
}
