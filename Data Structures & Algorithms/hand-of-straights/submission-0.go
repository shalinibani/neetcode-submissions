func isNStraightHand(hand []int, groupSize int) bool {
	if len(hand) % groupSize != 0{
		return false
	}

    freq := make(map[int]int)

	for _, h := range hand{
		freq[h]++
	}

	sort.Ints(hand)

	for _, h := range hand{
		if freq[h] == 0{
			continue
		}

		for i := 0; i<groupSize; i++{
			if freq[h+i] == 0{
				return false
			}

			freq[h+i]--
		}
	}

	return true
}

