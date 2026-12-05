func canJump(nums []int) bool {
    maxReach := 0

	for i, n := range nums{
		if i > maxReach{
			return false
		}
		maxReach = max(maxReach, n+i)

		if maxReach >= len(nums)-1{
			return true
		}
	}

	return true
}
