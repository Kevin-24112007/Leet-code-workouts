func kthDistinct(arr []string, k int) string {
    hash := make(map[string]int)
    for _, s := range arr {
        hash[s]++
    }
    for _, s := range arr {
        if hash[s] == 1 {
            k--
            if k == 0 {
                return s
            }
        }
    }
    return ""
}