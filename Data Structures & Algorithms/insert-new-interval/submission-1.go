func insert(intervals [][]int, newInterval []int) [][]int {
    i := 0
	n := len(intervals)

	var res [][]int

	// step1: Add intervals stricty before newInterval

	for i<n && newInterval[0] > intervals[i][1]{
		res = append(res, intervals[i])
		i++
	}

	// step2: Merge overlapping intervals with newInterval

	for i<n && newInterval[1] >= intervals[i][0]{
		newInterval[0] = min(newInterval[0], intervals[i][0])
		newInterval[1] = max(newInterval[1], intervals[i][1])
		i++
	}

	// step3: Append remaining intervals along with newInterval

	res = append(res, newInterval)

	for i<n{
		res = append(res, intervals[i])
		i++
	}

	return res
}
