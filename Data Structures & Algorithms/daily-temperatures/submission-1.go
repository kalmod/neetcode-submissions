func dailyTemperatures(temperatures []int) []int {
	var result []int = make([]int, len(temperatures))
	stack := [][]int{}

	for idx, temp := range temperatures {

		// stack not empty & temp > prevTemp
		for len(stack) > 0 && temp > stack[len(stack)-1][1] {
			prevIdx := stack[len(stack)-1][0]
			stack = stack[:len(stack)-1]

			result[prevIdx] = idx - prevIdx
		}

		stack = append(stack, []int{idx, temp})

	}

	return result
}
