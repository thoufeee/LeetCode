func minDeletion(s string, k int) int {

    hash := make(map[string]int)

	for i := 0; i < len(s); i++ {
		hash[string(s[i])]++
	}

	c := len(hash) - k

	res := 0

	for i := 0; i < c; i++ {
		min := 500
		val, key := min2(hash, min)

		res += val
		delete(hash, key)

	}
    
    return res
}

func min2(hash map[string]int, min int) (int, string) {
	key := ""
	for k, val := range hash {
		if val < min {
			min = val
			key = k
		}

	}

	return min, key
}
