class Solution:
    def containsNearbyDuplicate(self, nums: List[int], k: int) -> bool:
        for i in range(1, k+1):
            for j in range(len(nums)-i):
                if nums[j] == nums[j+i]:
                    return True
        return False
