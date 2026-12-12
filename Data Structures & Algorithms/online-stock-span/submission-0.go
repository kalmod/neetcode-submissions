type StockSpanner struct {
	tracker []int
	stack []int
}

func Constructor() StockSpanner {
	return StockSpanner{tracker:[]int{}, stack:[]int{}}
}

func (this *StockSpanner) Next(price int) int {
	ans := 1 
	this.stack = this.tracker
	for len(this.stack) > 0 {
		prevPrice := this.stack[len(this.stack)-1]
		this.stack = this.stack[:len(this.stack)-1]

		if prevPrice > price {
			break
		} else {
			ans++
		}
	}

	this.tracker = append(this.tracker, price)
	return ans
}

/**
 * Your StockSpanner object will be instantiated and called as such:
 * obj := Constructor()
 * param1 := obj.Next(price)
 */
 