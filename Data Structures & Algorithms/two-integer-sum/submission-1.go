func twoSum(nums []int, target int) []int {
  seen := make(map[int]int)
  for i, num := range nums {
		need := target - num
		if idx, exists := seen[need]; exists {
			return []int{idx, i}
		}
		seen[num] = i
	}
	return []int{}
}
