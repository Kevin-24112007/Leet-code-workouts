func getRow(rowIndex int) []int {
    res := []int{}
    st := 1
    res = append(res, st)
    for i := 0; i < rowIndex; i++ {
        st *= (rowIndex-i)
        st /= i+1
        res = append(res, st)
    }
    return res;
}