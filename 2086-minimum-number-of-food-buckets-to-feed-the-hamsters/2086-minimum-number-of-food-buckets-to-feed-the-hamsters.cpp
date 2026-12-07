class Solution {
public:
    int minimumBuckets(string hamsters) {
        int N = hamsters.size();
        int count = 0;
        for(int i = 0; i < N; i++) {
            if(hamsters[i] == 'H') {
                if(i > 0 && hamsters[i-1] == 'B') continue;
                if(i+1 < N && hamsters[i+1] == '.') {
                    count++;
                    hamsters[i+1] = 'B';
                }
                else if(i > 0 && hamsters[i-1] == '.') {
                    hamsters[i-1] = 'B';
                    count++;
                }
                else return -1;
            }
        }
        return count;
    }
};