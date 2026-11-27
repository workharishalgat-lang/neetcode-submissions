func majorityElement(nums []int) int {
    countMap :=  make(map[int]int)
	for _,num := range nums {
		if count, ok := countMap[num]; ok {
          countMap[num] = count+1
		}else{
			countMap[num] = 1
		}
	}
	maxCount := 1
	

	for _, count :=  range countMap {
		if count > maxCount {
           maxCount = count   
		}
	}

	for value, count := range countMap {
		if count == maxCount {
			return value
		}
	}
	return 0
	
}
