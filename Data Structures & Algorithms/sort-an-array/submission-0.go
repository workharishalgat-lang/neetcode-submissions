func sortArray(nums []int) []int {
  // bubble sort
  

  for i:=0;i<len(nums)-1;i++ {
	for j:=0;j<len(nums)-1;j++{
		if nums[j] >  nums [j+1] {
			nums[j], nums[j+1] = nums[j+1], nums[j]
		}
	
	}    
}
   return nums

}