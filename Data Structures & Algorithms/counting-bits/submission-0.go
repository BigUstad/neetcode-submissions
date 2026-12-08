func countBits(n int) []int {
   // NOTE: Need to learn about Kernighan Algorithm
   // n = n & (n - 1) which clears the set digit.
   // After log n operations n = 0.
   // Which is why this becomes a n log n op.
   dp := make([]int, n+1)
   offset := 1
   for i := 1; i <= n; i++ {
    // NOTE: offset is needed. But there is another way to determine if i is pow of 2.
    // determine if log(i) is a whole number. logval = math.Log(i)/math.Log(2)
    // Use math.Modf which splits whole num & decimal. Confirm decimal is 0.0
    if (offset*2) == i {
        offset = i
    }
    dp[i] = 1 + dp[i - offset]
   }
   // This is O(n) solution
   return dp
}
