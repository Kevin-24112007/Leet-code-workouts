func countTime(time string) int {
    if time[0] != '?' && time[1] != '?' && time[3] != '?' && time[4] != '?' {
        return 1
    }
    h1, h2, m1, m2 := time[0], time[1], time[3], time[4]
    ans := 1
    if m2 == '?' {
        ans *= 10
    }
    if m1 == '?' {
        ans *= 6
    }
    if h1 == '?' && h2 == '?' {
        ans *= 24
    } else if h1 == '?' {
        if h2 > '3' {
            ans *= 2
        } else {
            ans *= 3
        }
    } else if h2 == '?' {
        if h1 == '0' || h1 == '1' {
            ans *= 10
        } else if h1 == '2' {
            ans *= 4
        }
    }
    return ans
}