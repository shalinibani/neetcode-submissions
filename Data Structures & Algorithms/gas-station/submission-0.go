func canCompleteCircuit(gas []int, cost []int) int {
    // if sum of gas < sum of cost it is impossible to reach the
	// the destination

	sumGas, sumCost := 0, 0

	for i:=0 ; i<len(gas); i++{
		sumGas += gas[i]
		sumCost += cost[i]
	}

	if sumGas < sumCost{
		return -1
	}

	sumGas = 0
	resultIdx := 0

	for i, g := range gas{
		sumGas += g - cost[i]

		if sumGas < 0{
			resultIdx = i + 1
			sumGas = 0
		}
	}

	return resultIdx
}
