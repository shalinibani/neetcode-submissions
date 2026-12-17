func jump(nums []int) int {
    maxReach := 0
	jumps := 0
	currentEnd := 0


	for i := 0; i<len(nums)-1; i++{
		maxReach = max(maxReach, i+nums[i])


		if i == currentEnd{
			jumps++
			currentEnd = maxReach
		}

	}

	return jumps
}
