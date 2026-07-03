func getConcatenation(nums []int) []int {
    numLen := len(nums)
    ansLen := numLen*2
    ans := make([]int,ansLen,ansLen)
    for i:=0;i<numLen;i++ {
        ans[i] = nums[i]
        ans[i+numLen] = nums[i]
    }
    return ans
}
