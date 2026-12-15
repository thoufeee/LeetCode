func replaceDigits(s string) string {

    r := []rune(s)

	res := ""

	for i := 0; i < len(r)-1; i += 2 {

		n, _ := strconv.Atoi(string(r[i+1]))

		sum := int(r[i]) + n
		res += string(r[i])

		if sum < 123 {
			r[i+1] = rune(sum)
		}

		res += string(r[i+1])

	}

	if len(r)%2 == 1 {
		res += string(r[len(r)-1])
	}

       return res
    
}