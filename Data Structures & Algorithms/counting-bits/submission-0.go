func countBits(n int) []int {
	res := make([]int, n+1)

	for i := range n+1{
		res[i] = numberOfOnes(i)
	}

	return res
}

func numberOfOnes(n int) int{
	res := 0

	for n > 0{
		if n & 1 != 0{
			res++
		}

		n >>=1
	}

	return res
}
