type MyQueue struct {
	stack_a []int
	stack_b []int
}

func Constructor() MyQueue {
	return MyQueue{
		stack_a: []int{},
		stack_b: []int{},
	}
}

func (this *MyQueue) Push(x int) {
	for len(this.stack_a) >= 1 {
		y := this.stack_a[len(this.stack_a)-1]
		this.stack_a = this.stack_a[:len(this.stack_a)-1]
		this.stack_b = append(this.stack_b, y)
	}
	this.stack_a = append(this.stack_a, x)
	for len(this.stack_b) >= 1 {
		y := this.stack_b[len(this.stack_b)-1]
		this.stack_b = this.stack_b[:len(this.stack_b)-1]
		this.stack_a = append(this.stack_a, y)
	}
}

func (this *MyQueue) Pop() int {
	x := this.stack_a[len(this.stack_a)-1]
	this.stack_a = this.stack_a[:len(this.stack_a)-1]
	return x
}

func (this *MyQueue) Peek() int {
	return this.stack_a[len(this.stack_a)-1]
}

func (this *MyQueue) Empty() bool {
	if len(this.stack_a) == 0 {
		return true
	}
	return false
}

/**
 * Your MyQueue object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param2 := obj.Pop();
 * param3 := obj.Peek();
 * param4 := obj.Empty();
 */
