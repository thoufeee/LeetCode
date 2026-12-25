func minimumRounds(tasks []int) int {

    hash := make(map[int]int)

    for _, val := range tasks {
	hash[val]++
    }

    res := 0

    for _, c := range hash {

	if c == 1 {
		return -1

	} else if c == 2 || c == 3 {
		res++

	} else if c > 3 {

		rounds := c / 3

		if c%3 == 1 {
			rounds++
		} else if c%3 == 2 {
			rounds++
		}

		res += rounds
	}
    }

    return res
}