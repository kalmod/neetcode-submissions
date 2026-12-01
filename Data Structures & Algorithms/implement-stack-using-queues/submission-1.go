type MyStack struct {
	a []int
	b []int
}

func Constructor() MyStack {
	return MyStack{a:[]int{}, b:[]int{}}
}

func (this *MyStack) Push(x int) {
	this.a = append(this.a, x)
}

func (this *MyStack) Pop() int {
	ans := 0
	for idx, val := range this.a {
		if idx == len(this.a)-1 {

			this.a = this.b 
			this.b = []int{}
			ans = val
		} else {
		this.b = append(this.b, val)
		}
	}	
	return ans
}

func (this *MyStack) Top() int {
	val := this.Pop()
	this.Push(val)
	return val
}

func (this *MyStack) Empty() bool {
	if len(this.a) == 0 {
		return true
	}
	return false
}


/**
 * Your MyStack object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param2 := obj.Pop();
 * param3 := obj.Top();
 * param4 := obj.Empty();
 */
