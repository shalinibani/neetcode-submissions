import "slices"
func merge(nums1 []int, m int, nums2 []int, n int) {
   for i,j := m,0; j<len(nums2); i,j=i+1, j+1{
	 nums1[i] = nums2[j]
   }

   slices.Sort(nums1)
}
