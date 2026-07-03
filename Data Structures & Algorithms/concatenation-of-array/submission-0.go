func getConcatenation(nums []int) []int {
    var ans []int 
    for k:=0;k<2;k++{
        for i:=0;i<len(nums);i++ {
            ans = append(ans,nums[i])
        }
    }
    return ans
}
