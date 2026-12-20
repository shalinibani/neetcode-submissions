func threeSum(nums []int) [][]int {
	var res [][]int

	tripletsMap := make(map[[3]int]bool)

	sort.Ints(nums)

	for i:=0; i<len(nums)-1;i++{
		twoSum(nums[i+1:], nums[i]*-1, tripletsMap)
	}

	for k := range tripletsMap{
		res = append(res, k[:])
	}

	return res
}

func twoSum(nums []int, target int, tripletsMap map[[3]int]bool){
	hashMap := make(map[int]bool)

	for _, n := range nums{
		rem := target - n

		key := [3]int{target*-1,n,rem}

		if hashMap[rem] && !tripletsMap[key] {
			tripletsMap[key] = true
		}

		hashMap[n] = true
	}
}
