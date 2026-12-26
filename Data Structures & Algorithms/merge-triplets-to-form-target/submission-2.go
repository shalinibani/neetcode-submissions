func mergeTriplets(triplets [][]int, target []int) bool {
	achieved := [3]bool{}

    for _, triplet := range triplets{
		if triplet[0] > target[0] || triplet[1] >  target[1] || triplet[2] >  target[2]{
			continue
		}

		for j := 0; j<3; j++{
			if target[j] == triplet[j]{
				achieved[j] = true
			}
		}

		if achieved[0] && achieved[1] && achieved[2]{
			return true
		}
	}


	return false
}
