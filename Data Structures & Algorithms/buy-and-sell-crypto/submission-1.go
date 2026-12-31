func maxProfit(prices []int) int {
	buy, best := 0, 0
	for sell := 1; sell < len(prices); sell++ {
		if prices[sell] > prices[buy] {
			if profit := prices[sell] - prices[buy]; profit > best {
				best = profit
			}
		} else {
			buy = sell
		}
	}
	return best
}