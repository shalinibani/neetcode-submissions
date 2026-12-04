/**
 * Definition of Interval:
 * type Interval struct {
 *    start int
 *    end   int
 * }
 */

func canAttendMeetings(intervals []Interval) bool {
	// overlapping -> if start of 2nd interval is < end of first interval

	sort.Slice(intervals, func(i, j int) bool{
		return intervals[i].start < intervals[j].start
	})

	for i := 0; i < len(intervals)-1; i++{
		if intervals[i+1].start < intervals[i].end{
			return false
		}
	}

	return true
}
