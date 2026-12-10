func asteroidCollision(asteroids []int) []int {
	stack := []int{}

	for _, a := range asteroids {
		alive := true 
		for alive && len(stack) > 0 && a < 0 && stack[len(stack)-1] > 0 {
			top := stack[len(stack)-1]
			if -a == top {
				alive = false
				stack = stack[:len(stack)-1]
			} else if -a > top {
				alive = true
				stack = stack[:len(stack)-1]
			} else {
				alive = false
			}
		}
		if alive {
			stack = append(stack, a)
		}
	}
	return stack
}
