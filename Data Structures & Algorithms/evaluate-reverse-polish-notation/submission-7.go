func evalRPN(tokens []string) int {
	st := []int{}
	for _, token := range tokens {
		n, err := strconv.Atoi(token)

		if err == nil {
			st = append(st, n)
		} else {
			b := st[len(st)-1]
			st = st[:len(st)-1]
			a := st[len(st)-1]
			st = st[:len(st)-1]

			res := 0 
			if token == "+" {
				res = a + b
			} else if token == "-" {
				res = a - b
			} else if token == "*" {
				res = a * b
			} else {
				res = a / b
			}
			st = append(st, res)
		}
	}
	return st[len(st)-1]
}
