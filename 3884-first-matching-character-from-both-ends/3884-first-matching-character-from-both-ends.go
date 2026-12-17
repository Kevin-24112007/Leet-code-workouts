func firstMatchingIndex(s string) int {
    N := len(s)
    for i := 0; i <= N/2; i++ {
        if s[i] == s[N-i-1] {
            return i
        }
    }
    return -1
}