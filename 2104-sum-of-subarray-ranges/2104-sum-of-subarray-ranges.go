func subArrayRanges(nums []int) int64 {

    ans := 0
    for i, l := range nums {
        h := l
        for _, r := range nums[i+1:] {
            l, h = min(l, r), max(h, r);
            ans += h - l;
        }
    }
    return int64(ans)
}