func maxArea(heights []int) int {
	left, right, maxArea := 0, len(heights)-1, 0

	for left < right{
		maxArea = max(maxArea, (right-left) *(min(heights[left], heights[right])))

		if heights[left] < heights[right]{
			left++
		}else{
			right--
		}
	}

	return maxArea
}
