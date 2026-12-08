#define ll long long
class Solution {
public:
    int minimumAverageDifference(vector<int>& nums) {
        int N = nums.size();
        vector<ll> pre(N + 1, 0);
        for(int i = 0; i < N; i++) {
            pre[i + 1] = pre[i] + nums[i];
        }
        ll minval = LLONG_MAX;
        int ansi = 0;
        for(int i = 0; i < N; i++) {
            int lc = i + 1;
            ll lavg = pre[lc] / lc;
            int rc = N - i - 1;
            ll ravg = (rc == 0) ? 0 : (pre[N] - pre[lc]) / rc;
            ll diff = abs(lavg - ravg);
            if(diff < minval) {
                minval = diff;
                ansi = i;
            }
        }
        return ansi;
    }
};