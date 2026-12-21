func productExceptSelf(nums []int) []int {
   suffix, prefix := 1, 1

   prefixArr := make([]int, len(nums))
   suffixArr := make([]int, len(nums))
   res := make([]int, len(nums))

   for i := 0; i<len(nums); i++{
	prefixArr[i] = prefix
	prefix *= nums[i]
   }

   for j := len(nums)-1; j>=0; j--{
	suffixArr[j] = suffix
	suffix *= nums[j]
   }

   for i := 0; i<len(nums); i++{
		res[i] = suffixArr[i] * prefixArr[i]
   }

   return res
}
