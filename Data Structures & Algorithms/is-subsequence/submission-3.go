func isSubsequence(s string, t string) bool {
	p := 0
	for _, ch := range t {
		if p < len(s) && ch == rune(s[p]) {
			p+=1
		}
	}
	return (p == len(s))
}
