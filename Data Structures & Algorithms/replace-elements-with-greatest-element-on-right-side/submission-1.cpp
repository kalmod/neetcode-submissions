class Solution {
public:
    vector<int> replaceElements(vector<int>& arr) {
        int currMax = -1;
        for (auto itr = arr.rbegin(); itr != arr.rend(); ++itr) {
            int ele = *itr;
            *itr = currMax;

            currMax = std::max(currMax, ele);
        }
        return arr;
    }

};