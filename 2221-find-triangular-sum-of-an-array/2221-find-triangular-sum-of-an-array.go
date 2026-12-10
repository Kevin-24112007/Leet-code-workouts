func triangularSum(nums []int) int {
    N := len(nums)
    for s := N; s > 1; s-- {
        for i := 0; i < s-1; i++ {
            nums[i] = (nums[i]+nums[i+1])%10
        }
    }
    return nums[0]
}