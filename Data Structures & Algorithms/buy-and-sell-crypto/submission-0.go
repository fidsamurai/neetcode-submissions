func maxProfit(prices []int) int {
	//pointers to find the buy and sell index
	buy := 0

	
	//Define maxProfit and try to get to the highest possible value.
	var best int
	var profit int
	//Loop through prices
	for sell := 0; sell < len(prices); sell++ {
		if prices[sell] >= prices[buy] {
			profit = prices[sell] - prices[buy]
		} else if prices[sell] <= prices[buy] {
			buy = sell
			continue
		}
		if profit > best {
			best = profit
		}
	}
	buy++


	return best
}