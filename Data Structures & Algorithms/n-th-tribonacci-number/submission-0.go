func tribonacci(n int) int {
    dp := make(map[int]int)
    var helper func(int) int
    // NOTE: This helper will reduce the time complexity
    // From O(3^n) to O(n)
    helper = func(hn int) int {
        if hn <= 0 {
            return 0
        }
        if hn <= 2 {
            return 1
        }
        val, e := dp[hn]
        if e {
            return val
        }
        dp[hn] = helper(hn-1) + helper(hn-2) + helper(hn-3)
        return dp[hn]
    }
    return helper(n)
}
