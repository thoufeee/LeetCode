func kthDistinct(arr []string, k int) string {

   hash := make(map[string]int)

	for _, val := range arr {
	         hash[val]++
	}

	for _, val := range arr {
	      if hash[val] == 1 {
            k--
          }

          if k == 0 {
             return val
          }
	}

    return ""
    
}
