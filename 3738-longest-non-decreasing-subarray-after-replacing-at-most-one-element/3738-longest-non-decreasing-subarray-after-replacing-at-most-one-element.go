func longestSubarray(nums []int) int {
    N := len(nums)
    l, r := make([]int, N), make([]int, N)
    for i := range N {
        l[i], r[i] = 1, 1
    }
    for i := 1; i < N; i++ {
        if nums[i-1] <= nums[i] {
            l[i] = l[i-1]+1
        }
    }
    for i := N-2; i >= 0; i-- {
        if nums[i] <= nums[i+1] {
            r[i] = r[i+1]+1
        }
    }
    ans := min(slices.Max(l)+1, N)
    for i := 1; i < N-1; i++ {
        if nums[i-1] <= nums[i+1] {
            ans = max(ans, l[i-1]+r[i+1]+1)
        }
    }
    return ans
}