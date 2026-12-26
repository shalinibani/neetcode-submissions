func mergeTriplets(triplets [][]int, target []int) bool {
	filteredTriplets := make([][]int, 0, len(triplets))
    for _, triplet := range triplets{
		if triplet[0] > target[0] || triplet[1] >  target[1] || triplet[2] >  target[2]{
			continue
		}

		filteredTriplets = append(filteredTriplets, triplet)
	}

	if len(filteredTriplets) == 1 &&  filteredTriplets[0][0] == target[0] &&  filteredTriplets[0][1] == target[1] &&  
	filteredTriplets[0][2] == target[2]{
		return true
	}

	for i := 1; i<len(filteredTriplets); i++{
		achievedTarget := true
		for j := 0; j<3; j++{
			filteredTriplets[i][j] = max(filteredTriplets[i-1][j], filteredTriplets[i][j]) 

			if filteredTriplets[i][j] != target[j]{
				achievedTarget = false
			} 
		}

		if achievedTarget{
			return true
		}
		
	}

	return false
}
