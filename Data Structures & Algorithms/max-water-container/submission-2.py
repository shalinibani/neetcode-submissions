class Solution:
    def maxArea(self, heights: List[int]) -> int:
        left, right, maxArea =0, len(heights)-1, 0

        while left < right:
            maxArea = max(maxArea, (right - left) * (min(heights[left], heights[right])))
            if heights[left] < heights[right]:
                left+=1
            else:
                right-=1
        
        return maxArea