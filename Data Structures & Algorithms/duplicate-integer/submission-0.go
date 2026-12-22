func hasDuplicate(nums []int) bool {
  seen := make(map[int]struct{})
	for _, num := range nums {
    seen[num] = struct{}{}
	}
	fmt.Println("Map:", seen, "Nums:", nums)
	return len(seen) < len(nums)
  return len(seen) < len(nums)
}