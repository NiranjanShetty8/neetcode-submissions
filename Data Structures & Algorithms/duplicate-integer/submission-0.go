func hasDuplicate(nums []int) bool {
    counter := make(map[int]uint)
    for _,val := range nums {
        counter[val] = counter[val]+1
        if counter[val] > 1 {
            return true
        }
    }
    return false
}
