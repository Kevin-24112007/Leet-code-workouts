class Solution {
public:
    int maxRepeating(string sequence, string word) {
        int N = sequence.size(), M = word.size();
        vector<int> dp(N+1, 0);
        int ans = 0;
        for(int i = M; i <= N; i++) {
            if(sequence.substr(i-M, M) == word) {
                dp[i] = dp[i-M]+1;
                ans = max(ans, dp[i]);
            }
        }
        return ans;
    }
};