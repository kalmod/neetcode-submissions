func replaceElements(arr []int) []int {
	currMax := -1 
	for i := len(arr)-1; i >= 0; i-- {
		ele := arr[i]
		arr[i] = currMax

		if ele > currMax {
			currMax = ele
		}

	}

	return arr
}