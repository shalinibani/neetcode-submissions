class Solution:
    def productExceptSelf(self, nums: List[int]) -> List[int]:
        n = len(nums)
        
        prefix, suffix = 1,1
        prefixArr = [0]*n
        suffixArr = [0]*n
        res = [0] *n

        for i in range(n):
            prefixArr[i] = prefix
            prefix *= nums[i]
        for i in range(n-1,-1,-1):
            suffixArr[i] = suffix
            suffix *= nums[i]

        for i in range(n):
            res[i] = prefixArr[i] * suffixArr[i]

        return res
